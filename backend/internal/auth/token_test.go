package auth

import (
	"bytes"
	"testing"
)

func TestGenerateRefreshToken(t *testing.T) {
	token1, err := GenerateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}

	token2, err := GenerateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}

	if token1 == token2 {
		t.Fatal("refresh tokens must be unique")
	}

	hash, err := HashRefreshToken(token1)
	if err != nil {
		t.Fatal(err)
	}

	if len(hash) != 32 {
		t.Fatalf("expected 32-byte hash, got %d", len(hash))
	}
}

func TestHashRefreshToken(t *testing.T) {
	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}

	hash1, err := HashRefreshToken(token)
	if err != nil {
		t.Fatal(err)
	}

	hash2, err := HashRefreshToken(token)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(hash1, hash2) {
		t.Fatal("same token must produce the same hash")
	}
}

func TestHashRefreshTokenRejectsInvalidInput(t *testing.T) {
	_, err := HashRefreshToken("invalid-token")

	if err == nil {
		t.Fatal("expected invalid refresh token error")
	}
}
