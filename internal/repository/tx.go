// Package repository is the only place that talks to PostgreSQL.
package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DBTX is what a repository method runs its SQL on: the pool, or the
// transaction carried by the context (see TxManager.WithTx).
type DBTX interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type txKey struct{}

// TxManager opens transactions. Repository calls that receive the context
// passed to fn join that transaction automatically.
//
// Global lock order for multi-table transactions (backend TRD 7.2):
// users -> invite_codes -> rooms -> room_members -> checkins -> room_progress -> room_decor.
type TxManager struct{ pool *pgxpool.Pool }

func NewTxManager(pool *pgxpool.Pool) *TxManager { return &TxManager{pool: pool} }

// commitTimeout bounds a commit, which does not depend on the caller's time.
const commitTimeout = 5 * time.Second

// WithTx runs fn in a transaction. fn returning an error rolls back and
// returns that error; fn returning nil commits, even if ctx has ended by then:
// were the commit cut off, the server may have committed while the caller sees
// an error and drops the events that belong to it.
func (m *TxManager) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}
	cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), commitTimeout)
	defer cancel()
	return tx.Commit(cctx)
}

// conn returns the transaction in ctx, or the pool when there is none.
func conn(ctx context.Context, pool *pgxpool.Pool) DBTX {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return pool
}

// IsUniqueViolation reports whether err is a PostgreSQL unique violation.
func IsUniqueViolation(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}

// IsRetryableTxError reports a deadlock (40P01) or serialization failure
// (40001): the transaction was rolled back and may be run again.
func IsRetryableTxError(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && (pe.Code == "40P01" || pe.Code == "40001")
}
