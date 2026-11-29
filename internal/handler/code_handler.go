package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/service"
)

// CodeHandler serves GET /codes and GET /codes/{code}/share-card.
type CodeHandler struct {
	codes      *service.CodeService
	authn      gin.HandlerFunc
	shareLimit []gin.HandlerFunc
}

// WithShareLimit adds limits that run after authn on the share-card route.
func (h *CodeHandler) WithShareLimit(limits ...gin.HandlerFunc) *CodeHandler {
	h.shareLimit = append(h.shareLimit, limits...)
	return h
}

func NewCodeHandler(codes *service.CodeService, authn gin.HandlerFunc) *CodeHandler {
	return &CodeHandler{codes: codes, authn: authn}
}

// Routes implements server.Module.
func (h *CodeHandler) Routes(v1 *gin.RouterGroup) {
	v1.GET("/codes", h.authn, h.list)
	v1.GET("/codes/:code/share-card", append(append([]gin.HandlerFunc{h.authn}, h.shareLimit...), h.shareCard)...)
}

func (h *CodeHandler) shareCard(c *gin.Context) {
	card, err := h.codes.ShareCard(c.Request.Context(), UserID(c), c.Param("code"))
	if err != nil {
		failRoom(c, err)
		return
	}
	OK(c, http.StatusOK, card)
}

func (h *CodeHandler) list(c *gin.Context) {
	items, err := h.codes.List(c.Request.Context(), UserID(c))
	if err != nil {
		failRoom(c, err)
		return
	}
	OK(c, http.StatusOK, items)
}
