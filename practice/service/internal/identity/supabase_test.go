package identity

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type responder func(*http.Request) (*http.Response, error)

func (fn responder) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func TestRejectUnverifiedIdentity(t *testing.T) {
	for _, body := range []string{
		`{"access_token":"x","user":{"id":"b57af884-983c-4e9c-906c-0a2adfe893a6","email":"a@example.com"}}`,
		`{"access_token":"x","user":{"id":"spoof","email":"a@example.com","email_confirmed_at":"yes"}}`,
		`{"access_token":"x","user":{"id":"b57af884-983c-4e9c-906c-0a2adfe893a6","email":"a@example.com","email_confirmed_at":"yes","is_anonymous":true}}`,
	} {
		provider := supabaseAuth{base: "https://example.com", http: &http.Client{Transport: responder(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}}
		_, err := provider.exchange(context.Background(), Callback{Secret: token(), Code: "valid-format"})
		if !errors.Is(err, ErrInvalidLink) {
			t.Fatal("expected grant rejection")
		}
	}
}
func TestSupabaseOrigin(t *testing.T) {
	t.Setenv("SUPABASE_URL", "https://abcdefghijklmnopqrst.supabase.co")
	t.Setenv("SUPABASE_PUBLISHABLE_KEY", "sb_publishable_example")
	if _, err := configureSupabase("https://example.org"); err != nil {
		t.Fatal(err)
	}
	for _, origin := range []string{"http://example.org", "https://example.org/path", "https://example.org?account=x", "https://user@example.org"} {
		if _, err := configureSupabase(origin); err == nil {
			t.Fatal("accepted invalid origin")
		}
	}
	t.Setenv("SUPABASE_URL", "http://127.0.0.1:55442")
	t.Setenv("SUPABASE_PUBLISHABLE_KEY", "local-test")
	if _, err := configureSupabase("https://example.org"); err == nil {
		t.Fatal("local test sign-in available on public origin")
	}
}
