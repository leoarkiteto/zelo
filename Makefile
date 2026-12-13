.PHONY: run build dev migrate templ tailwind test check

# Load configuration from the gitignored .env (see .env.example) and export it
# to sub-commands, so `make run`/`make dev`/`make migrate` work from any shell.
-include .env
export DATABASE_URL SESSION_SECRET PASSWORD_PEPPER APP_ENV HTTP_ADDR REDIS_URL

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
