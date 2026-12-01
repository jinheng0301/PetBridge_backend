// Package emailhash turns a login email into the keyed hash stored in
// auth_identities.email_hash. An operator can look an emailed request up by
// it; the address itself cannot be read back (B8a spec 5.2).
package emailhash

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// keyLabel keeps these hashes apart from the log hashes (logid) made from the
// same signing key.
const keyLabel = "petbridge-email-hash"

// Normalize is the form that is hashed: trimmed and lower-cased.
func Normalize(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// New returns the hash function for one signing key. An empty email hashes to
// "". Changing the signing key changes every hash.
func New(signingKey string) func(email string) string {
	key := sum([]byte(signingKey), keyLabel)
	return func(email string) string {
		e := Normalize(email)
		if e == "" {
			return ""
		}
		return hex.EncodeToString(sum(key, e))
	}
}

func sum(key []byte, msg string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(msg))
	return m.Sum(nil)
}
