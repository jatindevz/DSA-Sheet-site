package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jatindevz/DSA-Sheet-site/apps/api/internal/identity"
	"github.com/jatindevz/DSA-Sheet-site/apps/api/internal/library/catalogdb"
	"github.com/jatindevz/DSA-Sheet-site/apps/api/internal/practice"
	"github.com/jatindevz/DSA-Sheet-site/apps/api/internal/runtimecfg"
)

type api struct {
	db   *pgxpool.Pool
	auth *identity.Provider
	now  func() time.Time
}
type endpoint func(practice.Store, *http.Request) (any, error)

func decode[T any](r *http.Request) (T, error) {
	var v T
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&v) != nil || dec.Decode(new(any)) != io.EOF {
		return v, practice.Fault{Code: 400, Message: "Invalid request body."}
	}
	return v, nil
}
func page(r *http.Request) int {
	v := r.URL.Query().Get("page")
	if v == "" {
		return 1
	}
	n, _ := strconv.Atoi(v)
	return n
}
func (a api) routes() http.Handler {
	m := http.NewServeMux()
	register := func(pattern string, private, transaction bool, fn endpoint) {
		m.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			id := fmt.Sprintf("%x", rand.Text()[:10])
			w.Header().Set("X-Request-ID", id)
			w.Header().Set("Cache-Control", "private, no-store")
			w.Header().Set("Content-Type", "application/json")
			r.Body = http.MaxBytesReader(w, r.Body, 65536)
			ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
			defer cancel()
			var res any
			var err error
			if transaction {
				res, err = a.run(ctx, r.WithContext(ctx), private, fn)
			} else {
				res, err = fn(practice.Store{Ctx: ctx}, r.WithContext(ctx))
			}
			status := 200
			if err != nil {
				f := practice.Fault{Code: 503, Message: "Practice is temporarily unavailable. Try again."}
				if errors.Is(err, pgx.ErrNoRows) {
					f = practice.Fault{Code: 404, Message: "This item is unavailable."}
				} else if !errors.As(err, &f) {
					slog.Error("request failed", "id", id, "type", fmt.Sprintf("%T", err))
				}
				status = f.Code
				w.Header().Set("Content-Type", "application/problem+json")
				res = map[string]any{"type": "about:blank", "status": status, "title": http.StatusText(status), "detail": f.Message, "requestId": id}
			}
			if png, ok := res.([]byte); ok {
				w.Header().Set("Content-Type", "image/png")
				w.Header().Set("Cache-Control", "public,max-age=300")
				w.Write(png)
			} else {
				w.WriteHeader(status)
				json.NewEncoder(w).Encode(res)
			}
			slog.Info("request", "route", pattern, "id", id, "status", status, "ms", time.Since(start).Milliseconds())
		})
	}
	handle := func(pattern string, private bool, fn endpoint) { register(pattern, private, true, fn) }
	// Never reserve a database connection while waiting for the email provider.
	auth := func(pattern string, fn endpoint) { register(pattern, false, false, fn) }
	auth("POST /auth/link", func(s practice.Store, r *http.Request) (any, error) {
		if !a.auth.IsSupabase() {
			return nil, pgx.ErrNoRows
		}
		body, err := decode[struct {
			Email string `json:"email"`
		}](r)
		if err != nil {
			return nil, err
		}
		secret, err := a.auth.SendLink(s.Ctx, body.Email)
		if err != nil {
			return nil, authFault(err)
		}
		return map[string]string{"secret": secret}, nil
	})
	auth("POST /session", func(s practice.Store, r *http.Request) (any, error) {
		c, err := decode[identity.Callback](r)
		if err != nil {
			return nil, err
		}
		v, err := a.auth.Verify(s.Ctx, c)
		if err != nil {
			return nil, authFault(err)
		}
		var secret string
		err = pgx.BeginFunc(s.Ctx, a.db, func(tx pgx.Tx) error {
			var e error
			secret, e = v.NewSession(s.Ctx, tx, r.Header.Get("X-Revisit-Guest"))
			return e
		})
		return map[string]string{"token": secret}, err
	})
	handle("POST /guest-session", false, func(s practice.Store, r *http.Request) (any, error) {
		secret, err := identity.NewGuest(s.Ctx, s.Tx)
		return map[string]string{"token": secret}, err
	})
	handle("GET /session", true, func(s practice.Store, r *http.Request) (any, error) {
		email, err := identity.SessionEmail(s.Ctx, s.Tx, s.Owner, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		return map[string]string{"email": email}, err
	})
	auth("GET /authorize", func(s practice.Store, r *http.Request) (any, error) {
		if a.auth.Local || a.auth.IsSupabase() {
			return nil, pgx.ErrNoRows
		}
		url, v := a.auth.Begin()
		return map[string]string{"url": url, "secret": v}, nil
	})
	handle("DELETE /session", true, func(s practice.Store, r *http.Request) (any, error) { return true, nil })
	handle("GET /v1/me/sheets", false, func(s practice.Store, r *http.Request) (any, error) {
		q := r.URL.Query()
		return s.Sheets(q.Get("sheet"), q.Get("summary") == "true")
	})
	handle("GET /v1/me/reviews", false, func(s practice.Store, r *http.Request) (any, error) { return s.Reviews(page(r)) })
	handle("GET /v1/me/agenda", false, func(s practice.Store, r *http.Request) (any, error) { return s.Agenda() })
	handle("GET /v1/me/history", false, func(s practice.Store, r *http.Request) (any, error) { return s.History(page(r)) })
	handle("PUT /v1/me/plan", true, func(s practice.Store, r *http.Request) (any, error) {
		p, err := decode[practice.Plan](r)
		if err != nil {
			return nil, err
		}
		return s.SavePlan(p)
	})
	handle("PUT /v1/me/notes/{id}", true, func(s practice.Store, r *http.Request) (any, error) {
		n, err := decode[practice.Note](r)
		if err != nil {
			return nil, err
		}
		return s.SaveNote(r.PathValue("id"), n)
	})
	for _, kind := range []string{"reviews", "attempts"} {
		handle("POST /v1/me/"+kind, true, func(s practice.Store, r *http.Request) (any, error) {
			v, err := decode[practice.Result](r)
			if err != nil {
				return nil, err
			}
			return s.Record(v, kind == "reviews")
		})
	}
	handle("GET /v1/facets", false, func(s practice.Store, r *http.Request) (any, error) {
		repo := catalogdb.New(s.Tx)
		topics, err := repo.Topics(s.Ctx)
		if err != nil {
			return nil, err
		}
		companies := []string{}
		if a.auth.Local {
			companies, err = repo.Companies(s.Ctx)
		}
		return map[string]any{"topics": topics, "companies": companies}, err
	})
	handle("GET /v1/exercises", false, func(s practice.Store, r *http.Request) (any, error) {
		q := r.URL.Query()
		if q.Get("company") != "" && !a.auth.Local {
			return nil, pgx.ErrNoRows
		}
		return s.Explore(q.Get("q"), q.Get("kind"), q.Get("topic"), q.Get("difficulty"), q.Get("company"), page(r))
	})
	handle("GET /v1/exercises/{id}", false, func(s practice.Store, r *http.Request) (any, error) { return s.Detail(r.PathValue("id")) })
	handle("GET /v1/figures/{digest}", false, func(s practice.Store, r *http.Request) (any, error) {
		return catalogdb.New(s.Tx).Figure(s.Ctx, r.PathValue("digest"))
	})
	return m
}
func (a api) run(ctx context.Context, r *http.Request, private bool, fn endpoint) (any, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	store := practice.Store{Ctx: ctx, Tx: tx, Now: a.now()}
	auth := r.Header.Get("Authorization")
	var refresh string
	if private || auth != "" {
		secret, member := strings.CutPrefix(auth, "Bearer ")
		guest := false
		if !member && strings.HasPrefix(r.URL.Path, "/v1/") {
			secret, guest = strings.CutPrefix(auth, "Guest ")
		}
		if !member && !guest {
			return nil, practice.Fault{Code: 401, Message: "Invalid session."}
		}
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			store.Owner, err = a.auth.ReadSession(ctx, tx, secret, guest)
			if !guest { // Guest expiry is based on creation time alone.
				refresh = secret
			}
		} else {
			store.Owner, err = a.auth.Session(ctx, tx, secret, r.Method == "DELETE", guest)
		}
		if err == pgx.ErrNoRows {
			return nil, practice.Fault{Code: 401, Message: "Session expired. Reload the page and try again."}
		}
		if err != nil {
			return nil, err
		}
	}
	res, err := fn(store, r)
	if err != nil {
		return nil, err
	}
	if refresh != "" {
		if err := identity.TouchSession(ctx, tx, refresh); err != nil {
			return nil, err
		}
	}
	return res, tx.Commit(ctx)
}
func authFault(err error) error {
	switch {
	case errors.Is(err, identity.ErrInvalidEmail):
		return practice.Fault{Code: 422, Message: "Enter a valid email address."}
	case errors.Is(err, identity.ErrSlowDown):
		return practice.Fault{Code: 429, Message: "Please wait before requesting another link."}
	case errors.Is(err, identity.ErrUnavailable):
		return practice.Fault{Code: 503, Message: "Email sign-in is temporarily unavailable."}
	default:
		return practice.Fault{Code: 401, Message: "Could not verify sign-in."}
	}
}

func main() {
	checkOnly := flag.Bool("check", false, "Verify the configured runtime and exit before serving")
	flag.Parse()
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	config, err := runtimecfg.Database()
	if err != nil {
		panic("Check the restricted database settings")
	}
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		panic("Invalid database configuration")
	}
	defer db.Close()
	var restricted bool
	err = db.QueryRow(ctx, "SELECT NOT (rolsuper OR rolbypassrls) FROM pg_roles WHERE rolname=current_user").Scan(&restricted)
	if err != nil || !restricted {
		panic("A reachable database and restricted runtime role are required")
	}
	auth, err := identity.Configure(ctx)
	if err != nil {
		panic("Check authentication settings and issuer")
	}
	addr := "127.0.0.1:8189"
	if auth.IsSupabase() {
		addr = "127.0.0.1:8190"
		if os.Getenv("APP_ORIGIN") == "http://127.0.0.1:5175" {
			addr = "127.0.0.1:8191"
		}
		var ready bool
		err = db.QueryRow(ctx, `SELECT current_user='study_app' AND current_schema='revisit'
   AND EXISTS(SELECT FROM pg_constraint WHERE conrelid='accounts'::regclass AND conname='supabase_auth_owner')
   AND EXISTS(SELECT FROM pg_attribute WHERE attrelid='annotations'::regclass AND attname='imported_notes' AND NOT attisdropped)
   AND row_security_active('accounts') AND has_table_privilege('accounts','DELETE')
   AND EXISTS(SELECT FROM pg_policy WHERE polrelid='accounts'::regclass AND polname='retire_merged_guest')
   AND EXISTS(SELECT FROM placements)`).Scan(&ready)
		if err != nil || !ready {
			panic("Supabase setup and catalog import required")
		}
	}
	if *checkOnly {
		slog.Info("Verified restricted database access and application readiness")
		return
	}
	addr, err = runtimecfg.Address(addr)
	if err != nil {
		panic("Check the service port")
	}
	srv := http.Server{Addr: addr, Handler: api{db, auth, time.Now}.routes(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second}
	slog.Info("Listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}
