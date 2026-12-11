package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
	"github.com/pressly/goose/v3"

	"github.com/jinheng0301/petbridge/db/migrations"
)

func withGoose(databaseURL string, fn func(*sql.DB) error) error {
	sqlDB, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return errors.New("migrate: cannot open database")
	}
	defer sqlDB.Close()
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return fn(sqlDB)
}

// MigrateUp applies all pending migrations; safe to run repeatedly.
func MigrateUp(ctx context.Context, databaseURL string) error {
	return withGoose(databaseURL, func(d *sql.DB) error { return goose.UpContext(ctx, d, ".") })
}

// MigrateDown rolls back the most recent migration.
func MigrateDown(ctx context.Context, databaseURL string) error {
	return withGoose(databaseURL, func(d *sql.DB) error { return goose.DownContext(ctx, d, ".") })
}

// MigrateStatus reports the current schema version.
func MigrateStatus(ctx context.Context, databaseURL string) (string, error) {
	var out string
	err := withGoose(databaseURL, func(d *sql.DB) error {
		v, err := goose.GetDBVersionContext(ctx, d)
		out = fmt.Sprintf("current version: %d", v)
		return err
	})
	return out, err
}

// SchemaBehindError says the database has not had every migration this
// binary was built with.
type SchemaBehindError struct{ Have, Want int64 }

func (e *SchemaBehindError) Error() string {
	return fmt.Sprintf("database schema is at version %d but this build needs %d; run `task migrate` first", e.Have, e.Want)
}

// CheckSchema fails with *SchemaBehindError when the database is behind the
// newest embedded migration. A database ahead of the binary (a rolled-back
// deploy) passes: migrations only add.
func CheckSchema(ctx context.Context, databaseURL string) error {
	return withGoose(databaseURL, func(d *sql.DB) error {
		have, err := goose.GetDBVersionContext(ctx, d)
		if err != nil {
			return fmt.Errorf("read schema version: %w", err)
		}
		ms, err := goose.CollectMigrations(".", 0, goose.MaxVersion)
		if err != nil {
			return fmt.Errorf("list migrations: %w", err)
		}
		last, err := ms.Last()
		if err != nil {
			return fmt.Errorf("list migrations: %w", err)
		}
		if have < last.Version {
			return &SchemaBehindError{Have: have, Want: last.Version}
		}
		return nil
	})
}
