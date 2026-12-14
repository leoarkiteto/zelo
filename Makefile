.PHONY: run build dev migrate seed templ tailwind test lint check db-up db-down e2e e2e-ui e2e-prepare

# Load configuration from the gitignored .env (see .env.example) and export it
# to sub-commands, so `make run`/`make dev`/`make migrate` work from any shell.
-include .env
export DATABASE_URL SESSION_SECRET PASSWORD_PEPPER APP_ENV HTTP_ADDR REDIS_URL

# ---------------------------------------------------------------------------
# Browser E2E (Playwright, see docs/adr/0006-e2e-com-playwright-em-node.md)
#
# The e2e environment is defined here, not read from .env: every app variable
# exported above is overridden for the e2e targets, so a developer's .env can
# never point the suite at the dev database (zelo) or Redis DB 0.
# This is the single source of the e2e defaults (database URL, Redis URL, port);
# resetdb, playwright.config.ts and the fixtures read them from the environment
# and fail when they are missing. E2E_DATABASE_URL / E2E_REDIS_URL / E2E_PORT
# override the defaults. E2E_ARGS passes extra arguments to Playwright, e.g.
# `make e2e E2E_ARGS=specs/auth.spec.ts`.
# The two secrets below are test-only values used solely by these targets (and
# CI); they are never production configuration.
# ---------------------------------------------------------------------------
E2E_DATABASE_URL ?= postgres://zelo:zelo@localhost:5432/zelo_e2e?sslmode=disable
E2E_REDIS_URL ?= redis://localhost:6379/15
E2E_PORT ?= 8090
E2E_BASE_URL := http://localhost:$(E2E_PORT)
E2E_ARGS ?=
E2E_SESSION_SECRET := e2e-test-only-session-secret-not-for-production
E2E_PASSWORD_PEPPER := e2e-test-only-password-pepper-not-for-production

e2e e2e-ui e2e-prepare: export DATABASE_URL := $(E2E_DATABASE_URL)
e2e e2e-ui e2e-prepare: export E2E_DATABASE_URL := $(E2E_DATABASE_URL)
e2e e2e-ui e2e-prepare: export REDIS_URL := $(E2E_REDIS_URL)
e2e e2e-ui e2e-prepare: export E2E_REDIS_URL := $(E2E_REDIS_URL)
e2e e2e-ui e2e-prepare: export E2E_PORT := $(E2E_PORT)
e2e e2e-ui e2e-prepare: export E2E_BASE_URL := $(E2E_BASE_URL)
e2e e2e-ui e2e-prepare: export HTTP_ADDR := :$(E2E_PORT)
e2e e2e-ui e2e-prepare: export APP_ENV := development
e2e e2e-ui e2e-prepare: export SESSION_SECRET := $(E2E_SESSION_SECRET)
e2e e2e-ui e2e-prepare: export PASSWORD_PEPPER := $(E2E_PASSWORD_PEPPER)
e2e e2e-ui e2e-prepare: export UPLOAD_DIR := e2e/.uploads

# e2e-prepare installs tooling, recreates zelo_e2e + Redis DB 15, migrates,
# seeds and builds bin/web. resetdb runs first so an unsafe target fails fast.
e2e-prepare:
	@if [ ! -d node_modules ] || [ package-lock.json -nt node_modules/.package-lock.json ]; then npm ci; fi
	npx playwright install $(if $(CI),--with-deps )chromium
	go run ./e2e/resetdb
	go run ./cmd/web -migrate
	go run ./cmd/web -seed
	go build -o bin/web ./cmd/web

e2e: e2e-prepare
	npx playwright test -c e2e/playwright.config.ts $(E2E_ARGS)

e2e-ui: e2e-prepare
	npx playwright test -c e2e/playwright.config.ts --ui $(E2E_ARGS)

run:
	go run ./cmd/web

build:
	go build -o bin/web ./cmd/web

dev: templ tailwind
	air

migrate:
	go run ./cmd/web -migrate

seed:
	go run ./cmd/web -seed

templ:
	templ generate

tailwind:
	npx @tailwindcss/cli -i ./assets/css/input.css -o ./web/static/css/output.css

test:
	go test ./...

lint:
	@files=$$(git ls-files '*.go') || exit 1; \
	if [ -n "$$files" ]; then \
		unformatted=$$(gofmt -l $$files) || exit 1; \
		if [ -n "$$unformatted" ]; then \
			echo "gofmt needed (run gofmt -w on these files):"; \
			echo "$$unformatted"; \
			exit 1; \
		fi; \
	fi
	go vet ./...

check:
	go test ./...
	scripts/check-feature-boundaries.sh
	scripts/check-template-atomic-boundaries.sh
	scripts/check-no-inline-svg.sh

db-up:
	docker-compose up -d

db-down:
	docker-compose down
