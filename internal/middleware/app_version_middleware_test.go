package middleware

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
)

func TestParseAppVersion(t *testing.T) {
	cases := []struct {
		in   string
		want [3]int
		ok   bool
	}{
		{"1.2.3", [3]int{1, 2, 3}, true},
		{"1.2", [3]int{1, 2, 0}, true},
		{"1", [3]int{1, 0, 0}, true},
		{"1.2.0+5", [3]int{1, 2, 0}, true},
		{"1.2.0-beta", [3]int{1, 2, 0}, true},
		{" 1.2.0 ", [3]int{1, 2, 0}, true},
		{"", [3]int{}, false},
		{"abc", [3]int{}, false},
		{"1.x.0", [3]int{}, false},
		{"1.2.3.4", [3]int{}, false},
		{"-1.0.0", [3]int{}, false},
	}
	for _, c := range cases {
		got, ok := ParseAppVersion(c.in)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("ParseAppVersion(%q) = %v, %v; want %v, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestCompareAppVersions(t *testing.T) {
	if CompareAppVersions([3]int{1, 2, 0}, [3]int{1, 10, 0}) >= 0 {
		t.Error("1.2.0 should be below 1.10.0")
	}
	if CompareAppVersions([3]int{2, 0, 0}, [3]int{1, 9, 9}) <= 0 {
		t.Error("2.0.0 should be above 1.9.9")
	}
	if CompareAppVersions([3]int{1, 2, 3}, [3]int{1, 2, 3}) != 0 {
		t.Error("equal versions should compare 0")
	}
}

func TestMinAppVersion(t *testing.T) {
	cases := []struct {
		min, header string
		send        bool
		want        int
	}{
		{"1.2.0", "", false, http.StatusOK},
		{"1.2.0", "1.1.9", true, http.StatusUpgradeRequired},
		{"1.2.0", "1.1.9+42", true, http.StatusUpgradeRequired},
		{"1.2.0", "1.2.0", true, http.StatusOK},
		{"1.2.0", "1.2.0+1", true, http.StatusOK},
		{"1.2.0", "1.3.0", true, http.StatusOK},
		{"1.2.0", "abc", true, http.StatusOK},
		{"1.2.0", "", true, http.StatusOK},
		{"0.0.0", "0.0.1", true, http.StatusOK},
		{"bad", "0.0.1", true, http.StatusOK},
	}
	for _, c := range cases {
		gated := gin.New()
		gated.Use(RequestID(), MinAppVersion(c.min))
		gated.GET("/x", func(ctx *gin.Context) { handler.OK(ctx, http.StatusOK, nil) })
		hdr := map[string]string{}
		if c.send {
			hdr["X-App-Version"] = c.header
		}
		w := do(gated, "GET", "/x", "", hdr)
		if w.Code != c.want {
			t.Errorf("min %q header %q (sent %v): status %d, want %d", c.min, c.header, c.send, w.Code, c.want)
			continue
		}
		if c.want != http.StatusUpgradeRequired {
			continue
		}
		var body struct {
			Error struct {
				Code      string `json:"code"`
				RequestID string `json:"request_id"`
			} `json:"error"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("body: %v", err)
		}
		if body.Error.Code != "UPGRADE_REQUIRED" || body.Error.RequestID == "" {
			t.Errorf("body = %s", w.Body.String())
		}
	}
}
