package runtimecfg

import (
	"testing"
)

func TestProductionSettings(t *testing.T) {
	t.Setenv("VERCEL", "1")
	t.Setenv("AUTH_MODE", "supabase")
	t.Setenv("APP_ORIGIN", "https://revisit.example")
	t.Setenv("SUPABASE_URL", "https://abcdefghijklmnopqrst.supabase.co")
	t.Setenv("REVISIT_DB_CA_BASE64", "")
	t.Setenv("DATABASE_URL", "postgres://postgres:unused@localhost/postgres")
	t.Setenv("REVISIT_DATABASE_URL", "")
	if _, err := Database(); err == nil {
		t.Fatal("accepted generic owner URL")
	}
	for _, bad := range []string{
		"postgres://postgres:example@db.abcdefghijklmnopqrst.supabase.co/postgres",
		"postgres://study_app:example@db.zyxwvutsrqponmlkjihg.supabase.co/postgres",
		"postgres://study_app.abcdefghijklmnopqrst:example@aws-0-test.pooler.supabase.com:6543/postgres",
		"postgres://study_app:example@localhost/postgres",
	} {
		t.Setenv("REVISIT_DATABASE_URL", bad)
		if _, err := Database(); err == nil {
			t.Fatal("accepted invalid configuration")
		}
	}
	t.Setenv("REVISIT_DATABASE_URL", "postgres://study_app.abcdefghijklmnopqrst:example@aws-0-test.pooler.supabase.com:5432/postgres?sslmode=disable&pool_max_conns=80&host=localhost")
	cfg, err := Database()
	if err != nil || cfg.MaxConns != 3 || cfg.ConnConfig.TLSConfig == nil || cfg.ConnConfig.TLSConfig.InsecureSkipVerify || cfg.ConnConfig.TLSConfig.ServerName != "aws-0-test.pooler.supabase.com" {
		t.Fatal("expected restricted and verified TLS")
	}
	t.Setenv("REVISIT_DB_CA_BASE64", "not a certificate")
	if _, err := Database(); err == nil {
		t.Fatal("accepted invalid CA")
	}
	t.Setenv("PORT", "8081")
	if addr, err := Address("localhost:8190"); err != nil || addr != ":8081" {
		t.Fatal("ignored service PORT")
	}
	t.Setenv("PORT", "")
	if _, err := Address(""); err == nil {
		t.Fatal("missing service port")
	}
	t.Setenv("VERCEL", "")
	if addr, err := Address("127.0.0.1:8189"); err != nil || addr != "127.0.0.1:8189" {
		t.Fatal("changed local binding")
	}
}
