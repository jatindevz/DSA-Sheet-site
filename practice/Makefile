SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c
export PATH := $(CURDIR)/.local/go/bin:$(CURDIR)/.local:$(PATH)
export GOCACHE := $(CURDIR)/.local/go-cache
export GOFLAGS := -buildvcs=false
COMPOSE := docker compose --project-name revisit-supabase -f compose.supabase.yaml --env-file .local/supabase.env
export SOURCE
.PHONY: setup db migrate import dev start api build check test integration e2e generate stop

setup: migrate
	cd service && go mod download
	cd experience && npm ci
	@if [[ -n "$$SOURCE" ]]; then $(MAKE) import; else echo 'Run make import SOURCE=/path/to/content for the first catalog.'; fi

.local/supabase.env:
	bash ops/supabase-local.sh

db: .local/supabase.env
	$(COMPOSE) up -d --wait

migrate: db
	@set -a; source .local/supabase.env; cd service; go run ./cmd/setup

import: .local/supabase.env
	@test -n "$$SOURCE" || { echo "Pass SOURCE as the path to the catalog root."; exit 2; }
	@set -a; source .local/supabase.env; src=$$(realpath "$$SOURCE"); cd service; go run ./cmd/catalog -source "$$src"

api:
	mkdir -p .local
	cd service && go build -o ../.local/gateway ./cmd/api

dev: migrate api
	bash ops/run.sh dev

start: db
	bash ops/run.sh start

generate:
	cd service && sqlc generate
	cd contracts && npm ci
	cd experience && npm run contract

build: api
	cd experience && npm run build

test:
	node ops/supabase-config.test.mjs
	cd service && go test ./...

check: test
	cd service && go vet ./...
	cd experience && npm run check

integration: .local/supabase.env
	@source .local/supabase.env; cd service; TEST_DATABASE_URL="$$DATABASE_URL" go test -count=1 ./...

e2e:
	cd experience && npm run e2e

stop:
	$(COMPOSE) stop

.PHONY: vercel-check production-check
vercel-check: check api
	node assurance/release-files.mjs
	cd contracts && npm ci && npm audit --audit-level=low
	node contracts/validate-vercel.mjs
	cd experience && npm audit --audit-level=low && npm run build:vercel
	# Match the function runtime, which cannot require ES modules from CommonJS.
	node --no-experimental-require-module assurance/vercel.mjs

production-check: api
	node ops/vercel-env.mjs

.PHONY: hosted-check hosted-setup hosted auth-test-db auth-test
hosted-check:
	node ops/supabase.mjs hosted check

hosted-setup:
	node ops/supabase.mjs hosted setup

hosted: build
	node ops/supabase.mjs hosted start

auth-test-db:
	bash ops/auth-test.sh
	node ops/supabase.mjs test setup

auth-test: build auth-test-db
	cd experience && npm run e2e -- --config=playwright.auth.config.ts
