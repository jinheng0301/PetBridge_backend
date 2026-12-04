package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/service"
)

// UserHandler serves GET /me and POST /me/onboarding, and with WithDeletion
// also DELETE /me and POST /me/restore (B7b).
type UserHandler struct {
	svc          *service.UserService
	authn        gin.HandlerFunc
	del          *service.DeletionService
	authnPending gin.HandlerFunc // lets pending_deletion accounts in; set by WithDeletion
	exp          ExportWriter    // set by WithExport
	expLimit     gin.HandlerFunc
	expGate      gin.HandlerFunc   // set by WithExportGate; runs before expLimit
	expWrite     time.Duration     // write deadline of the export response
	delLimits    []gin.HandlerFunc // set by WithDeletionLimit
}

// ExportWriter writes a user's data export (service.ExportService).
type ExportWriter interface {
	Write(ctx context.Context, userID string, w io.Writer) (started bool, err error)
}

// WithExport adds GET /me/export behind limit (B8a spec 5.1). writeTimeout
// replaces the server's write deadline for that response. Call it after
// WithDeletion, before Routes.
func (h *UserHandler) WithExport(exp ExportWriter, limit gin.HandlerFunc, writeTimeout time.Duration) *UserHandler {
	h.exp, h.expLimit, h.expWrite = exp, limit, writeTimeout
	return h
}

// WithExportGate puts gate in front of GET /me/export, before its rate
// limit, so a request it turns away does not use up the hourly allowance.
// An export holds a database connection for up to a minute, so the gate
// bounds how many run at once. Call it before Routes.
func (h *UserHandler) WithExportGate(gate gin.HandlerFunc) *UserHandler {
	h.expGate = gate
	return h
}

// WithDeletionLimit adds limits that run after authnPending on DELETE /me and
// POST /me/restore: each request or restore notifies every roommate. Call it
// before Routes.
func (h *UserHandler) WithDeletionLimit(limits ...gin.HandlerFunc) *UserHandler {
	h.delLimits = append(h.delLimits, limits...)
	return h
}

// WithDeletion adds DELETE /me and POST /me/restore and puts GET /me and
// both behind authnPending, the Auth variant that admits accounts in their
// deletion grace period. Call it before Routes.
func (h *UserHandler) WithDeletion(del *service.DeletionService, authnPending gin.HandlerFunc) *UserHandler {
	h.del, h.authnPending = del, authnPending
	return h
}

func NewUserHandler(svc *service.UserService, authn gin.HandlerFunc) *UserHandler {
	return &UserHandler{svc: svc, authn: authn}
}

// Routes implements server.Module.
func (h *UserHandler) Routes(v1 *gin.RouterGroup) {
	if h.authnPending == nil {
		g := v1.Group("/me", h.authn)
		g.GET("", h.me)
		g.PATCH("", h.patchMe)
		g.POST("/onboarding", h.onboarding)
		return
	}
	g := v1.Group("/me")
	g.GET("", h.authnPending, h.me)
	g.PATCH("", h.authn, h.patchMe)
	del := append([]gin.HandlerFunc{h.authnPending}, h.delLimits...)
	del = del[:len(del):len(del)] // each append below gets its own array
	g.DELETE("", append(del, h.deleteMe)...)
	g.POST("/restore", append(del, h.restore)...)
	g.POST("/onboarding", h.authn, h.onboarding)
	if h.exp != nil {
		chain := []gin.HandlerFunc{h.authnPending}
		if h.expGate != nil {
			chain = append(chain, h.expGate)
		}
		if h.expLimit != nil {
			chain = append(chain, h.expLimit)
		}
		g.GET("/export", append(chain, h.export)...)
	}
}

// export streams the file. Headers go out with the first byte, so a failure
// before that is an ordinary error response; a failure after it aborts the
// connection, so the client never takes a cut-off file for a whole one.
func (h *UserHandler) export(c *gin.Context) {
	if h.expWrite > 0 {
		_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(h.expWrite))
	}
	fw := &firstWrite{c: c}
	started, err := h.exp.Write(c.Request.Context(), UserID(c), fw)
	if err == nil {
		return
	}
	if !started {
		h.fail(c, err)
		return
	}
	slog.Error("export failed after the response started", "user_id", UserID(c), "error", err.Error())
	panic(http.ErrAbortHandler)
}

// firstWrite sets the attachment headers just before the first byte.
type firstWrite struct {
	c    *gin.Context
	sent bool
}

func (f *firstWrite) Write(p []byte) (int, error) {
	if !f.sent {
		f.sent = true
		name := "petbridge-export-" + time.Now().UTC().Format("2006-01-02") + ".json"
		f.c.Header("Content-Type", "application/json; charset=utf-8")
		f.c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
		f.c.Header("Cache-Control", "no-store")
		f.c.Status(http.StatusOK)
	}
	return f.c.Writer.Write(p)
}

func (h *UserHandler) deleteMe(c *gin.Context) {
	st, err := h.del.Request(c.Request.Context(), UserID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	OK(c, http.StatusOK, gin.H{"account_state": st.Status, "delete_after": st.DeleteAfter})
}

func (h *UserHandler) restore(c *gin.Context) {
	p, err := h.del.Restore(c.Request.Context(), UserID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	OK(c, http.StatusOK, p)
}

func (h *UserHandler) me(c *gin.Context) {
	p, err := h.svc.Me(c.Request.Context(), UserID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	OK(c, http.StatusOK, p)
}

// patchMe is PATCH /me (language detection spec 6.3). Only native_lang may
// change for now; any other or missing field is VALIDATION_FAILED.
func (h *UserHandler) patchMe(c *gin.Context) {
	var in map[string]json.RawMessage
	if !BindJSON(c, &in) {
		return
	}
	var lang string
	raw, ok := in["native_lang"]
	if !ok || len(in) != 1 || json.Unmarshal(raw, &lang) != nil {
		h.fail(c, &service.ValidationError{Fields: []string{"native_lang"}})
		return
	}
	p, err := h.svc.ChangeNativeLang(c.Request.Context(), UserID(c), lang)
	if err != nil {
		h.fail(c, err)
		return
	}
	OK(c, http.StatusOK, p)
}

func (h *UserHandler) onboarding(c *gin.Context) {
	var in model.OnboardingInput
	if !BindJSON(c, &in) {
		return
	}
	res, err := h.svc.Onboard(c.Request.Context(), UserID(c), in)
	if err != nil {
		h.fail(c, err)
		return
	}
	OK(c, http.StatusOK, res)
}

func (h *UserHandler) fail(c *gin.Context, err error) {
	var ve *service.ValidationError
	var cb *service.ContentBlockedError
	var nl *service.NativeLangCooldownError
	switch {
	case errors.As(err, &ve):
		FailDetails(c, http.StatusBadRequest, model.CodeValidationFailed, "invalid fields", gin.H{"fields": ve.Fields})
	case errors.As(err, &nl):
		FailDetails(c, http.StatusConflict, model.CodeNativeLangCooldown, "native language changed recently",
			gin.H{"next_change_at": nl.Next.UTC().Format(time.RFC3339)})
	case errors.As(err, &cb):
		failContentBlocked(c, cb)
	case errors.Is(err, service.ErrAccountDisabled):
		Fail(c, http.StatusForbidden, model.CodeAccountDisabled, "account disabled")
	case errors.Is(err, service.ErrUserNotFound):
		Fail(c, http.StatusUnauthorized, model.CodeUnauthorized, "unauthorized")
	default:
		FailInternal(c, err)
	}
}
