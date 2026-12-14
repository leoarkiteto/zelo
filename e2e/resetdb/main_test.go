package main

import (
	"strings"
	"testing"
)

// isolatePGEnv blanks the libpq environment variables pgx falls back to, so
// the table below does not depend on the developer's shell. pgx ignores empty
// values.
func isolatePGEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"PGHOST", "PGPORT", "PGDATABASE", "PGUSER", "PGPASSWORD",
		"PGSERVICE", "PGSERVICEFILE", "PGSSLMODE", "PGOPTIONS",
	} {
		t.Setenv(k, "")
	}
}

func TestParseDatabaseURL(t *testing.T) {
	isolatePGEnv(t)

	const base = "postgres://zelo:zelo@localhost:5432/"
	const sslOff = "?sslmode=disable"

	tests := []struct {
		name    string
		url     string
		want    string // expected database name when accepted
		wantErr string // substring of the error when refused
	}{
		{name: "dev database is refused", url: base + "zelo" + sslOff, wantErr: `must end in "_e2e"`},
		{name: "e2e database is accepted", url: base + "zelo_e2e" + sslOff, want: "zelo_e2e"},
		{name: "postgresql scheme is accepted", url: "postgresql://zelo:zelo@localhost/zelo_e2e", want: "zelo_e2e"},
		{name: "dbname query key overriding the path is refused", url: base + "zelo_e2e" + sslOff + "&dbname=zelo", wantErr: `must end in "_e2e"`},
		{name: "database query key overriding the path is refused", url: base + "zelo_e2e" + sslOff + "&database=zelo", wantErr: `must end in "_e2e"`},
		{name: "dbname query key overriding the path with another e2e name is validated, not trusted", url: base + "zelo_e2e" + sslOff + "&dbname=other_e2e", want: "other_e2e"},
		{name: "dbname query key supplying the name with an empty path is refused", url: "postgres://zelo:zelo@localhost:5432" + sslOff + "&dbname=zelo", wantErr: `must end in "_e2e"`},
		{name: "both dbname and database keys are ambiguous", url: base + "zelo_e2e" + sslOff + "&dbname=zelo_e2e&database=zelo", wantErr: "ambiguous"},
		{name: "keyword/value form with the dev database is refused", url: "host=localhost user=zelo password=zelo dbname=zelo", wantErr: `must end in "_e2e"`},
		{name: "keyword/value form with an e2e database is accepted", url: "host=localhost user=zelo password=zelo dbname=zelo_e2e", want: "zelo_e2e"},
		{name: "missing database name is refused", url: "postgres://zelo:zelo@localhost:5432" + sslOff, wantErr: `must end in "_e2e"`},
		{name: "uppercase name is refused", url: base + "ZELO_E2E" + sslOff, wantErr: `must end in "_e2e"`},
		{name: "uppercase letters before the suffix are refused", url: base + "Zelo_e2e" + sslOff, wantErr: "must match"},
		{name: "invalid identifier is refused", url: base + "zelo-x_e2e" + sslOff, wantErr: "must match"},
		{name: "name that is only the suffix is refused", url: base + "_e2e" + sslOff, wantErr: "must match"},
		{name: "63-byte name is accepted", url: base + strings.Repeat("a", 63-len(dbNameSuffix)) + dbNameSuffix + sslOff, want: strings.Repeat("a", 63-len(dbNameSuffix)) + dbNameSuffix},
		{name: "64-byte name is refused", url: base + strings.Repeat("a", 64-len(dbNameSuffix)) + dbNameSuffix + sslOff, wantErr: "at most 63 bytes"},
		{name: "over-long name is refused", url: base + strings.Repeat("a", 80) + dbNameSuffix + sslOff, wantErr: "at most 63 bytes"},
		{name: "unparseable URL is refused", url: "postgres://zelo:zelo@localhost:notaport/zelo_e2e", wantErr: "not a valid PostgreSQL connection string"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			admin, name, err := parseDatabaseURL(tc.url)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("parseDatabaseURL(%q) = %q, nil; want an error containing %q", tc.url, name, tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("parseDatabaseURL(%q) error = %q; want it to contain %q", tc.url, err, tc.wantErr)
				}
				if admin != nil || name != "" {
					t.Fatalf("parseDatabaseURL(%q) returned a config (%v, %q) alongside an error", tc.url, admin, name)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseDatabaseURL(%q) error = %v; want nil", tc.url, err)
			}
			if name != tc.want {
				t.Fatalf("parseDatabaseURL(%q) name = %q; want %q", tc.url, name, tc.want)
			}
			// The admin connection is pinned to "postgres" whatever the URL says.
			if admin.Database != adminDatabase {
				t.Fatalf("admin database = %q; want %q", admin.Database, adminDatabase)
			}
		})
	}
}

// A path-less URL falls back to PGDATABASE exactly as a real connection would,
// so the guard must look at the effective name and not only at the URL.
func TestParseDatabaseURLChecksEnvironmentFallback(t *testing.T) {
	isolatePGEnv(t)
	const noPath = "postgres://zelo:zelo@localhost:5432?sslmode=disable"

	t.Setenv("PGDATABASE", "zelo")
	if _, name, err := parseDatabaseURL(noPath); err == nil {
		t.Fatalf("PGDATABASE=zelo with a path-less URL was accepted as %q; want a refusal", name)
	}

	t.Setenv("PGDATABASE", "zelo_e2e")
	if _, name, err := parseDatabaseURL(noPath); err != nil || name != "zelo_e2e" {
		t.Fatalf("PGDATABASE=zelo_e2e = (%q, %v); want (%q, nil)", name, err, "zelo_e2e")
	}

	// An explicit path always beats the environment.
	t.Setenv("PGDATABASE", "zelo")
	if _, name, err := parseDatabaseURL("postgres://zelo:zelo@localhost:5432/zelo_e2e?sslmode=disable"); err != nil || name != "zelo_e2e" {
		t.Fatalf("explicit path with PGDATABASE=zelo = (%q, %v); want (%q, nil)", name, err, "zelo_e2e")
	}
}

// The defaults live in the Makefile only: without the variables resetdb must
// refuse to run, and say how to run it.
func TestRunRequiresEnvironment(t *testing.T) {
	isolatePGEnv(t)
	const db = "postgres://zelo:zelo@localhost:5432/zelo_e2e?sslmode=disable"

	tests := []struct {
		name    string
		dbURL   string
		redis   string
		wantErr string
	}{
		{name: "both unset", wantErr: "E2E_DATABASE_URL is not set: run through make e2e"},
		{name: "database URL unset", redis: "redis://h:6379/15", wantErr: "E2E_DATABASE_URL is not set: run through make e2e"},
		{name: "Redis URL unset", dbURL: db, wantErr: "E2E_REDIS_URL is not set: run through make e2e"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("E2E_DATABASE_URL", tc.dbURL)
			t.Setenv("E2E_REDIS_URL", tc.redis)
			err := run()
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("run() error = %v; want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestParseRedisURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantDB  int    // expected logical database when accepted
		wantErr string // substring of the error when refused
	}{
		{name: "no database is refused", url: "redis://h:6379", wantErr: "DB 0"},
		{name: "trailing slash only is refused", url: "redis://h:6379/", wantErr: "DB 0"},
		{name: "explicit DB 0 is refused", url: "redis://h:6379/0", wantErr: "DB 0"},
		{name: "db query key overriding the path to 0 is refused", url: "redis://h:6379/15?db=0", wantErr: "DB 0"},
		{name: "DB 15 is accepted", url: "redis://h:6379/15", wantDB: 15},
		{name: "db query key overriding the path to another non-zero DB is honoured", url: "redis://h:6379/15?db=14", wantDB: 14},
		{name: "unparseable URL is refused", url: "http://h:6379/15", wantErr: "not a valid Redis URL"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opts, err := parseRedisURL(tc.url)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("parseRedisURL(%q) = DB %d, nil; want an error containing %q", tc.url, opts.DB, tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("parseRedisURL(%q) error = %q; want it to contain %q", tc.url, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseRedisURL(%q) error = %v; want nil", tc.url, err)
			}
			if opts.DB != tc.wantDB {
				t.Fatalf("parseRedisURL(%q) DB = %d; want %d", tc.url, opts.DB, tc.wantDB)
			}
		})
	}
}
