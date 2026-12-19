package main

import (
	"context"
	"crypto/sha256"
	"flag"
	"fmt"
	"github.com/jackc/pgx/v5"
	"log"
	"os"
	"path/filepath"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func main() {
	checkOnly := flag.Bool("check", false, "Check database access without applying migrations")
	flag.Parse()
	ctx := context.Background()
	if os.Getenv("ADMIN_DATABASE_URL") == "" || (!*checkOnly && len(os.Getenv("RUNTIME_PASSWORD")) < 20) {
		log.Fatal("Configure database credentials first")
	}
	db, err := pgx.Connect(ctx, os.Getenv("ADMIN_DATABASE_URL"))
	if err != nil {
		log.Fatal("Cannot connect to PostgreSQL. Check the connection URI, password and TLS settings.")
	}
	defer db.Close(ctx)
	tx, err := db.Begin(ctx)
	check(err)
	defer tx.Rollback(ctx)
	linked := os.Getenv("AUTH_MODE") == "supabase"
	if linked {
		var safe bool
		check(tx.QueryRow(ctx, `SELECT
   to_regclass('auth.users') IS NOT NULL AND
   ((to_regnamespace('revisit') IS NULL AND to_regrole('study_app') IS NULL) OR
    (to_regclass('revisit.migrations') IS NOT NULL AND
     EXISTS(SELECT FROM pg_roles WHERE rolname='study_app' AND NOT (rolsuper OR rolbypassrls OR rolcreaterole OR rolcreatedb))))`).Scan(&safe))
		if !safe || os.Getenv("REVISIT_SCHEMA") != "revisit" {
			log.Fatal("Requires Supabase Auth and an unused schema and role, or an existing Revisit installation")
		}
	}
	if *checkOnly {
		log.Print("Connected to PostgreSQL and verified the database target.")
		return
	}
	if os.Getenv("REVISIT_SCHEMA") == "revisit" {
		_, err = tx.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS revisit; REVOKE ALL ON SCHEMA revisit FROM PUBLIC; SET LOCAL search_path TO revisit")
		check(err)
	}
	_, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(764003);
 CREATE TABLE IF NOT EXISTS migrations (file text PRIMARY KEY, checksum text NOT NULL);`)
	check(err)
	var stmt string
	check(tx.QueryRow(ctx, `SELECT CASE WHEN EXISTS (SELECT 1 FROM pg_roles WHERE rolname='study_app') THEN '' ELSE format('CREATE ROLE study_app LOGIN PASSWORD %L', $1::text) END`, os.Getenv("RUNTIME_PASSWORD")).Scan(&stmt))
	if stmt != "" {
		_, err = tx.Exec(ctx, stmt)
		check(err)
	}
	if os.Getenv("REVISIT_SCHEMA") == "revisit" {
		_, err = tx.Exec(ctx, "GRANT USAGE ON SCHEMA revisit TO study_app; ALTER ROLE study_app SET search_path TO revisit")
		check(err)
	}
	files, err := filepath.Glob("../../database/migrations/*.sql")
	check(err)
	if len(files) == 0 {
		log.Fatal("Run from apps/api/")
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		check(err)
		sum := fmt.Sprintf("%x", sha256.Sum256(data))
		var prior string
		err = tx.QueryRow(ctx, "SELECT checksum FROM migrations WHERE file=$1", filepath.Base(file)).Scan(&prior)
		if err == nil {
			if prior != sum {
				log.Fatal("Applied migration changed: ", file)
			}
			continue
		}
		if err != pgx.ErrNoRows {
			check(err)
		}
		_, err = tx.Exec(ctx, string(data))
		check(err)
		_, err = tx.Exec(ctx, "INSERT INTO migrations VALUES ($1,$2)", filepath.Base(file), sum)
		check(err)
		log.Print("Applied ", file)
	}
	if linked {
		// auth.users is managed by Supabase. No grants or triggers in auth or public.
		_, err = tx.Exec(ctx, `DO $owner$ BEGIN
  IF NOT EXISTS (SELECT FROM pg_constraint WHERE conrelid='accounts'::regclass AND conname='supabase_auth_owner') THEN
   ALTER TABLE accounts ADD CONSTRAINT supabase_auth_owner FOREIGN KEY (supabase_user_id) REFERENCES auth.users(id) ON DELETE CASCADE;
  END IF;
  END $owner$;
  REVOKE ALL ON SCHEMA revisit FROM anon, authenticated, service_role;`)
		check(err)
	}
	check(tx.Commit(ctx))
}
