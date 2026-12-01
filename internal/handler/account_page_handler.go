package handler

import (
	_ "embed"
	"html"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed static/account_delete.html
var accountDeletePage string

// AccountPageHandler serves GET /account/delete, the web page app stores ask
// for: how to delete the account, in the app or by email (B8a spec 5.2).
type AccountPageHandler struct{ page []byte }

// NewAccountPageHandler fills the page with supportEmail; "" shows a notice
// that the address is not set yet.
func NewAccountPageHandler(supportEmail string) *AccountPageHandler {
	mail := `<span class="missing">(support address not set / 运营邮箱尚未设置)</span>`
	if e := strings.TrimSpace(supportEmail); e != "" {
		esc := html.EscapeString(e)
		mail = `<a class="mail" href="mailto:` + html.EscapeString(url.PathEscape(e)) + `">` + esc + `</a>`
	}
	return &AccountPageHandler{page: []byte(strings.ReplaceAll(accountDeletePage, "{{MAIL}}", mail))}
}

// Serve writes the page.
func (h *AccountPageHandler) Serve(c *gin.Context) {
	c.Header("Cache-Control", "public, max-age=300")
	c.Data(http.StatusOK, "text/html; charset=utf-8", h.page)
}
