package repository

import (
	"context"
	"testing"

	"github.com/jinheng0301/petbridge/internal/platform/db/dbtest"
)

// Once the work is done the commit must not depend on the caller's time: if
// the server commits but the caller sees an error, its events are lost.
func TestWithTx_CommitOutlivesCaller(t *testing.T) {
	pool := dbtest.Reset(t)
	ctx, cancel := context.WithCancel(context.Background())
	err := NewTxManager(pool).WithTx(ctx, func(ctx context.Context) error {
		_, err := conn(ctx, pool).Exec(ctx, `insert into users(nickname, age_band) values('late','18_plus')`)
		cancel()
		return err
	})
	if err != nil {
		t.Fatalf("WithTx: %v", err)
	}
	var n int
	if err := pool.QueryRow(context.Background(), `select count(*) from users where nickname='late'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("rows = %d, err = %v", n, err)
	}
}
