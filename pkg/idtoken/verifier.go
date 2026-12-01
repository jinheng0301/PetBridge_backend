// Package idtoken verifies Apple / Google ID tokens.
package idtoken

import (
	"context"
	"errors"
)

// ErrProviderNotConfigured means real Apple/Google verification is not wired up yet.
var ErrProviderNotConfigured = errors.New("login provider not configured")

// Identity is what a verified ID token says about its user.
type Identity struct {
	Subject       string // stable account id at the provider
	Email         string // as the provider sent it; may be empty
	EmailVerified bool   // only a verified email may be hashed and stored
}

// Verifier validates a provider ID token and returns who it belongs to.
type Verifier interface {
	Verify(ctx context.Context, idToken string) (Identity, error)
}

// NotConfiguredVerifier is the B2 placeholder until developer accounts exist.
type NotConfiguredVerifier struct{}

func (NotConfiguredVerifier) Verify(context.Context, string) (Identity, error) {
	return Identity{}, ErrProviderNotConfigured
}
