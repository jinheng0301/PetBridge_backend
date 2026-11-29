package handler_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
)

func TestLimitIP(t *testing.T) {
	for remote, want := range map[string]string{
		"203.0.113.7:1234":            "203.0.113.7",
		"[2001:db8:1:2:aaaa::1]:1234": "2001:db8:1:2::/64",
		"[2001:db8:1:2:bbbb::2]:1234": "2001:db8:1:2::/64",
		"[2001:db8:1:3::1]:1234":      "2001:db8:1:3::/64",
		"[::ffff:203.0.113.7]:1234":   "203.0.113.7",
		"not-an-address":              "",
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("GET", "/", nil)
		c.Request.RemoteAddr = remote
		if got := handler.LimitIP(c); got != want {
			t.Errorf("%s: %q, want %q", remote, got, want)
		}
	}
}
