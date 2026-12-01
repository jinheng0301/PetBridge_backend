package db

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func openService(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if testing.Short() {
		t.Skip("needs postgres")
	}
	pool, err := OpenService(context.Background(), testURL())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func show(t *testing.T, pool *pgxpool.Pool, name string) (v string) {
	t.Helper()
	if err := pool.QueryRow(context.Background(), "show "+name).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestOpenService_Timeouts(t *testing.T) {
	pool := openService(t)
	for name, want := range map[string]string{
		"statement_timeout": "5s", "lock_timeout": "3s", "idle_in_transaction_session_timeout": "15s",
	} {
		if got := show(t, pool, name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
	// Tools and migrations may run long statements.
	plain, err := Open(context.Background(), testURL())
	if err != nil {
		t.Fatal(err)
	}
	defer plain.Close()
	if got := show(t, plain, "statement_timeout"); got != "0" {
		t.Errorf("Open: statement_timeout = %s, want 0", got)
	}
}

func TestOpenService_BadURL_ErrorHidesPassword(t *testing.T) {
	_, err := OpenService(context.Background(), "::not a url:hunter2")
	if err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if got := err.Error(); got != "postgres: invalid DATABASE_URL" {
		t.Fatalf("err = %q", got)
	}
}

func TestIsOverload(t *testing.T) {
	for _, c := range []struct {
		err  error
		want bool
	}{
		{&pgconn.PgError{Code: "57014"}, true},
		{&pgconn.PgError{Code: "55P03"}, true},
		{fmt.Errorf("load: %w", &pgconn.PgError{Code: "57014"}), true},
		{context.DeadlineExceeded, true},
		{fmt.Errorf("acquire: %w", context.DeadlineExceeded), true},
		// The database is down, restarting or out of connections.
		{&pgconn.PgError{Code: "08006"}, true},
		{&pgconn.PgError{Code: "08001"}, true},
		{&pgconn.PgError{Code: "57P01"}, true},
		{&pgconn.PgError{Code: "57P02"}, true},
		{&pgconn.PgError{Code: "57P03"}, true},
		{&pgconn.PgError{Code: "53300"}, true},
		{fmt.Errorf("load: %w", &pgconn.ConnectError{Config: &pgconn.Config{}}), true},
		{fmt.Errorf("load: %w", pgconn.ErrConnClosed), true},
		{&driverErr{&net.OpError{Op: "write", Err: errors.New("wsasend: forcibly closed")}}, true},
		{fmt.Errorf("load: %w", &driverErr{io.ErrUnexpectedEOF}), true},
		{context.Canceled, false},
		{&pgconn.PgError{Code: "23505"}, false},
		{&pgconn.PgError{Code: "57P04"}, false},
		{errors.New("boom"), false},
		// Network errors of other clients (Redis, HTTP) are not the database's.
		{&net.OpError{Op: "dial", Err: errors.New("refused")}, false},
		{io.ErrUnexpectedEOF, false},
		{&driverErr{errors.New("bad message")}, false},
		{nil, false},
	} {
		if got := IsOverload(c.err); got != c.want {
			t.Errorf("%v: %v, want %v", c.err, got, c.want)
		}
	}
}

// driverErr stands in for pgx's unexported wrappers of socket errors
// (pgproto3.writeError, pgconn.pgconnError), which carry SafeToRetry.
type driverErr struct{ err error }

func (e *driverErr) Error() string     { return "driver: " + e.err.Error() }
func (e *driverErr) Unwrap() error     { return e.err }
func (e *driverErr) SafeToRetry() bool { return false }

// Nothing listens on the port: the pool cannot dial.
func TestIsOverload_RefusedDial(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), "postgres://u:p@127.0.0.1:1/x?sslmode=disable&connect_timeout=2")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	_, err = pool.Exec(context.Background(), "select 1")
	if err == nil || !IsOverload(err) {
		t.Fatalf("err = %v, want overload", err)
	}
}

// The database drops a pooled connection (what a restart does to every one).
func TestIsOverload_TerminatedConnection(t *testing.T) {
	pool := openService(t)
	ctx := context.Background()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	var pid int
	if err := conn.QueryRow(ctx, "select pg_backend_pid()").Scan(&pid); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "select pg_terminate_backend($1)", pid); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	_, err = conn.Exec(ctx, "select 1")
	if err == nil || !IsOverload(err) {
		t.Fatalf("err = %v, want overload", err)
	}
}

// Every connection runs into the statement timeout at once; the pool must hand
// out working ones afterwards.
func TestPool_RecoversAfterTimeouts(t *testing.T) {
	pool := openService(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := pool.Exec(ctx, "select pg_sleep(30)"); !IsOverload(err) {
				t.Errorf("sleep: %v", err)
			}
		}()
	}
	wg.Wait()
	// A caller's own deadline closes the connection instead.
	for i := 0; i < 20; i++ {
		c, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
		_, err := pool.Exec(c, "select pg_sleep(1)")
		cancel()
		if !IsOverload(err) {
			t.Fatalf("deadline: %v", err)
		}
	}
	start := time.Now()
	if err := Ping(ctx, pool); err != nil || time.Since(start) > time.Second {
		t.Fatalf("ping: %v after %v", err, time.Since(start))
	}
}

func TestLockWaitTimesOut(t *testing.T) {
	pool := openService(t)
	ctx := context.Background()
	holder, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Rollback(ctx) //nolint:errcheck
	if _, err := holder.Exec(ctx, "select pg_advisory_xact_lock(424242)"); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, err = pool.Exec(ctx, "select pg_advisory_xact_lock(424242)")
	if d := time.Since(start); !IsOverload(err) || d < 2*time.Second || d > 5*time.Second {
		t.Fatalf("err = %v after %v", err, d)
	}
}
