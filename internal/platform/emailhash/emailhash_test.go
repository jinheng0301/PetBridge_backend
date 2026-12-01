package emailhash

import (
	"testing"

	"github.com/jinheng0301/petbridge/internal/platform/logid"
)

func TestEmailHash(t *testing.T) {
	h := New("k")
	if h("  A@B.com ") != h("a@b.com") {
		t.Fatal("case and surrounding spaces must not matter")
	}
	if New("k2")("a@b.com") == h("a@b.com") {
		t.Fatal("another key must give another hash")
	}
	if h("") != "" || h("   ") != "" {
		t.Fatal("an empty email has no hash")
	}
	if got := len(h("a@b.com")); got != 64 {
		t.Fatalf("hash length %d, want 64", got)
	}
	if h("a@b.com") == logid.New("k")("a@b.com") {
		t.Fatal("email hashes must not collide with log hashes for the same key")
	}
}

func TestNormalize(t *testing.T) {
	if got := Normalize("  Foo@Example.COM\t"); got != "foo@example.com" {
		t.Fatalf("Normalize = %q", got)
	}
}
