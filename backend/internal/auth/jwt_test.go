package auth

import (
	"testing"
	"time"
)

func TestJWTManagerGenerateAndValidate(t *testing.T) {
	manager, err := NewJWTManager(
		"01234567890123456789012345678901",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	token, err := manager.GenerateAccessToken("test-user-id")
	if err != nil {
		t.Fatal(err)
	}

	userID, err := manager.ValidateAccessToken(token)
	if err != nil {
		t.Fatal(err)
	}

	if userID != "test-user-id" {
		t.Fatalf("expected test-user-id, got %s", userID)
	}
}

func TestJWTManagerRejectsInvalidToken(t *testing.T) {
	manager, err := NewJWTManager(
		"01234567890123456789012345678901",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.ValidateAccessToken("invalid-token")
	if err == nil {
		t.Fatal("expected invalid token error")
	}
}

func TestJWTManagerRejectsWrongSecret(t *testing.T) {
	manager1, _ := NewJWTManager(
		"01234567890123456789012345678901",
		"skyshare-api",
		15*time.Minute,
	)

	manager2, _ := NewJWTManager(
		"abcdefghijklmnopqrstuvwxyz123456",
		"skyshare-api",
		15*time.Minute,
	)

	token, err := manager1.GenerateAccessToken("test-user-id")
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager2.ValidateAccessToken(token)
	if err == nil {
		t.Fatal("expected token validation to fail")
	}
}

func TestJWTManagerRejectsShortSecret(t *testing.T) {
	_, err := NewJWTManager(
		"short",
		"skyshare-api",
		15*time.Minute,
	)

	if err == nil {
		t.Fatal("expected short secret to be rejected")
	}
}
