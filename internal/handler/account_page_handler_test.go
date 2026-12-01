package handler_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
)

func servePage(t *testing.T, email string) (int, string, string) {
	t.Helper()
	r := gin.New()
	r.GET("/account/delete", handler.NewAccountPageHandler(email).Serve)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/account/delete", nil))
	return w.Code, w.Header().Get("Content-Type"), w.Body.String()
}

func TestAccountPage(t *testing.T) {
	code, ct, body := servePage(t, "help@petbridge.example")
	if code != 200 || ct != "text/html; charset=utf-8" {
		t.Fatalf("%d %q", code, ct)
	}
	for _, s := range []string{"アカウントの削除", "계정 삭제", "刪除帳號", "删除账号", "Delete your account",
		`href="mailto:help@petbridge.example"`} {
		if !strings.Contains(body, s) {
			t.Errorf("page lacks %q", s)
		}
	}
	if strings.Contains(body, "{{") {
		t.Error("placeholder left in the page")
	}
}

func TestAccountPage_NoEmailConfigured(t *testing.T) {
	_, _, body := servePage(t, "")
	if strings.Contains(body, "{{") || strings.Contains(body, "mailto:") || !strings.Contains(body, `class="missing"`) {
		t.Fatalf("unconfigured page: %s", body[:200])
	}
}

func TestAccountPage_EscapesEmail(t *testing.T) {
	_, _, body := servePage(t, `x"><script>@y`)
	if strings.Contains(body, `"><script>@y`) {
		t.Fatal("the address was not escaped")
	}
}
