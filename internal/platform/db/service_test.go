package db

import (
	"context"
	"errors"
	"fmt"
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
		{context.Canceled, false},
		{&pgconn.PgError{Code: "23505"}, false},
		{errors.New("boom"), false},
		{nil, false},
	} {
		if got := IsOverload(c.err); got != c.want {
			t.Errorf("%v: %v, want %v", c.err, got, c.want)
		}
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
