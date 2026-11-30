package handler

import (
	"errors"
	"net/http"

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
		g.POST("/onboarding", h.onboarding)
		return
	}
	g := v1.Group("/me")
	g.GET("", h.authnPending, h.me)
	g.DELETE("", h.authnPending, h.deleteMe)
	g.POST("/restore", h.authnPending, h.restore)
	g.POST("/onboarding", h.authn, h.onboarding)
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
	switch {
	case errors.As(err, &ve):
		FailDetails(c, http.StatusBadRequest, model.CodeValidationFailed, "invalid fields", gin.H{"fields": ve.Fields})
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
