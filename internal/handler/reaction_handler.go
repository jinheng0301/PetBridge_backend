package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/service"
)

// ReactionHandler serves emoji reactions on room notices (notice replies spec 5.4).
type ReactionHandler struct {
	svc         *service.ReactionService
	authn       gin.HandlerFunc
	limits      []gin.HandlerFunc
	countsLimit gin.HandlerFunc // optional; the counts route only
}

// WithCountsLimit puts mw in front of the counts route, which does not share
// the add / remove limits: a notice board asks for counts as it scrolls.
// Call it before Routes.
func (h *ReactionHandler) WithCountsLimit(mw gin.HandlerFunc) *ReactionHandler {
	h.countsLimit = mw
	return h
}

// NewReactionHandler builds the handler; limits run after authn on adding and removing.
func NewReactionHandler(svc *service.ReactionService, authn gin.HandlerFunc, limits ...gin.HandlerFunc) *ReactionHandler {
	return &ReactionHandler{svc: svc, authn: authn, limits: limits}
}

// Routes implements server.Module.
func (h *ReactionHandler) Routes(v1 *gin.RouterGroup) {
	g := v1.Group("/rooms/:id", h.authn)
	g.PUT("/messages/:mid/reactions/:emoji", append(append([]gin.HandlerFunc{}, h.limits...), h.react(true))...)
	g.DELETE("/messages/:mid/reactions/:emoji", append(append([]gin.HandlerFunc{}, h.limits...), h.react(false))...)
	if h.countsLimit != nil {
		g.GET("/reactions", h.countsLimit, h.counts)
	} else {
		g.GET("/reactions", h.counts)
	}
}

func (h *ReactionHandler) react(on bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		err := h.svc.React(c.Request.Context(), UserID(c), c.Param("id"), c.Param("mid"), c.Param("emoji"), on)
		if err != nil {
			failChat(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func (h *ReactionHandler) counts(c *gin.Context) {
	var ids []string
	if s := c.Query("ids"); s != "" {
		ids = strings.Split(s, ",")
	}
	out, err := h.svc.Counts(c.Request.Context(), UserID(c), c.Param("id"), ids)
	if err != nil {
		failChat(c, err)
		return
	}
	OK(c, http.StatusOK, out)
}
