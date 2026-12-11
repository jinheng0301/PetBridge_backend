// Package model holds entities, DTOs and constants shared by every layer.
// It must not depend on any other internal package.
package model

import "errors"

// Business error codes returned in {"error":{"code":...}} (backend TRD chapter 8).
const (
	CodeInternal = "INTERNAL"
	CodeNotReady = "NOT_READY"

	// CodeUpgradeRequired: the app is older than MIN_APP_VERSION (HTTP 426).
	CodeUpgradeRequired = "UPGRADE_REQUIRED"

	CodeUnauthorized           = "UNAUTHORIZED"
	CodeValidationFailed       = "VALIDATION_FAILED"
	CodeAccountDisabled        = "ACCOUNT_DISABLED"
	CodeAccountPendingDeletion = "ACCOUNT_PENDING_DELETION"
	CodeRefreshReused          = "REFRESH_REUSED"
	CodeRefreshInvalid         = "REFRESH_INVALID"
	CodeProviderNotConfigured  = "PROVIDER_NOT_CONFIGURED"

	CodeOnboardingRequired = "ONBOARDING_REQUIRED"
	CodeCodeInvalid        = "CODE_INVALID"
	CodeCodeNotFound       = "CODE_NOT_FOUND"
	CodeRoomFull           = "ROOM_FULL"
	CodeAlreadyMember      = "ALREADY_MEMBER"
	CodeRoomLimit          = "ROOM_LIMIT"
	CodeAgeRestricted      = "AGE_RESTRICTED"
	CodeCodeCooldown       = "CODE_COOLDOWN"
	CodeRateLimited        = "RATE_LIMITED"
	CodeRoomNotFound       = "ROOM_NOT_FOUND"
	CodeNotRoomOwner       = "NOT_ROOM_OWNER"
	CodeOwnerCannotLeave   = "OWNER_CANNOT_LEAVE"
	CodeCodeIssueLimit     = "CODE_ISSUE_LIMIT"

	CodeNativeLangCooldown = "NATIVE_LANG_COOLDOWN"

	CodeDeliveryNotFound = "DELIVERY_NOT_FOUND"
	CodeMessageNotFound  = "MESSAGE_NOT_FOUND"
	CodePolishNotReady   = "POLISH_NOT_READY"
	CodeQuotaExceeded    = "QUOTA_EXCEEDED"
	CodeContentBlocked   = "CONTENT_BLOCKED"
	CodeBlockLimit       = "BLOCK_LIMIT"
)

// ErrNotFound is returned by repositories when a row does not exist.
var ErrNotFound = errors.New("not found")

// ErrAlreadyExists is returned by repositories on a unique-constraint conflict.
var ErrAlreadyExists = errors.New("already exists")

// Keys under which middleware stores request-scoped values in gin.Context.
// Middleware writes them and handlers read them, so neither depends on the other.
const (
	CtxRequestID = "request_id"
	CtxUserID    = "auth_user_id"
)
