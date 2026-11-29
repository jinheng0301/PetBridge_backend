// Package logid turns user ids into the short hashes that appear in logs.
// modctl whois maps a hash back to its user.
package logid

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

const (
	keyLabel = "petbridge-log-user-id"
	hexLen   = 16
)

// New returns the hash function for one signing key. The key is derived, so
// a hash says nothing about the signing key itself; changing the signing key
// changes every hash.
func New(signingKey string) func(userID string) string {
	key := sum([]byte(signingKey), keyLabel)
	return func(userID string) string {
		return hex.EncodeToString(sum(key, userID))[:hexLen]
	}
}

func sum(key []byte, msg string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(msg))
	return m.Sum(nil)
}
