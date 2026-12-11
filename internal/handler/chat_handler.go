package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/service"
)

// ChatHandler serves sending and listing room messages and the polish button (backend TRD 7.4).
type ChatHandler struct {
	chat      *service.ChatService
	authn     gin.HandlerFunc
	limits    []gin.HandlerFunc
	listLimit gin.HandlerFunc // optional; runs after authn on the list route
}

// NewChatHandler builds the handler; limits run after authn on the send route only.
func NewChatHandler(chat *service.ChatService, authn gin.HandlerFunc, limits ...gin.HandlerFunc) *ChatHandler {
	return &ChatHandler{chat: chat, authn: authn, limits: limits}
}

// WithListLimit puts mw in front of the list route. Call it before Routes.
func (h *ChatHandler) WithListLimit(mw gin.HandlerFunc) *ChatHandler {
	h.listLimit = mw
	return h
}

// Routes implements server.Module.
func (h *ChatHandler) Routes(v1 *gin.RouterGroup) {
	g := v1.Group("/rooms/:id/messages", h.authn)
	send := append(append([]gin.HandlerFunc{}, h.limits...), h.send)
	g.POST("", send...)
	if h.listLimit != nil {
		g.GET("", h.listLimit, h.list)
	} else {
		g.GET("", h.list)
	}
	if h.listLimit != nil {
		g.GET("/:mid/replies", h.listLimit, h.replies)
	} else {
		g.GET("/:mid/replies", h.replies)
	}
	v1.POST("/deliveries/:id/polish", h.authn, h.polish)
}

func (h *ChatHandler) polish(c *gin.Context) {
	v, err := h.chat.Polish(c.Request.Context(), UserID(c), c.Param("id"))
	if err != nil {
		failChat(c, err)
		return
	}
	OK(c, http.StatusAccepted, v)
}

func (h *ChatHandler) send(c *gin.Context) {
	var in struct {
		ClientMsgID string `json:"client_msg_id"`
		Kind        string `json:"kind"`
		Text        string `json:"text"`
		PhraseID    string `json:"phrase_id"`
		Scope       string `json:"scope"`
		ToUserID    string `json:"to_user_id"`
		Polish      bool   `json:"polish"`
		ParentID    string `json:"parent_id"`
	}
	if !BindJSON(c, &in) {
		return
	}
	v, err := h.chat.Send(c.Request.Context(), UserID(c), c.Param("id"), service.SendInput{
		ClientMsgID: in.ClientMsgID, Kind: in.Kind, Text: in.Text, PhraseID: in.PhraseID,
		Scope: in.Scope, ToUserID: in.ToUserID, Polish: in.Polish, ParentID: in.ParentID,
	})
	if err != nil {
		failChat(c, err)
		return
	}
	OK(c, http.StatusAccepted, v)
}

// pageQuery reads before / after / limit; false means the 400 is written.
func pageQuery(c *gin.Context) (model.PageQuery, bool) {
	q := model.PageQuery{Before: c.Query("before"), After: c.Query("after")}
	if s := c.Query("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			failChat(c, &service.ValidationError{Fields: []string{"limit"}})
			return q, false
		}
		q.Limit = n
	}
	return q, true
}

func (h *ChatHandler) replies(c *gin.Context) {
	q, ok := pageQuery(c)
	if !ok {
		return
	}
	page, err := h.chat.Replies(c.Request.Context(), UserID(c), c.Param("id"), c.Param("mid"), q)
	if err != nil {
		failChat(c, err)
		return
	}
	OK(c, http.StatusOK, page)
}

func (h *ChatHandler) list(c *gin.Context) {
	q, ok := pageQuery(c)
	if !ok {
		return
	}
	q.Scope, q.PeerID = c.Query("scope"), c.Query("peer_id")
	page, err := h.chat.List(c.Request.Context(), UserID(c), c.Param("id"), q)
	if err != nil {
		failChat(c, err)
		return
	}
	if page.Items == nil {
		page.Items = []model.MessageView{}
	}
	OK(c, http.StatusOK, page)
}

// failContentBlocked writes 422 CONTENT_BLOCKED; details name the fields only
// when there are any (a refused message gives no reason, spec 5.4).
func failContentBlocked(c *gin.Context, cb *service.ContentBlockedError) {
	if len(cb.Fields) == 0 {
		Fail(c, http.StatusUnprocessableEntity, model.CodeContentBlocked, "content blocked")
		return
	}
	FailDetails(c, http.StatusUnprocessableEntity, model.CodeContentBlocked, "content blocked", gin.H{"fields": cb.Fields})
}

// failChat maps validation, delivery and quota errors; the rest go to failRoom.
func failChat(c *gin.Context, err error) {
	var ve *service.ValidationError
	var qe *service.QuotaError
	var cb *service.ContentBlockedError
	var rl *service.RateLimitedError
	switch {
	case errors.As(err, &rl) && rl.Reason != "":
		c.Header("Retry-After", strconv.Itoa(RetrySeconds(rl.RetryAfter)))
		FailDetails(c, http.StatusTooManyRequests, model.CodeRateLimited, "too many requests", gin.H{"reason": rl.Reason})
	case errors.As(err, &ve):
		FailDetails(c, http.StatusBadRequest, model.CodeValidationFailed, "invalid fields", gin.H{"fields": ve.Fields})
	case errors.As(err, &cb):
		failContentBlocked(c, cb)
	case errors.Is(err, service.ErrMessageNotFound):
		Fail(c, http.StatusNotFound, model.CodeMessageNotFound, "message not found")
	case errors.Is(err, service.ErrDeliveryNotFound):
		Fail(c, http.StatusNotFound, model.CodeDeliveryNotFound, "delivery not found")
	case errors.Is(err, service.ErrPolishNotReady):
		Fail(c, http.StatusConflict, model.CodePolishNotReady, "this message cannot be polished yet")
	case errors.As(err, &qe):
		if qe.Reason == service.QuotaMinuteLimit {
			c.Header("Retry-After", strconv.Itoa(RetrySeconds(qe.RetryAfter)))
		}
		FailDetails(c, http.StatusTooManyRequests, model.CodeQuotaExceeded, "polish quota exceeded", gin.H{"reason": qe.Reason})
	default:
		failRoom(c, err)
	}
}
