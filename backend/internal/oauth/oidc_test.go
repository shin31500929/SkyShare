package oauth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testKID = "test-key"

type oidcFixture struct {
	key      *rsa.PrivateKey
	server   *httptest.Server
	provider *OIDCProvider
	fetches  *atomic.Int32
}

func newOIDCFixture(t *testing.T) *oidcFixture {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	fetches := &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetches.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]string{{
				"kty": "RSA",
				"kid": testKID,
				"use": "sig",
				"alg": "RS256",
				"n":   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
				"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
			}},
		})
	}))
	t.Cleanup(server.Close)

	provider, err := NewOIDCProvider(
		ProviderGoogle,
		googleIssuers,
		[]string{"ios-client-id", "android-client-id"},
		NewJWKSCache(server.URL, server.Client()),
	)
	if err != nil {
		t.Fatal(err)
	}

	return &oidcFixture{key: key, server: server, provider: provider, fetches: fetches}
}

func validClaims() jwt.MapClaims {
	now := time.Now()
	return jwt.MapClaims{
		"iss":            "https://accounts.google.com",
		"aud":            "ios-client-id",
		"sub":            "google-user-123",
		"email":          "sky@example.com",
		"email_verified": true,
		"name":           "Sky Lover",
		"iat":            now.Unix(),
		"exp":            now.Add(time.Hour).Unix(),
	}
}

func (f *oidcFixture) sign(t *testing.T, claims jwt.MapClaims, kid string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = kid
	signed, err := token.SignedString(f.key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func TestOIDCProviderAuthenticate(t *testing.T) {
	f := newOIDCFixture(t)

	identity, err := f.provider.Authenticate(context.Background(), Credential{
		IDToken: f.sign(t, validClaims(), testKID),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if identity.Provider != ProviderGoogle || identity.Subject != "google-user-123" {
		t.Errorf("unexpected identity: %+v", identity)
	}
	if identity.Email != "sky@example.com" || identity.Name != "Sky Lover" {
		t.Errorf("unexpected identity: %+v", identity)
	}
}

func TestOIDCProviderCachesJWKS(t *testing.T) {
	f := newOIDCFixture(t)

	for i := 0; i < 3; i++ {
		if _, err := f.provider.Authenticate(context.Background(), Credential{
			IDToken: f.sign(t, validClaims(), testKID),
		}); err != nil {
			t.Fatal(err)
		}
	}

	if got := f.fetches.Load(); got != 1 {
		t.Errorf("expected JWKS to be fetched once, got %d", got)
	}
}

func TestOIDCProviderEmailVerifiedString(t *testing.T) {
	f := newOIDCFixture(t)

	// Appleはemail_verifiedを文字列で返すことがある
	claims := validClaims()
	claims["email_verified"] = "true"
	identity, err := f.provider.Authenticate(context.Background(), Credential{IDToken: f.sign(t, claims, testKID)})
	if err != nil {
		t.Fatal(err)
	}
	if identity.Email != "sky@example.com" {
		t.Errorf("expected verified email, got %q", identity.Email)
	}

	// 未検証のメールアドレスは保存しない
	claims["email_verified"] = false
	identity, err = f.provider.Authenticate(context.Background(), Credential{IDToken: f.sign(t, claims, testKID)})
	if err != nil {
		t.Fatal(err)
	}
	if identity.Email != "" {
		t.Errorf("expected unverified email to be dropped, got %q", identity.Email)
	}
}

func TestOIDCProviderNonce(t *testing.T) {
	f := newOIDCFixture(t)

	rawNonce := "random-nonce-value"
	sum := sha256.Sum256([]byte(rawNonce))

	claims := validClaims()
	claims["nonce"] = hex.EncodeToString(sum[:])
	token := f.sign(t, claims, testKID)

	if _, err := f.provider.Authenticate(context.Background(), Credential{IDToken: token, Nonce: rawNonce}); err != nil {
		t.Fatalf("expected matching nonce to pass: %v", err)
	}

	_, err := f.provider.Authenticate(context.Background(), Credential{IDToken: token, Nonce: "other-nonce"})
	if !errors.Is(err, ErrInvalidCredential) {
		t.Fatalf("expected ErrInvalidCredential for nonce mismatch, got %v", err)
	}
}

func TestOIDCProviderRejectsInvalidTokens(t *testing.T) {
	f := newOIDCFixture(t)

	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		token func() string
	}{
		{"empty token", func() string { return "" }},
		{"garbage", func() string { return "not-a-jwt" }},
		{"wrong audience", func() string {
			c := validClaims()
			c["aud"] = "someone-elses-app"
			return f.sign(t, c, testKID)
		}},
		{"wrong issuer", func() string {
			c := validClaims()
			c["iss"] = "https://evil.example.com"
			return f.sign(t, c, testKID)
		}},
		{"expired", func() string {
			c := validClaims()
			c["iat"] = time.Now().Add(-2 * time.Hour).Unix()
			c["exp"] = time.Now().Add(-time.Hour).Unix()
			return f.sign(t, c, testKID)
		}},
		{"missing exp", func() string {
			c := validClaims()
			delete(c, "exp")
			return f.sign(t, c, testKID)
		}},
		{"missing subject", func() string {
			c := validClaims()
			delete(c, "sub")
			return f.sign(t, c, testKID)
		}},
		{"unknown kid", func() string { return f.sign(t, validClaims(), "unknown") }},
		{"signed by another key", func() string {
			token := jwt.NewWithClaims(jwt.SigningMethodRS256, validClaims())
			token.Header["kid"] = testKID
			s, _ := token.SignedString(otherKey)
			return s
		}},
		{"HS256 algorithm", func() string {
			token := jwt.NewWithClaims(jwt.SigningMethodHS256, validClaims())
			token.Header["kid"] = testKID
			s, _ := token.SignedString([]byte("01234567890123456789012345678901"))
			return s
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := f.provider.Authenticate(context.Background(), Credential{IDToken: tt.token()})
			if !errors.Is(err, ErrInvalidCredential) {
				t.Fatalf("expected ErrInvalidCredential, got %v", err)
			}
		})
	}
}

func TestOIDCProviderJWKSUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	provider, err := NewOIDCProvider(ProviderApple, appleIssuers, []string{"com.example.skyshare"}, NewJWKSCache(server.URL, server.Client()))
	if err != nil {
		t.Fatal(err)
	}

	f := newOIDCFixture(t)
	_, err = provider.Authenticate(context.Background(), Credential{IDToken: f.sign(t, validClaims(), testKID)})
	if !errors.Is(err, ErrProviderUnavailable) {
		t.Fatalf("expected ErrProviderUnavailable, got %v", err)
	}
}

func TestNewOIDCProviderRequiresClientIDs(t *testing.T) {
	if _, err := NewGoogleProvider(nil, nil); err == nil {
		t.Fatal("expected error without client IDs")
	}
}
