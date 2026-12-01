package repository_test

import (
	"testing"

	"github.com/jinheng0301/petbridge/internal/platform/db/dbtest"
	"github.com/jinheng0301/petbridge/internal/repository"
)

func TestAuthIdentity_EmailHash(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewAuthIdentityRepo(p)
	u1, u2 := mkUser(t, p), mkUser(t, p)
	if err := r.Create(bg, "google", "g-1", u1); err != nil {
		t.Fatal(err)
	}
	if err := r.Create(bg, "dev", "a@b.c", u2); err != nil {
		t.Fatal(err)
	}
	if err := r.SetEmailHash(bg, "google", "g-1", "h1"); err != nil {
		t.Fatal(err)
	}
	got, err := r.FindByEmailHash(bg, "h1")
	if err != nil || len(got) != 1 || got[0].UserID != u1 || got[0].Provider != "google" {
		t.Fatalf("FindByEmailHash = %+v, %v", got, err)
	}
	// Two sign-ins with the same email both show up.
	if err := r.SetEmailHash(bg, "dev", "a@b.c", "h1"); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.FindByEmailHash(bg, "h1"); len(got) != 2 {
		t.Fatalf("want 2 matches, got %+v", got)
	}
	// "" clears the hash.
	if err := r.SetEmailHash(bg, "google", "g-1", ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.FindByEmailHash(bg, "h1"); len(got) != 1 || got[0].UserID != u2 {
		t.Fatalf("after clearing: %+v", got)
	}
	// Deleted accounts are not listed.
	if _, err := p.Exec(bg, `update users set status='deleted' where id=$1`, u2); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.FindByEmailHash(bg, "h1"); len(got) != 0 {
		t.Fatalf("deleted account listed: %+v", got)
	}
	if got, err := r.FindByEmailHash(bg, ""); err != nil || len(got) != 0 {
		t.Fatalf("empty hash must match nothing: %+v %v", got, err)
	}
}
