package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
)

var ErrInvalidRefreshToken = errors.New("invalid refresh token")

// GenerateRefreshToken generates a cryptographically secure refresh token.
func GenerateRefreshToken() (string, error) {
	randomBytes := make([]byte, 32)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(randomBytes), nil
}

// HashRefreshToken returns the SHA-256 hash of a refresh token.
func HashRefreshToken(rawToken string) ([]byte, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(rawToken)
	if err != nil || len(decoded) != 32 {
		return nil, ErrInvalidRefreshToken
	}

	hash := sha256.Sum256(decoded)

	return hash[:], nil
}
