package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/service"
)

// WidgetHandler serves GET /widget/snapshot with a weak ETag (B7a spec 8.2).
type WidgetHandler struct {
	svc    *service.WidgetService
	authn  gin.HandlerFunc
	limits []gin.HandlerFunc
}

// NewWidgetHandler builds the handler; limits run after authn.
func NewWidgetHandler(svc *service.WidgetService, authn gin.HandlerFunc, limits ...gin.HandlerFunc) *WidgetHandler {
	return &WidgetHandler{svc: svc, authn: authn, limits: limits}
}

// Routes implements server.Module.
func (h *WidgetHandler) Routes(v1 *gin.RouterGroup) {
	hs := append(append([]gin.HandlerFunc{h.authn}, h.limits...), h.snapshot)
	v1.GET("/widget/snapshot", hs...)
}

func (h *WidgetHandler) snapshot(c *gin.Context) {
	snap, err := h.svc.Snapshot(c.Request.Context(), UserID(c))
	if err != nil {
		failRoom(c, err)
		return
	}
	// The ETag covers the content only, so a new generated_at alone does not change it.
	b, err := json.Marshal(struct {
		Me    any `json:"me"`
		Rooms any `json:"rooms"`
	}{snap.Me, snap.Rooms})
	if err != nil {
		FailInternal(c, err)
		return
	}
	sum := sha256.Sum256(b)
	etag := `W/"` + hex.EncodeToString(sum[:16]) + `"`
	c.Header("ETag", etag)
	if c.GetHeader("If-None-Match") == etag {
		c.Status(http.StatusNotModified)
		return
	}
	OK(c, http.StatusOK, snap)
}
