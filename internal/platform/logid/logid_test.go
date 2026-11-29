package logid

import (
	"regexp"
	"testing"
)

func TestNew(t *testing.T) {
	const id = "0190b1c2-0000-7000-8000-000000000001"
	h := New("key-one")
	got := h(id)
	if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(got) {
		t.Fatalf("hash = %q, want 16 hex digits", got)
	}
	if New("key-one")(id) != got {
		t.Error("not stable for the same key")
	}
	if New("key-two")(id) == got {
		t.Error("does not depend on the key")
	}
	if h("0190b1c2-0000-7000-8000-000000000002") == got {
		t.Error("does not depend on the id")
	}
}
