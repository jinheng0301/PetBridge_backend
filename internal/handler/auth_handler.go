package handler

import (
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/service"
	"github.com/jinheng0301/petbridge/pkg/idtoken"
)

const (
	maxEmailLen    = 254
	maxIDTokenLen  = 8192
	maxDeviceIDLen = 128
)

// AuthHandler serves the /auth routes.
type AuthHandler struct {
	svc         *service.AuthService
	devLogin    bool
	apple, goog idtoken.Verifier
	loginLimit  []gin.HandlerFunc   // optional; run before the three login routes only
	tokenLimit  gin.HandlerFunc     // optional; runs before refresh and logout
	emailHash   func(string) string // optional; hashes a verified login email (B8a spec 5.2)
}

func NewAuthHandler(svc *service.AuthService, devLogin bool, apple, google idtoken.Verifier) *AuthHandler {
	return &AuthHandler{svc: svc, devLogin: devLogin, apple: apple, goog: google}
}

// WithLoginLimit adds mw in front of the /auth/login/* routes (not refresh or
// logout, see WithRefreshLimit) and returns h. Call it before Routes.
func (h *AuthHandler) WithLoginLimit(mw gin.HandlerFunc) *AuthHandler {
	h.loginLimit = append(h.loginLimit, mw)
	return h
}

// WithEmailHash makes logins store the hash of a verified email. Call it before Routes.
func (h *AuthHandler) WithEmailHash(hash func(string) string) *AuthHandler {
	h.emailHash = hash
	return h
}

// hashOf is the stored hash of a verified email, or "".
func (h *AuthHandler) hashOf(email string, verified bool) string {
	if h.emailHash == nil || !verified {
		return ""
	}
	return h.emailHash(email)
}

// WithRefreshLimit puts mw in front of /auth/refresh and /auth/logout, which
// take no access token. Call it before Routes.
func (h *AuthHandler) WithRefreshLimit(mw gin.HandlerFunc) *AuthHandler {
	h.tokenLimit = mw
	return h
}

// Routes implements server.Module. The dev route only exists when enabled,
// and even then answers only direct local connections (see directLocalOnly).
func (h *AuthHandler) Routes(v1 *gin.RouterGroup) {
	g := v1.Group("/auth")
	if h.devLogin {
		g.POST("/login/dev", append(append([]gin.HandlerFunc{directLocalOnly}, h.loginLimit...), h.loginDev)...)
	}
	h.login(g, "/login/apple", h.loginWith("apple", h.apple))
	h.login(g, "/login/google", h.loginWith("google", h.goog))
	postLimited(g, "/refresh", h.tokenLimit, h.refresh)
	postLimited(g, "/logout", h.tokenLimit, h.logout)
}

func (h *AuthHandler) login(g *gin.RouterGroup, path string, fn gin.HandlerFunc) {
	g.POST(path, append(append([]gin.HandlerFunc{}, h.loginLimit...), fn)...)
}

// postLimited registers fn behind limit when there is one.
func postLimited(g *gin.RouterGroup, path string, limit, fn gin.HandlerFunc) {
	if limit != nil {
		g.POST(path, limit, fn)
		return
	}
	g.POST(path, fn)
}

func deviceID(c *gin.Context) string {
	id := c.GetHeader("X-Device-ID")
	if len(id) > maxDeviceIDLen {
		return ""
	}
	return id
}

// forwardHeaders mark a request that came through a proxy or tunnel such as
// ngrok, which always adds X-Forwarded-For.
var forwardHeaders = []string{"X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto", "Forwarded", "X-Real-IP"}

// directLocalOnly lets dev login answer only a direct loopback connection:
// the Android emulator (10.0.2.2 is the host's 127.0.0.1) or curl on this
// machine. Anything relayed by a proxy or tunnel gets the same 404 as a
// disabled route, so the backend can be exposed through ngrok for testers
// while dev login stays on for the emulator.
func directLocalOnly(c *gin.Context) {
	if isLoopback(c.Request.RemoteAddr) && !hasForwardHeader(c.Request.Header) {
		c.Next()
		return
	}
	c.AbortWithStatus(http.StatusNotFound)
}

func isLoopback(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func hasForwardHeader(h http.Header) bool {
	for _, k := range forwardHeaders {
		if _, ok := h[http.CanonicalHeaderKey(k)]; ok {
			return true
		}
	}
	return false
}

func (h *AuthHandler) loginDev(c *gin.Context) {
	var in struct {
		Email string `json:"email"`
	}
	if !BindJSON(c, &in) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email == "" || len(email) > maxEmailLen || !strings.Contains(email, "@") {
		Fail(c, http.StatusBadRequest, model.CodeValidationFailed, "invalid email")
		return
	}
	// The dev subject is the email itself; hashing it lets modctl find-email work locally.
	res, err := h.svc.LoginWithEmailHash(c.Request.Context(), "dev", email, h.hashOf(email, true), deviceID(c))
	h.respond(c, res, err)
}

func (h *AuthHandler) loginWith(provider string, v idtoken.Verifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			IDToken string `json:"id_token"`
		}
		if !BindJSON(c, &in) {
			return
		}
		if in.IDToken == "" || len(in.IDToken) > maxIDTokenLen {
			Fail(c, http.StatusBadRequest, model.CodeValidationFailed, "invalid id_token")
			return
		}
		id, err := v.Verify(c.Request.Context(), in.IDToken)
		if errors.Is(err, idtoken.ErrProviderNotConfigured) {
			Fail(c, http.StatusNotImplemented, model.CodeProviderNotConfigured, provider+" login is not configured")
			return
		}
		if errors.Is(err, idtoken.ErrUnavailable) {
			_ = c.Error(err) // logged by AccessLog; never echoed to the client
			Fail(c, http.StatusServiceUnavailable, model.CodeNotReady, provider+" login is temporarily unavailable")
			return
		}
		if err != nil || id.Subject == "" {
			Fail(c, http.StatusUnauthorized, model.CodeUnauthorized, "invalid id token")
			return
		}
		res, err := h.svc.LoginWithEmailHash(c.Request.Context(), provider, id.Subject,
			h.hashOf(id.Email, id.EmailVerified), deviceID(c))
		h.respond(c, res, err)
	}
}

type refreshBody struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *AuthHandler) refresh(c *gin.Context) {
	var in refreshBody
	if !BindJSON(c, &in) {
		return
	}
	if in.RefreshToken == "" {
		Fail(c, http.StatusBadRequest, model.CodeValidationFailed, "refresh_token is required")
		return
	}
	res, err := h.svc.Refresh(c.Request.Context(), in.RefreshToken)
	h.respond(c, res, err)
}

func (h *AuthHandler) logout(c *gin.Context) {
	var in refreshBody
	if !BindJSON(c, &in) {
		return
	}
	if in.RefreshToken == "" {
		Fail(c, http.StatusBadRequest, model.CodeValidationFailed, "refresh_token is required")
		return
	}
	if err := h.svc.Logout(c.Request.Context(), in.RefreshToken); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) respond(c *gin.Context, res model.LoginResult, err error) {
	if err != nil {
		h.fail(c, err)
		return
	}
	OK(c, http.StatusOK, gin.H{
		"access_token":  res.AccessToken,
		"refresh_token": res.RefreshToken,
		"expires_in":    res.ExpiresIn,
		"user": gin.H{"id": res.UserID, "onboarded": res.Onboarded,
			"account_state": res.AccountState, "delete_after": res.DeleteAfter},
	})
}

func (h *AuthHandler) fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrAccountDisabled):
		Fail(c, http.StatusForbidden, model.CodeAccountDisabled, "account disabled")
	case errors.Is(err, service.ErrRefreshReused):
		Fail(c, http.StatusUnauthorized, model.CodeRefreshReused, "refresh token reused")
	case errors.Is(err, service.ErrRefreshInvalid):
		Fail(c, http.StatusUnauthorized, model.CodeRefreshInvalid, "refresh token invalid")
	default:
		FailInternal(c, err)
	}
}
