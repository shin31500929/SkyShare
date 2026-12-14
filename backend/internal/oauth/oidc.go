package oauth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	GoogleJWKSURL = "https://www.googleapis.com/oauth2/v3/certs"
	AppleJWKSURL  = "https://appleid.apple.com/auth/keys"
)

var (
	googleIssuers = []string{"https://accounts.google.com", "accounts.google.com"}
	appleIssuers  = []string{"https://appleid.apple.com"}
)

// idTokenClaims はGoogle / AppleのIDトークンに含まれるクレーム
type idTokenClaims struct {
	jwt.RegisteredClaims
	Email         string `json:"email"`
	EmailVerified any    `json:"email_verified"` // Appleは文字列 "true" を返すことがある
	Name          string `json:"name"`
	Nonce         string `json:"nonce"`
}

func (c *idTokenClaims) emailVerified() bool {
	switch v := c.EmailVerified.(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(v, "true")
	default:
		return false
	}
}

// OIDCProvider はOpenID ConnectのIDトークンを検証するプロバイダー（Google / Apple）
type OIDCProvider struct {
	name      string
	issuers   []string
	audiences []string // 許可するクライアントID（iOS / Android / Web など）
	keys      *JWKSCache
	now       func() time.Time
}

func NewOIDCProvider(
	name string,
	issuers []string,
	audiences []string,
	keys *JWKSCache,
) (*OIDCProvider, error) {
	if name == "" {
		return nil, errors.New("provider name is required")
	}
	if len(issuers) == 0 {
		return nil, errors.New("at least one issuer is required")
	}
	if len(audiences) == 0 {
		return nil, fmt.Errorf("%s: at least one client ID is required", name)
	}
	if keys == nil {
		return nil, errors.New("JWKS cache is required")
	}

	return &OIDCProvider{
		name:      name,
		issuers:   issuers,
		audiences: audiences,
		keys:      keys,
		now:       time.Now,
	}, nil
}

// NewGoogleProvider はGoogleのIDトークンを検証するプロバイダーを生成する
func NewGoogleProvider(clientIDs []string, httpClient *http.Client) (*OIDCProvider, error) {
	return NewOIDCProvider(ProviderGoogle, googleIssuers, clientIDs, NewJWKSCache(GoogleJWKSURL, httpClient))
}

// NewAppleProvider はSign in with AppleのIDトークンを検証するプロバイダーを生成する
// clientIDs にはアプリのBundle ID（およびWeb用のServices ID）を指定する
func NewAppleProvider(clientIDs []string, httpClient *http.Client) (*OIDCProvider, error) {
	return NewOIDCProvider(ProviderApple, appleIssuers, clientIDs, NewJWKSCache(AppleJWKSURL, httpClient))
}

func (p *OIDCProvider) Name() string {
	return p.name
}

func (p *OIDCProvider) Authenticate(ctx context.Context, credential Credential) (*Identity, error) {
	if strings.TrimSpace(credential.IDToken) == "" {
		return nil, fmt.Errorf("%w: id_token is required", ErrInvalidCredential)
	}

	claims := &idTokenClaims{}

	_, err := jwt.ParseWithClaims(
		credential.IDToken,
		claims,
		func(token *jwt.Token) (any, error) {
			kid, _ := token.Header["kid"].(string)
			if kid == "" {
				return nil, fmt.Errorf("%w: missing kid", ErrInvalidCredential)
			}
			return p.keys.Key(ctx, kid)
		},
		jwt.WithValidMethods([]string{"RS256"}), // 署名アルゴリズムをRS256に限定
		jwt.WithAudience(p.audiences...),        // 自分のアプリ向けに発行されたトークンのみ許可
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(30*time.Second),
		jwt.WithTimeFunc(p.now),
	)
	if err != nil {
		if errors.Is(err, ErrProviderUnavailable) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %v", ErrInvalidCredential, err)
	}

	if !slices.Contains(p.issuers, claims.Issuer) {
		return nil, fmt.Errorf("%w: unexpected issuer", ErrInvalidCredential)
	}

	if claims.Subject == "" || len(claims.Subject) > 255 {
		return nil, fmt.Errorf("%w: invalid subject", ErrInvalidCredential)
	}

	// リプレイ対策：クライアントがnonceを送ってきた場合、SHA-256(nonce)とトークンのnonceを照合する
	if credential.Nonce != "" {
		sum := sha256.Sum256([]byte(credential.Nonce))
		expected := hex.EncodeToString(sum[:])
		if subtle.ConstantTimeCompare([]byte(expected), []byte(claims.Nonce)) != 1 {
			return nil, fmt.Errorf("%w: nonce mismatch", ErrInvalidCredential)
		}
	}

	identity := &Identity{
		Provider: p.name,
		Subject:  claims.Subject,
		Name:     claims.Name,
	}

	if claims.Email != "" && claims.emailVerified() {
		identity.Email = claims.Email
	}

	return identity, nil
}
