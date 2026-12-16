# zelo

GOTTH web app — **Go** + **OAuth** + **Tailwind CSS** + **HTMX** + **Templ**, plus a pinned Alpine.js CSP build for client-local interaction state.

Layout follows the [golang-standards/project-layout](https://github.com/golang-standards/project-layout) conventions, extended with feature-first vertical slices (see the project constitution and `specs/004-feature-folder-isolation/contracts/feature-folder-layout.md`).

## Running locally

### Prerequisites

- **Go** 1.27+ (see `go.mod`)
- **Node.js + npm** (for the pinned Tailwind CLI)
- **Docker** with Docker Compose (for PostgreSQL + Redis)
- **templ** CLI — `go install github.com/a-h/templ/cmd/templ@latest` (pinned in `tools/tools.go`)
- **air** (optional, live reload for `make dev`) — `go install github.com/air-verse/air@latest`

### Steps

```bash
# 1. Configure the environment (the Makefile loads .env automatically)
cp .env.example .env
#    then set SESSION_SECRET and PASSWORD_PEPPER, e.g. with: openssl rand -hex 32

# 2. Start PostgreSQL and Redis
docker compose up -d

# 3. Install frontend tooling and build the CSS
npm install
make tailwind

# 4. Generate templ components (re-run after editing any *.templ file)
make templ

# 5. Apply database migrations (they also run automatically on startup)
make migrate

# 6. (Optional) Load demo data — see "Development seed" below
set -a && source .env && set +a && go run ./cmd/web -seed

# 7. Run the app
make run        # or `make dev` for live reload with air
```

The app listens on `HTTP_ADDR` (default `:8080`) — open <http://localhost:8080>.

### Make targets

| Target          | What it does                                                              |
| --------------- | ------------------------------------------------------------------------- |
| `make run`      | Run the web server (`go run ./cmd/web`)                                   |
| `make dev`      | Run with live reload via `air` (rebuilds on changes; run `make templ` / `make tailwind` yourself) |
| `make build`    | Build the binary to `bin/web`                                             |
| `make migrate`  | Apply pending migrations and exit                                         |
| `make templ`    | Regenerate `*_templ.go` from `.templ` files                               |
| `make tailwind` | Compile `assets/css/input.css` to `web/static/css/output.css`             |
| `make test`     | Run unit tests (`go test ./...`)                                          |
| `make check`    | Run tests plus feature-boundary, template-boundary, and inline-SVG checks |
| `make e2e`      | Run the Playwright browser e2e suite (`E2E_ARGS=specs/auth.spec.ts` to narrow it) |
| `make e2e-ui`   | Same preparation, then open the Playwright UI                             |

Integration tests under `tests/` additionally require `TEST_DATABASE_URL` and
`TEST_REDIS_URL` pointing at a disposable PostgreSQL database and Redis instance.

### Browser e2e tests

`e2e/` holds a [Playwright](https://playwright.dev) suite (TypeScript, Chromium)
that drives the real binary in a browser, covering what the `httptest`
integration tests cannot: HTMX swaps, the Alpine CSP build and browser history.
It is Node tooling only (see [ADR 0006](docs/adr/0006-e2e-com-playwright-em-node.md)).

- **Prerequisites:** Node as pinned in `.nvmrc`, Go, and PostgreSQL + Redis
  running (`docker compose up -d`). `make e2e` runs `npm ci` and installs
  Chromium when needed.
- **Isolation:** the targets ignore `.env` and define their own environment.
  Each run recreates the throwaway database `zelo_e2e` and Redis DB 15
  (`go run ./e2e/resetdb`), migrates, seeds, builds `bin/web` and serves it on
  `:8090`. `resetdb` validates the *effective* database name as pgx parses it
  (so `?dbname=` / `?database=` overrides and `PGDATABASE` are checked too): it
  must end in `_e2e`, be a plain lowercase identifier of at most 63 bytes, and
  the URL must not carry both keys. It also refuses Redis DB 0. These rules
  have unit tests (`go test ./e2e/resetdb/...`, part of `make test`).
  The Makefile is the single source of the e2e defaults (database URL, Redis
  URL, port); `resetdb`, `playwright.config.ts` and `e2e/fixtures` read them
  from the environment and fail with "run through make e2e" when missing.
  Override with `E2E_DATABASE_URL` / `E2E_REDIS_URL` / `E2E_PORT`, but never
  point the first two at the dev database `zelo` or Redis DB 0.
- **Guard:** specs import from `e2e/fixtures`; any test with console errors,
  page errors, CSP violations or undeclared HTTP responses >= 400 fails unless
  it declares them with `allowedHttpErrors` / `allowedConsoleErrors` (declare
  lists of 2 or more entries with `allow(...)` from `e2e/fixtures`). The CSP
  check is dormant until the app sends a `Content-Security-Policy` header.
- **Server reuse:** outside CI a server already on `:8090` is reused and runs
  its own (possibly stale) build; close `make e2e-ui` before `make e2e`.
- **Reports:** failures leave `playwright-report/` and `test-results/`
  (gitignored).
- **CI:** `.github/workflows/ci.yml` has three jobs: `check` (vet, unit tests,
  boundary scripts, generated files up to date), `integration` (Go suite
  against PostgreSQL + Redis) and `e2e` (`make e2e`, uploading the Playwright
  report on failure).

## Directory layout

```
.
├── cmd/
│   └── web/                # main entrypoint — composition root that wires all features + shared modules
├── internal/               # private application code (not importable from outside this module)
│   ├── features/           # one folder per user-facing feature — fully self-contained vertical slices
│   │   ├── auth/           # registration, login, logout, password reset
│   │   │   ├── domain/     # feature-local domain types
│   │   │   ├── services/   # use cases
│   │   │   ├── handlers/   # HTTP handlers + RegisterRoutes
│   │   │   └── templates/  # feature-specific templ components (+ *_templ.go)
│   │   ├── directory/      # service provider directory (listings + categories)
│   │   │   ├── domain/
│   │   │   ├── services/
│   │   │   ├── handlers/
│   │   │   ├── repositories/   # listings + categories persistence
│   │   │   └── templates/
│   │   ├── management/     # roles + invitations administration
│   │   │   ├── domain/
│   │   │   ├── services/
│   │   │   ├── handlers/
│   │   │   └── templates/
│   │   └── home/           # dashboard + area shell
│   │       ├── handlers/
│   │       └── templates/
│   └── shared/             # cross-feature code — never duplicated into features
│       ├── config/         # env-based configuration loading + validation
│       ├── model/          # domain models / DTOs shared across layers
│       ├── middleware/     # request logging, auth guard, CSRF, panic recovery, security headers
│       ├── security/       # password hashing, session manager, CSRF, token primitives
│       ├── store/          # persistence: db open, migrations runner, shared repositories
│       ├── templates/      # shared layout + error templ components (+ *_templ.go)
│       ├── httpx/          # shared HTTP handler helpers (render, current user/session, CSRF form helper)
│       └── testutil/       # shared test database helper
├── assets/                 # source assets, compiled/built into web/static
│   ├── css/                # Tailwind input source (e.g. input.css)
│   └── js/                 # htmx script, custom JS
├── web/                    # web-app-specific components served to the client
│   └── static/             # built assets served by the web server
│       ├── css/            # compiled Tailwind output
│       ├── js/             # bundled htmx / app JS
│       └── img/            # images, favicons
├── migrations/             # SQL migrations (forward-only, applied by a minimal runner)
├── scripts/                # build/dev helpers (Tailwind watch, templ generate, migrate, new-feature)
├── tests/                  # full-app integration tests against PostgreSQL + Redis (require TEST_DATABASE_URL + TEST_REDIS_URL)
├── e2e/                    # Playwright browser e2e suite (specs, fixtures, resetdb helper) — run with `make e2e`
├── build/                  # packaging & CI — Dockerfile, .dockerignore
├── docs/                   # design docs, ADRs
└── tools/                  # helper tooling (templ, air, ...) pinned in tools.go
```

## GOTTH conventions

- **Go**: server-side app in `cmd/web` (composition root) + `internal/features/*` + `internal/shared/*`; module is `github.com/leoarkiteto/zelo`.
- **OAuth**: auth flows and session/CSRF primitives live in `internal/shared/security`; protect routes via `internal/shared/middleware`.
- **Sessions**: server-side login sessions are stored in Redis (the `redis` service in `docker-compose.yml`, configured via `REDIS_URL`); the PostgreSQL `sessions` table is no longer used.
- **Tailwind**: edit sources in `assets/css`, output the compiled stylesheet to `web/static/css` (keep built artifacts out of git or gitignore them). Tailwind is pinned as an npm devDependency — run `npm install` once, then `make tailwind`.
- **HTMX**: served from `web/static/js`. Pinned to v4.0.0 (`web/static/js/htmx.min.js`).
- **Alpine.js**: the CSP build (`@alpinejs/csp`, pinned to v3.17.2, served from `web/static/js/alpine-csp.min.js`) is a **ratified exception** to constitution Principle VI, scoped to client-local interaction state that needs no server round trip and that Tailwind CSS cannot express (e.g. the password reveal). Component logic lives in `web/static/js/app.js`, which **must load before** `alpine-csp.min.js`; see `REASONIX.md` for the full constraints.
- **Templ**: feature templates live in `internal/features/<feature>/templates`; shared layout/error components in `internal/shared/templates`; run `templ generate` and commit the generated `*_templ.go`.
- **Design system**: tokens and reusable components are documented in [`docs/design-system.md`](docs/design-system.md); the UI follows the reference screenshots in `docs/ui`.
- **Light and dark theme**: how to choose a theme and how to write theme-aware UI (in Portuguese): [`docs/tema-claro-escuro.md`](docs/tema-claro-escuro.md).

## New features

Every feature is a self-contained vertical slice under `internal/features/<feature>/`
following the layout in `specs/004-feature-folder-isolation/contracts/feature-folder-layout.md`
(`domain/`, `services/`, `handlers/`, `repositories/`, `templates/` — no `core/` wrapper and no `ports/` layer).
Scaffold a new feature with:

```bash
scripts/new-feature.sh <feature-name>
```

Rules: feature-exclusive code stays in the feature folder; cross-feature code goes to
`internal/shared/`; features never import another feature's internals. Run
`scripts/check-feature-boundaries.sh` to verify, and wire the new feature's
`RegisterRoutes` in `cmd/web/main.go`.

## Development seed

`go run ./cmd/web -seed` populates the database with realistic demo data — a
condominium (`Residencial Riviera`) with 12 units, 10 residents (owners,
tenants, and the syndic), service-directory categories and listings, finance
accounts, pending invitations, and audit events. It is idempotent and
development-only (refuses to run with `APP_ENV=production`). Every seeded user
shares the password `demo-password-123`; the syndic is `syndic@example.com`.
Reset the database (`docker compose down -v`) and re-run the seed to start
fresh. Sessions are ephemeral: `docker compose restart redis` logs everyone
out, while restarting only the application keeps sessions valid.
