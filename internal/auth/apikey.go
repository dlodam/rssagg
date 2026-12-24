package auth

import (
	"crypto/rand"
	"encoding/hex"
)

// GenerateAPIKey returns a new API key: 32 cryptographically
// secure random bytes, encoded as 64 hex characters.
func GenerateAPIKey() (string, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", err
	}
	return hex.EncodeToString(key), nil
}
