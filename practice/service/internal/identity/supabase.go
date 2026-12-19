package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

var (
	ErrInvalidEmail = errors.New("invalid email")
	ErrSlowDown     = errors.New("provider rate limit")
	ErrUnavailable  = errors.New("authentication unavailable")
	ErrInvalidLink  = errors.New("invalid sign-in link")
	projectURL      = regexp.MustCompile(`^https://[a-z0-9]{20}\.supabase\.co$`)
	uuid            = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)
	verifier        = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
)

type supabaseAuth struct {
	base, key, redirect string
	http                *http.Client
}

func configureSupabase(origin string) (*Provider, error) {
	base := strings.TrimRight(os.Getenv("SUPABASE_URL"), "/")
	key := os.Getenv("SUPABASE_PUBLISHABLE_KEY")
	test := base == "http://127.0.0.1:55442" && origin == "http://127.0.0.1:5175" && key == "local-test"
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && origin != "http://127.0.0.1:5174" && !test) {
		return nil, errors.New("invalid site origin")
	}
	if projectURL.MatchString(base) && strings.HasPrefix(key, "sb_publishable_") {
		base += "/auth/v1"
	} else if !test {
		return nil, errors.New("invalid Supabase settings")
	}
	return &Provider{issuer: base, supabase: &supabaseAuth{
		base: base, key: key, redirect: origin + "/auth/callback",
		http: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}}, nil
}

func (p *Provider) IsSupabase() bool { return p.supabase != nil }

func (s *supabaseAuth) post(ctx context.Context, path string, body any, response any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.base+path, bytes.NewReader(data))
	if err != nil {
		return ErrUnavailable
	}
	req.Header.Set("apikey", s.key)
	req.Header.Set("Content-Type", "application/json")
	res, err := s.http.Do(req)
	if err != nil {
		return ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusTooManyRequests {
		return ErrSlowDown
	}
	if res.StatusCode == http.StatusBadRequest || res.StatusCode == http.StatusUnprocessableEntity {
		return ErrInvalidLink
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return ErrUnavailable
	}
	if response != nil && json.NewDecoder(io.LimitReader(res.Body, 1<<18)).Decode(response) != nil {
		return ErrUnavailable
	}
	return nil
}

// The verifier goes only to the server handling this browser. The emailed link
// carries a short-lived code that cannot be exchanged without the verifier.
func (p *Provider) SendLink(ctx context.Context, email string) (string, error) {
	email = strings.TrimSpace(email)
	a, err := mail.ParseAddress(email)
	if err != nil || a.Address != email || len(email) > 254 {
		return "", ErrInvalidEmail
	}
	secret := oauth2.GenerateVerifier()
	err = p.supabase.post(ctx, "/otp?redirect_to="+url.QueryEscape(p.supabase.redirect), map[string]any{
		"email": email, "create_user": true, "code_challenge": oauth2.S256ChallengeFromVerifier(secret), "code_challenge_method": "s256",
	}, nil)
	if err != nil {
		return "", err
	}
	return secret, nil
}

func (s *supabaseAuth) exchange(ctx context.Context, c Callback) (Principal, error) {
	if !verifier.MatchString(c.Secret) || c.Code == "" || len(c.Code) > 512 {
		return Principal{}, ErrInvalidLink
	}
	var grant struct {
		Access string `json:"access_token"`
		User   struct {
			ID        string `json:"id"`
			Email     string `json:"email"`
			Confirmed string `json:"email_confirmed_at"`
			Anonymous bool   `json:"is_anonymous"`
		} `json:"user"`
	}
	err := s.post(ctx, "/token?grant_type=pkce", map[string]string{"auth_code": c.Code, "code_verifier": c.Secret}, &grant)
	if err != nil {
		return Principal{}, err
	}
	u := grant.User
	if grant.Access == "" || !uuid.MatchString(u.ID) || u.Anonymous || u.Email == "" || u.Confirmed == "" {
		return Principal{}, ErrInvalidLink
	}
	// The authenticated grant came directly from the configured Auth server.
	// Revisit uses its own revocable, per-device session. Discard provider tokens.
	return Principal{issuer: s.base, subject: u.ID, authID: u.ID, email: u.Email}, nil
}
