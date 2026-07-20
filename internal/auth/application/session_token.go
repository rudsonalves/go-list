package application

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

func newSessionToken() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("session token generation: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func sessionTokenHash(token string) [32]byte {
	return sha256.Sum256([]byte(token))
}
