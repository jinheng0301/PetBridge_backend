// Package service holds the business logic. It never writes SQL (that is the
// repository layer) and never depends on Gin.
package service

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrAccountDisabled = errors.New("account disabled")
	// ErrNotInGrace: a system check-in for an account no longer in its deletion grace period (B7b).
	ErrNotInGrace     = errors.New("account not in deletion grace period")
	ErrRefreshInvalid = errors.New("refresh token invalid")
	ErrRefreshReused  = errors.New("refresh token reused")
	ErrUserNotFound   = errors.New("user not found")

	ErrOnboardingRequired = errors.New("onboarding required")
	ErrCodeInvalid        = errors.New("invite code invalid")
	// ErrCodeTaken is ErrCodeInvalid for a real code someone else used first,
	// or one voided when its room filled or was dissolved: the caller lost a race, not a guess,
	// so it does not count toward the wrong-code limits. The client sees
	// CODE_INVALID as for any other invalid code.
	ErrCodeTaken     = fmt.Errorf("%w: taken", ErrCodeInvalid)
	ErrCodeNotFound  = errors.New("invite code not found") // not the caller's, or no such code
	ErrRoomFull      = errors.New("room full")
	ErrRoomLimit     = errors.New("room limit reached")
	ErrAgeRestricted = errors.New("age restricted")
	ErrRoomNotFound  = errors.New("room not found")

	ErrNotRoomOwner      = errors.New("not the room owner")
	ErrOwnerCannotLeave  = errors.New("owner cannot leave own room")
	ErrCannotRemoveOwner = errors.New("cannot remove the room owner")

	ErrDeliveryNotFound = errors.New("delivery not found")
	ErrMessageNotFound  = errors.New("message not found") // a reply's or reaction's target is gone or hidden
	ErrPolishNotReady   = errors.New("polish not ready")

	ErrBlockLimit = errors.New("block limit reached")

	ErrAIUnavailable    = errors.New("ai: every provider failed")
	ErrAIBudgetExceeded = errors.New("ai: daily hard cap reached")
)

// Reasons of a CodeIssueLimitError, in the order the checks run.
const (
	ReasonRoomFull      = "room_full"
	ReasonEnoughUnused  = "enough_unused"
	ReasonDailyLimit    = "daily_limit"
	ReasonLifetimeLimit = "lifetime_limit"
)

// CodeIssueLimitError reports why the owner cannot issue another code.
type CodeIssueLimitError struct{ Reason string }

func (e *CodeIssueLimitError) Error() string { return "code issue limit: " + e.Reason }

// AlreadyMemberError reports that the user already belongs to RoomID.
type AlreadyMemberError struct{ RoomID string }

func (e *AlreadyMemberError) Error() string { return "already a member of room " + e.RoomID }

// CooldownError reports a join cooldown that ends after RetryAfter.
type CooldownError struct{ RetryAfter time.Duration }

func (e *CooldownError) Error() string { return "join cooldown active" }

// RateLimitedError reports a rate limit that lifts after RetryAfter.
// Reason names the limit when callers must tell them apart; empty is the plain limit.
type RateLimitedError struct {
	RetryAfter time.Duration
	Reason     string
}

// ReasonNoticeDaily marks the ten-room-notices-a-day limit (design 5 item 3).
const ReasonNoticeDaily = "notice_daily"

// ReasonReplyDaily marks the thirty-replies-a-day limit (notice replies spec 5.2).
const ReasonReplyDaily = "reply_daily"

func (e *RateLimitedError) Error() string { return "rate limited" }

// ContentBlockedError reports text refused by moderation. Fields names the
// offending request fields (onboarding); it is empty for a message, whose
// refusal gives no reason (spec 5.4).
type ContentBlockedError struct{ Fields []string }

func (e *ContentBlockedError) Error() string { return "content blocked" }

// ValidationError lists the names of the invalid request fields.
type ValidationError struct{ Fields []string }

func (e *ValidationError) Error() string {
	return "invalid fields: " + strings.Join(e.Fields, ",")
}
