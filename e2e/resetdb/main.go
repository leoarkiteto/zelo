// Command resetdb recreates the disposable end-to-end database and flushes the
// end-to-end Redis logical database. It is only ever run by `make e2e`.
//
// It reads E2E_DATABASE_URL and E2E_REDIS_URL (never DATABASE_URL/REDIS_URL, so
// a developer's .env can not leak into it) and refuses to touch anything that
// is not clearly disposable:
//
//   - the PostgreSQL database name must end in "_e2e". The name checked is the
//     EFFECTIVE one, as parsed by pgx (so a dbname/database query key, or a
//     PGDATABASE fallback, can not smuggle a different database past the check),
//     and it must be a plain lowercase identifier of at most 63 bytes;
//   - the Redis logical database must be given explicitly and must not be 0.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

const (
	dbNameSuffix  = "_e2e"
	adminDatabase = "postgres"
	// maxDBNameLen is PostgreSQL's identifier limit (NAMEDATALEN-1): longer
	// names are silently truncated, which could drop the "_e2e" suffix.
	maxDBNameLen   = 63
	connectTimeout = 10 * time.Second
)

var dbNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "resetdb: "+err.Error())
		os.Exit(1)
	}
}

func run() error {
	dbURL, err := requireEnv("E2E_DATABASE_URL")
	if err != nil {
		return err
	}
	redisURL, err := requireEnv("E2E_REDIS_URL")
	if err != nil {
		return err
	}

	// Validate both targets before touching either, so a refusal is never partial.
	pg, dbName, err := parseDatabaseURL(dbURL)
	if err != nil {
		return err
	}
	rdb, err := parseRedisURL(redisURL)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*connectTimeout)
	defer cancel()

	if err := resetPostgres(ctx, pg, dbName); err != nil {
		return err
	}
	if err := flushRedis(ctx, rdb); err != nil {
		return err
	}
	fmt.Printf("resetdb: recreated database %q and flushed Redis DB %d\n", dbName, rdb.DB)
	return nil
}

// parseDatabaseURL validates the e2e database URL and returns the admin
// connection config (same server, database "postgres") together with the target
// database name. It never opens a network connection.
//
// The name validated is the EFFECTIVE one: the config is parsed by pgx itself
// (the same parser the Makefile's DATABASE_URL consumers use), so the "dbname" /
// "database" query keys and the PGDATABASE environment fallback are honoured
// exactly as a real connection would honour them, instead of only looking at
// the URL path. The admin config is a copy of the parsed one with Database
// forced to "postgres" after parsing, so no connection-string key can redirect
// it either.
func parseDatabaseURL(raw string) (*pgx.ConnConfig, string, error) {
	if hasBothDatabaseKeys(raw) {
		// pgx resolves the two aliases in map-iteration order, so the effective
		// database would differ from one parse (and one process) to the next.
		return nil, "", errors.New(
			"refusing to reset: E2E_DATABASE_URL sets both the dbname and database query keys, " +
				"so the effective database name is ambiguous")
	}
	// The pgx error is deliberately not wrapped: it echoes the connection string.
	cfg, err := pgx.ParseConfig(raw)
	if err != nil {
		return nil, "", errors.New("E2E_DATABASE_URL is not a valid PostgreSQL connection string")
	}
	name := cfg.Database
	if !strings.HasSuffix(name, dbNameSuffix) {
		return nil, "", fmt.Errorf(
			"refusing to reset database %q: the name must end in %q (the e2e suite never touches other databases, such as the dev database)",
			name, dbNameSuffix)
	}
	if !dbNamePattern.MatchString(name) {
		return nil, "", fmt.Errorf(
			"refusing to reset database %q: the name must match %s", name, dbNamePattern)
	}
	if len(name) > maxDBNameLen {
		return nil, "", fmt.Errorf(
			"refusing to reset database %q: the name must be at most %d bytes (PostgreSQL truncates longer identifiers)",
			name, maxDBNameLen)
	}
	admin := cfg.Copy()
	admin.Database = adminDatabase
	return admin, name, nil
}

// hasBothDatabaseKeys reports whether a URL-form connection string carries both
// the "dbname" and "database" query keys.
func hasBothDatabaseKeys(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	q := u.Query()
	return q.Has("dbname") && q.Has("database")
}

// parseRedisURL validates the e2e Redis URL: the logical database must be
// stated explicitly and must not be 0, which the dev server uses.
func parseRedisURL(raw string) (*redis.Options, error) {
	opts, err := redis.ParseURL(raw)
	if err != nil {
		return nil, fmt.Errorf("E2E_REDIS_URL is not a valid Redis URL: %w", err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("E2E_REDIS_URL is not a valid URL")
	}
	if strings.Trim(u.Path, "/") == "" || opts.DB == 0 {
		return nil, errors.New(
			"refusing to flush Redis: the logical database must be given explicitly and must not be DB 0, " +
				"which the dev server uses (for example redis://localhost:6379/<n> with n > 0)")
	}
	return opts, nil
}

func resetPostgres(ctx context.Context, admin *pgx.ConnConfig, name string) error {
	db := stdlib.OpenDB(*admin)
	defer db.Close()

	pingCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		return fmt.Errorf("PostgreSQL is not reachable at %s:%d (is `make db-up` running?): %w", admin.Host, admin.Port, err)
	}
	// name is validated against dbNamePattern, so interpolating it is safe
	// (identifiers cannot be bound as parameters).
	if _, err := db.ExecContext(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)"); err != nil {
		return fmt.Errorf("drop database %s: %w", name, err)
	}
	if _, err := db.ExecContext(ctx, "CREATE DATABASE "+name); err != nil {
		return fmt.Errorf("create database %s: %w", name, err)
	}
	return nil
}

func flushRedis(ctx context.Context, opts *redis.Options) error {
	rdb := redis.NewClient(opts)
	defer rdb.Close()

	pingCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	if err := rdb.Ping(pingCtx).Err(); err != nil {
		return fmt.Errorf("Redis is not reachable at %s (is `make db-up` running?): %w", opts.Addr, err)
	}
	if err := rdb.FlushDB(ctx).Err(); err != nil {
		return fmt.Errorf("flush Redis DB %d: %w", opts.DB, err)
	}
	return nil
}

// requireEnv returns the variable's value. The Makefile is the single source of
// the e2e defaults, so there is no fallback here.
func requireEnv(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", fmt.Errorf("%s is not set: run through make e2e", key)
	}
	return v, nil
}
