package util

import (
	"crypto/rand"
	"encoding/hex"
)

// NewToken returns a cryptographically random 32-byte hex token.
func NewToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
