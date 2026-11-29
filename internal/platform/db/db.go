// Package db wraps the PostgreSQL connection pool and migrations.
package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const pingTimeout = 2 * time.Second

// Timeouts of the api's and worker's connections. A stuck statement or lock
// must not hold one of the few pooled connections for long.
var serviceTimeouts = map[string]string{
	"statement_timeout":                   "5s",
	"lock_timeout":                        "3s",
	"idle_in_transaction_session_timeout": "15s",
}

// Open builds a pool and pings it. Errors never include the DSN or password.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	return open(ctx, url, nil)
}

// OpenService is Open with the timeouts of a process that serves users. Tools
// and migrations, which may run long statements, use Open.
func OpenService(ctx context.Context, url string) (*pgxpool.Pool, error) {
	return open(ctx, url, serviceTimeouts)
}

// IsOverload reports that the database did not answer in time: a statement or
// lock timeout, or the caller's deadline (which includes waiting for a
// connection). The request may succeed when retried.
func IsOverload(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var pe *pgconn.PgError
	return errors.As(err, &pe) && (pe.Code == "57014" || pe.Code == "55P03")
}

func open(ctx context.Context, url string, params map[string]string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("postgres: invalid DATABASE_URL")
	}
	cfg.MaxConns = 20
	for k, v := range params {
		cfg.ConnConfig.RuntimeParams[k] = v
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, errors.New("postgres: cannot create pool")
	}
	if err := Ping(ctx, pool); err != nil {
		pool.Close()
		return nil, errors.New("postgres: connection failed (" + cfg.ConnConfig.Host + ")")
	}
	return pool, nil
}

// Ping checks the pool with a 2 second timeout.
func Ping(ctx context.Context, pool *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	return pool.Ping(ctx)
}
