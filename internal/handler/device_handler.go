package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/service"
)

// DeviceHandler serves PUT /devices/current (B7a spec 5.2). Login is enough;
// onboarding is not required.
type DeviceHandler struct {
	svc    *service.DeviceService
	authn  gin.HandlerFunc
	limits []gin.HandlerFunc
}

// NewDeviceHandler builds the handler; limits run after authn.
func NewDeviceHandler(svc *service.DeviceService, authn gin.HandlerFunc, limits ...gin.HandlerFunc) *DeviceHandler {
	return &DeviceHandler{svc: svc, authn: authn, limits: limits}
}

// Routes implements server.Module.
func (h *DeviceHandler) Routes(v1 *gin.RouterGroup) {
	hs := append(append([]gin.HandlerFunc{h.authn}, h.limits...), h.put)
	v1.PUT("/devices/current", hs...)
}

func (h *DeviceHandler) put(c *gin.Context) {
	var d model.DeviceRegistration
	if !BindJSON(c, &d) {
		return
	}
	err := h.svc.Register(c.Request.Context(), UserID(c), d)
	var ve *service.ValidationError
	switch {
	case err == nil:
		c.Status(http.StatusNoContent)
	case errors.As(err, &ve):
		FailDetails(c, http.StatusBadRequest, model.CodeValidationFailed, "invalid fields", gin.H{"fields": ve.Fields})
	default:
		FailInternal(c, err)
	}
}
