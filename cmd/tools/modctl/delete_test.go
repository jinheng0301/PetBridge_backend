package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/db/dbtest"
	"github.com/jinheng0301/petbridge/internal/platform/logid"
	"github.com/jinheng0301/petbridge/internal/service"
)

type fakeDeleter struct {
	calls []string
	err   error
}

func (f *fakeDeleter) Request(_ context.Context, userID string) (model.AccountState, error) {
	f.calls = append(f.calls, userID)
	if f.err != nil {
		return model.AccountState{}, f.err
	}
	until := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	return model.AccountState{Status: "pending_deletion", DeleteAfter: &until}, nil
}

func hashFor(e string) string { return "H:" + strings.ToLower(strings.TrimSpace(e)) }

func runDeps(t *testing.T, p *pgxpool.Pool, d *fakeDeleter, args ...string) (string, error) {
	t.Helper()
	var buf bytes.Buffer
	err := RunWith(bg, p, args, &buf, fixedNow, logid.New(testLogKey), Deps{Hash: hashFor, Deleter: d})
	return buf.String(), err
}

func TestFindEmail(t *testing.T) {
	p := dbtest.Reset(t)
	a, b := mkUser(t, p, "Alice", "18_plus"), mkUser(t, p, "Bob", "18_plus")
	if _, err := p.Exec(bg, `insert into auth_identities(provider, subject, user_id, email_hash)
		values('google','g1',$1,'H:me@x.com'), ('dev','me@x.com',$2,'H:me@x.com')`, a, b); err != nil {
		t.Fatal(err)
	}
	d := &fakeDeleter{}
	out, err := runDeps(t, p, d, "find-email", "  ME@x.com ")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, a) || !strings.Contains(out, b) || !strings.Contains(out, "Alice") || !strings.Contains(out, "google") {
		t.Fatalf("find-email output:\n%s", out)
	}
	if len(d.calls) != 0 {
		t.Fatal("find-email must never delete")
	}
	out, err = runDeps(t, p, d, "find-email", "nobody@x.com")
	if err != nil || !strings.Contains(out, "no account") {
		t.Fatalf("no match: %q %v", out, err)
	}
	if _, err := runDeps(t, p, d, "find-email"); err == nil {
		t.Fatal("find-email without an address must be a usage error")
	}
}

func TestDelete(t *testing.T) {
	p := dbtest.Reset(t)
	d := &fakeDeleter{}
	id := "0b0b0b0b-0000-4000-8000-000000000001"
	out, err := runDeps(t, p, d, "delete", id)
	if err != nil || len(d.calls) != 1 || d.calls[0] != id || !strings.Contains(out, "2026-12-03") {
		t.Fatalf("delete: %q %v calls %v", out, err, d.calls)
	}
	if _, err := runDeps(t, p, d, "delete", "me@x.com"); err == nil || len(d.calls) != 1 {
		t.Fatal("delete takes a user id only, never an email")
	}
	banned := &fakeDeleter{err: service.ErrAccountDisabled}
	_, err = runDeps(t, p, banned, "delete", id)
	if err == nil || !strings.Contains(err.Error(), "banned") {
		t.Fatalf("banned: %v", err)
	}
	gone := &fakeDeleter{err: service.ErrUserNotFound}
	if _, err := runDeps(t, p, gone, "delete", id); err == nil || !errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("unknown user: %v", err)
	}
}

func TestDelete_WithoutDeleterIsAnError(t *testing.T) {
	p := dbtest.Reset(t)
	if _, err := run(t, p, "delete", "0b0b0b0b-0000-4000-8000-000000000001"); err == nil {
		t.Fatal("delete without a deleter must fail")
	}
}
