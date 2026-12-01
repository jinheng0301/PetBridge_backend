// Package db wraps the PostgreSQL connection pool and migrations.
package db

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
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

// IsOverload reports that the database is temporarily unavailable, so the
// request may succeed when retried: it did not answer in time (a statement or
// lock timeout, or the caller's deadline, which includes waiting for a
// connection), or it cannot be reached (refused dial, a dropped connection,
// shutting down or starting up, out of connections).
func IsOverload(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, pgconn.ErrConnClosed) {
		return true
	}
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		switch pe.Code {
		case "57014", "55P03", // statement / lock timeout
			"57P01", "57P02", "57P03", // admin / crash shutdown, cannot connect now
			"53300": // too many connections
			return true
		}
		return strings.HasPrefix(pe.Code, "08") // connection exception
	}
	var ce *pgconn.ConnectError
	if errors.As(err, &ce) {
		return true
	}
	// pgx wraps a broken socket in an error with SafeToRetry. Requiring that
	// wrapper keeps network errors of other clients (Redis, HTTP) out.
	var driver interface {
		error
		SafeToRetry() bool
	}
	if errors.As(err, &driver) {
		var ne net.Error
		return errors.As(driver, &ne) || errors.Is(driver, io.ErrUnexpectedEOF)
	}
	return false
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
