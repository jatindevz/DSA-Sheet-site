// Package runtimecfg validates the private Vercel service's runtime inputs.
package runtimecfg

import (
	"crypto/x509"
	"encoding/base64"
	"errors"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	project     = regexp.MustCompile(`^https://([a-z0-9]{20})\.supabase\.co$`)
	sessionHost = regexp.MustCompile(`^[a-z0-9-]+\.pooler\.supabase\.com$`)
	invalid     = errors.New("invalid restricted Revisit database configuration")
)

// Ignore generic DATABASE_URL values on Vercel. A linked integration may
// supply a database owner URL, which must never reach the application.
func Database() (*pgxpool.Config, error) {
	if os.Getenv("VERCEL") != "1" {
		if os.Getenv("DATABASE_URL") == "" {
			return nil, invalid
		}
		return pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	}
	if os.Getenv("AUTH_MODE") != "supabase" || !strings.HasPrefix(os.Getenv("APP_ORIGIN"), "https://") {
		return nil, invalid
	}
	match := project.FindStringSubmatch(os.Getenv("SUPABASE_URL"))
	u, err := url.Parse(os.Getenv("REVISIT_DATABASE_URL"))
	if len(match) != 2 || err != nil || u.Scheme != "postgres" && u.Scheme != "postgresql" ||
		u.User == nil || u.Path != "/postgres" || u.Fragment != "" || (u.Port() != "" && u.Port() != "5432") {
		return nil, invalid
	}
	ref := match[1]
	direct := u.Hostname() == "db."+ref+".supabase.co" && u.User.Username() == "study_app"
	pooler := sessionHost.MatchString(u.Hostname()) && u.User.Username() == "study_app."+ref
	password, _ := u.User.Password()
	if (!direct && !pooler) || password == "" {
		return nil, invalid
	}
	// Normalize all driver options. Never depend on an absolute CA path from
	// a developer laptop or accept unverified TLS, alternate hosts or roles.
	u.RawQuery = "sslmode=verify-full&connect_timeout=8"
	cfg, err := pgxpool.ParseConfig(u.String())
	if err != nil || cfg.ConnConfig.TLSConfig == nil || cfg.ConnConfig.TLSConfig.InsecureSkipVerify ||
		cfg.ConnConfig.Host != u.Hostname() || cfg.ConnConfig.User != u.User.Username() ||
		len(cfg.ConnConfig.Fallbacks) != 0 {
		return nil, invalid
	}
	if root := os.Getenv("REVISIT_DB_CA_BASE64"); root != "" {
		pem, err := base64.StdEncoding.DecodeString(root)
		roots := x509.NewCertPool()
		if err != nil || !roots.AppendCertsFromPEM(pem) {
			return nil, invalid
		}
		cfg.ConnConfig.TLSConfig.RootCAs = roots
	}
	cfg.MaxConns = 3
	cfg.MinConns = 0
	cfg.MaxConnIdleTime = 60 * time.Second
	cfg.MaxConnLifetime = 15 * time.Minute
	cfg.MaxConnLifetimeJitter = time.Minute
	return cfg, nil
}

func Address(local string) (string, error) {
	if os.Getenv("VERCEL") != "1" {
		return local, nil
	}
	port, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil || port < 1 || port > 65535 {
		return "", errors.New("invalid service PORT")
	}
	return ":" + strconv.Itoa(port), nil
}
