package main

import (
	"strings"
	"testing"

	"github.com/jinheng0301/petbridge/internal/platform/db/dbtest"
	"github.com/jinheng0301/petbridge/internal/platform/logid"
)

func TestModctl_Whois(t *testing.T) {
	p := dbtest.Reset(t)
	old := whoisBatch
	whoisBatch = 2 // several batches with few users
	t.Cleanup(func() { whoisBatch = old })
	var ids []string
	for _, n := range []string{"a", "b", "c", "d", "e"} {
		ids = append(ids, mkUser(t, p, n, "18_plus"))
	}
	if _, err := run(t, p, "ban", ids[3]); err != nil {
		t.Fatal(err)
	}
	hash := logid.New(testLogKey)
	for i, id := range ids {
		out, err := run(t, p, "whois", hash(id))
		if err != nil {
			t.Fatal(err)
		}
		want := "active"
		if i == 3 {
			want = "banned"
		}
		if !strings.Contains(out, id) || !strings.Contains(out, want) {
			t.Errorf("whois %d: %q", i, out)
		}
	}
	if _, err := run(t, p, "whois", "0123456789abcdef"); err == nil || !strings.Contains(err.Error(), "no user matches") {
		t.Errorf("unknown hash: %v", err)
	}
	for _, bad := range [][]string{{"whois"}, {"whois", "xyz"}, {"whois", "0123456789ABCDEF"}, {"whois", "0123456789abcdef", "more"}} {
		if _, err := run(t, p, bad...); err == nil || !strings.Contains(err.Error(), "usage:") {
			t.Errorf("%v: %v", bad, err)
		}
	}
}
