SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c
export PATH := $(CURDIR)/.local/go/bin:$(CURDIR)/.local:$(PATH)
export GOCACHE := $(CURDIR)/.local/go-cache
export GOFLAGS := -buildvcs=false
COMPOSE := docker compose --project-name revisit-supabase -f ops/compose/local.yaml --env-file .local/supabase.env
SOURCE ?= .local/catalog-source
export SOURCE
.PHONY: help setup install db migrate import dev start api build check test integration e2e generate stop

help:
	@printf '%s\n' \
	  'make install       Install dependencies only' \
	  'make setup         Install, migrate the local database and load the local catalog if present' \
	  'make dev           Start local development' \
	  'make check         Run unit tests, vet and type checks' \
	  'make build         Build both apps for local use' \
	  'make vercel-check  Validate the production build without deploying' \
	  'See README.md for setup and scripts/README.md for additional tests.'

setup: install migrate
	@if [[ -d "$$SOURCE" ]]; then $(MAKE) import; else echo 'No catalog found. Run make import SOURCE=/path/to/snapshot to populate the local database.'; fi

install:
	cd apps/api && go mod download
	cd apps/web && npm ci
	cd packages/contracts && npm ci

.local/supabase.env:
	bash ops/supabase-local.sh

db: .local/supabase.env
	$(COMPOSE) up -d --wait

migrate: db
	@set -a; source .local/supabase.env; cd apps/api; go run ./cmd/setup

import: .local/supabase.env
	@test -n "$$SOURCE" || { echo "Pass SOURCE as the path to the catalog root."; exit 2; }
	@set -a; source .local/supabase.env; src=$$(realpath "$$SOURCE"); cd apps/api; go run ./cmd/catalog -source "$$src"

api:
	mkdir -p .local
	cd apps/api && go build -o ../../.local/gateway ./cmd/api

dev: migrate api
	bash ops/run.sh dev

start: db
	bash ops/run.sh start

generate:
	cd apps/api && sqlc generate
	cd packages/contracts && npm ci
	cd apps/web && npm run contract

build: api
	cd apps/web && npm run build

test:
	node ops/supabase-config.test.mjs
	cd apps/api && go test ./...

check: test
	cd apps/api && go vet ./...
	cd apps/web && npm run check

integration: .local/supabase.env
	@source .local/supabase.env; cd apps/api; TEST_DATABASE_URL="$$DATABASE_URL" go test -count=1 ./...

e2e:
	cd apps/web && npm run e2e

stop:
	$(COMPOSE) stop

.PHONY: vercel-check production-check
vercel-check: check api
	node scripts/release-files.mjs
	cd packages/contracts && npm ci && npm audit --audit-level=low
	node packages/contracts/validate-vercel.mjs
	cd apps/web && npm audit --audit-level=low && npm run build:vercel
	# Match the function runtime, which cannot require ES modules from CommonJS.
	node --no-experimental-require-module scripts/vercel.mjs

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
	cd apps/web && npm run e2e -- --config=playwright.auth.config.ts
