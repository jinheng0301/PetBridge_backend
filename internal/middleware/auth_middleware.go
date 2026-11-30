package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/model"
)

// TokenParser verifies an access token and returns its subject (user id).
// service.Issuer satisfies it.
type TokenParser interface {
	Parse(token string) (string, error)
}

// AccountChecker reports users.status ("active", "banned", "pending_deletion",
// "deleted") and the deletion deadline. service.UserService satisfies it.
type AccountChecker interface {
	Account(ctx context.Context, userID string) (model.AccountState, error)
}

// Auth requires "Authorization: Bearer <access token>". Every failure is the
// same 401 so callers learn nothing about why. On success the user id is
// stored under model.CtxUserID (read it with handler.UserID). The account must
// also be active: access tokens outlive a ban by up to their TTL, so the status
// is checked on every request (a status-only primary-key lookup).
//
// An account in its deletion grace period gets 403 ACCOUNT_PENDING_DELETION
// with details.delete_after; only routes behind AuthAllowPending let it in.
func Auth(p TokenParser, a AccountChecker) gin.HandlerFunc { return auth(p, a, false) }

// AuthAllowPending is Auth that also lets a pending_deletion account through
// (GET /me, DELETE /me, POST /me/restore; B7b spec 5.2).
func AuthAllowPending(p TokenParser, a AccountChecker) gin.HandlerFunc { return auth(p, a, true) }

func auth(p TokenParser, a AccountChecker, allowPending bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			handler.Fail(c, http.StatusUnauthorized, model.CodeUnauthorized, "unauthorized")
			return
		}
		uid, err := p.Parse(parts[1])
		if err != nil {
			handler.Fail(c, http.StatusUnauthorized, model.CodeUnauthorized, "unauthorized")
			return
		}
		acct, err := a.Account(c.Request.Context(), uid)
		switch {
		case errors.Is(err, model.ErrNotFound):
			handler.Fail(c, http.StatusUnauthorized, model.CodeUnauthorized, "unauthorized")
			return
		case err != nil:
			handler.FailInternal(c, err)
			return
		case acct.Status == "pending_deletion" && allowPending:
		case acct.Status == "pending_deletion":
			var until any
			if acct.DeleteAfter != nil {
				until = acct.DeleteAfter.UTC().Format(time.RFC3339)
			}
			handler.FailDetails(c, http.StatusForbidden, model.CodeAccountPendingDeletion, "account pending deletion",
				gin.H{"delete_after": until})
			return
		case acct.Status != "active":
			handler.Fail(c, http.StatusForbidden, model.CodeAccountDisabled, "account disabled")
			return
		}
		c.Set(model.CtxUserID, uid)
		c.Next()
	}
}
