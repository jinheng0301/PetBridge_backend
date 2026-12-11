package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/service"
)

// InboxHandler serves the caller's inbox (notice replies spec 5.6).
type InboxHandler struct {
	svc    *service.InboxService
	authn  gin.HandlerFunc
	limits []gin.HandlerFunc
}

// NewInboxHandler builds the handler; limits run after authn on every route.
func NewInboxHandler(svc *service.InboxService, authn gin.HandlerFunc, limits ...gin.HandlerFunc) *InboxHandler {
	return &InboxHandler{svc: svc, authn: authn, limits: limits}
}

// Routes implements server.Module.
func (h *InboxHandler) Routes(v1 *gin.RouterGroup) {
	g := v1.Group("/inbox", append([]gin.HandlerFunc{h.authn}, h.limits...)...)
	g.GET("", h.list)
	g.GET("/unread", h.unread)
	g.POST("/read-all", h.readAll)
	g.POST("/:id/read", h.read)
}

func (h *InboxHandler) list(c *gin.Context) {
	limit := 0
	if s := c.Query("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			failChat(c, &service.ValidationError{Fields: []string{"limit"}})
			return
		}
		limit = n
	}
	page, err := h.svc.List(c.Request.Context(), UserID(c), c.Query("before"), limit)
	if err != nil {
		failChat(c, err)
		return
	}
	OK(c, http.StatusOK, page)
}

func (h *InboxHandler) unread(c *gin.Context) {
	ok, err := h.svc.HasUnread(c.Request.Context(), UserID(c))
	if err != nil {
		failChat(c, err)
		return
	}
	OK(c, http.StatusOK, gin.H{"has_unread": ok})
}

func (h *InboxHandler) read(c *gin.Context) {
	if err := h.svc.MarkRead(c.Request.Context(), UserID(c), c.Param("id")); err != nil {
		failChat(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *InboxHandler) readAll(c *gin.Context) {
	if err := h.svc.MarkAllRead(c.Request.Context(), UserID(c)); err != nil {
		failChat(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
