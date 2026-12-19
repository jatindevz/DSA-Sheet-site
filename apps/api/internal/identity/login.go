package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"os"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"
)

type Provider struct {
	Local    bool
	issuer   string
	supabase *supabaseAuth
	client   oauth2.Config
	verifier *oidc.IDTokenVerifier
}

func Configure(ctx context.Context) (*Provider, error) {
	origin := os.Getenv("APP_ORIGIN")
	if os.Getenv("AUTH_MODE") == "local" && origin == "http://127.0.0.1:5173" {
		return &Provider{Local: true}, nil
	}
	if os.Getenv("AUTH_MODE") == "supabase" {
		return configureSupabase(origin)
	}
	issuer := os.Getenv("OIDC_ISSUER")
	id, secret := os.Getenv("OIDC_CLIENT_ID"), os.Getenv("OIDC_CLIENT_SECRET")
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || os.Getenv("AUTH_MODE") != "oidc" || !strings.HasPrefix(issuer, "https://") || id == "" || secret == "" {
		return nil, errors.New("configure OIDC and an HTTPS origin or explicit loopback development mode")
	}
	p, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, err
	}
	return &Provider{issuer: issuer, client: oauth2.Config{ClientID: id, ClientSecret: secret, RedirectURL: origin + "/auth/callback", Endpoint: p.Endpoint(), Scopes: []string{oidc.ScopeOpenID}}, verifier: p.Verifier(&oidc.Config{ClientID: id})}, nil
}
func token() string       { return base64.RawURLEncoding.EncodeToString(secureBytes()) }
func secureBytes() []byte { b := make([]byte, 32); rand.Read(b); return b }
func hash(s string) string {
	v := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(v[:])
}
func (p *Provider) Begin() (string, string) {
	secret := oauth2.GenerateVerifier()
	return p.client.AuthCodeURL(hash("state"+secret), oauth2.S256ChallengeOption(secret), oidc.Nonce(hash("nonce"+secret))), secret
}

type Callback struct {
	Code   string `json:"code"`
	State  string `json:"state"`
	Secret string `json:"secret"`
}

type Principal struct{ issuer, subject, authID, email string }

func (p *Provider) Verify(ctx context.Context, c Callback) (Principal, error) {
	if p.Local {
		return Principal{issuer: "local", subject: token()}, nil
	}
	if p.IsSupabase() {
		return p.supabase.exchange(ctx, c)
	}
	if len(c.Secret) < 43 || c.State != hash("state"+c.Secret) {
		return Principal{}, errors.New("invalid state")
	}
	tok, err := p.client.Exchange(ctx, c.Code, oauth2.VerifierOption(c.Secret))
	if err != nil {
		return Principal{}, err
	}
	raw, _ := tok.Extra("id_token").(string)
	v, err := p.verifier.Verify(ctx, raw)
	if err != nil {
		return Principal{}, err
	}
	if v.Nonce != hash("nonce"+c.Secret) || v.Subject == "" {
		return Principal{}, errors.New("invalid ID token")
	}
	return Principal{issuer: v.Issuer, subject: v.Subject}, nil
}

func (v Principal) NewSession(ctx context.Context, db pgx.Tx, guestSecret string) (string, error) {
	_, err := db.Exec(ctx, "INSERT INTO accounts(issuer,subject,supabase_user_id) VALUES($1,$2,nullif($3,'')::uuid) ON CONFLICT (issuer,subject) DO NOTHING", v.issuer, v.subject, v.authID)
	if err != nil {
		return "", err
	}
	secret := token()
	key := sha256.Sum256([]byte(secret))
	var owner string
	err = db.QueryRow(ctx, `INSERT INTO sessions(digest,owner_id,login_email)
 SELECT $1,id,nullif($4,'') FROM accounts WHERE issuer=$2 AND subject=$3
 RETURNING owner_id::text`, key[:], v.issuer, v.subject, v.email).Scan(&owner)
	if err == nil && v.issuer != "guest" && v.issuer != "local" && len(guestSecret) == 43 {
		err = mergeGuest(ctx, db, owner, guestSecret)
	}
	return secret, err
}

// Guest sessions have their own issuer and cannot authenticate an account.
func NewGuest(ctx context.Context, tx pgx.Tx) (string, error) {
	return (Principal{issuer: "guest", subject: token()}).NewSession(ctx, tx, "")
}

func (p *Provider) sessionIssuer(guest bool) string {
	if guest {
		return "guest"
	}
	if p.Local {
		return "local"
	}
	return p.issuer
}

const validSession = `s.digest=$1 AND s.owner_id=a.id AND a.issuer=$2
 AND (CASE WHEN a.issuer='guest' THEN s.created > now()-interval '90 days'
 ELSE s.seen > now()-interval '7 days' AND s.created > now()-interval '30 days' END)`

// Concurrent reads can share a session. KEY SHARE still orders them against
// sign-out and guest retirement. Scope RLS in the same statement as validation.
func (p *Provider) ReadSession(ctx context.Context, tx pgx.Tx, secret string, guest bool) (string, error) {
	if len(secret) != 43 {
		return "", pgx.ErrNoRows
	}
	key := sha256.Sum256([]byte(secret))
	var id string
	err := tx.QueryRow(ctx, `SELECT set_config('app.owner',s.owner_id::text,true)
 FROM sessions s JOIN accounts a ON a.id=s.owner_id WHERE `+validSession+
		" FOR KEY SHARE OF s", key[:], p.sessionIssuer(guest)).Scan(&id)
	return id, err
}

// Delay the exclusive update until just before commit. Concurrent reads can
// finish out of order, so never move the idle-expiry clock backwards.
func TouchSession(ctx context.Context, tx pgx.Tx, secret string) error {
	key := sha256.Sum256([]byte(secret))
	_, err := tx.Exec(ctx, "UPDATE sessions SET seen=now() WHERE digest=$1 AND seen<now()", key[:])
	return err
}

func (p *Provider) Session(ctx context.Context, tx pgx.Tx, secret string, logout, guest bool) (string, error) {
	if len(secret) != 43 {
		return "", pgx.ErrNoRows
	}
	key := sha256.Sum256([]byte(secret))
	var id string
	issuer := p.sessionIssuer(guest)
	q := `UPDATE sessions s SET seen=greatest(s.seen,now()) FROM accounts a WHERE ` + validSession + ` RETURNING s.owner_id::text`
	if logout {
		q = "DELETE FROM sessions s USING accounts a WHERE s.digest=$1 AND s.owner_id=a.id AND a.issuer=$2 RETURNING s.owner_id::text"
	}
	err := tx.QueryRow(ctx, q, key[:], issuer).Scan(&id)
	if err != nil || logout {
		return id, err
	}
	_, err = tx.Exec(ctx, "SELECT set_config('app.owner',$1,true)", id)
	if err == nil {
		_, err = tx.Exec(ctx, "INSERT INTO plans(owner_id) VALUES($1) ON CONFLICT DO NOTHING", id)
	}
	return id, err
}

func SessionEmail(ctx context.Context, tx pgx.Tx, owner, secret string) (string, error) {
	key := sha256.Sum256([]byte(secret))
	var email string
	err := tx.QueryRow(ctx, "SELECT coalesce(login_email,'') FROM sessions WHERE digest=$1 AND owner_id=$2", key[:], owner).Scan(&email)
	return email, err
}
