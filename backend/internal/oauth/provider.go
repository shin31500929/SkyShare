// Package oauth は外部IDプロバイダー（Google / Apple / X）の資格情報を検証し、
// プロバイダー上のユーザーを特定する。
package oauth

import (
	"context"
	"errors"
)

const (
	ProviderGoogle = "google"
	ProviderApple  = "apple"
	ProviderX      = "x"
)

var (
	// ErrInvalidCredential はIDトークンや認可コードが不正・期限切れ・別アプリ向けであることを表す
	ErrInvalidCredential = errors.New("invalid OAuth credential")

	// ErrProviderUnavailable はプロバイダー側（JWKS取得・トークン交換など）に到達できないことを表す
	ErrProviderUnavailable = errors.New("identity provider unavailable")
)

// Identity はプロバイダーが保証したユーザー情報
type Identity struct {
	Provider string
	Subject  string // プロバイダー内で一意なユーザーID
	Email    string // 検証済みのメールアドレス（取得できない場合は空）
	Name     string // 表示名の候補（取得できない場合は空）
}

// Credential はクライアントから受け取るログイン情報
// Google / Apple は IDToken を、X は Code / CodeVerifier / RedirectURI を使う
type Credential struct {
	IDToken string
	// Nonce はクライアントがSDKに渡した値のSHA-256（16進数）の元になる生の値。
	// 指定された場合、IDトークンのnonceクレームと照合する。
	Nonce string

	Code         string
	CodeVerifier string
	RedirectURI  string
}

// Provider は1つの外部IDプロバイダーを表す
type Provider interface {
	Name() string
	Authenticate(ctx context.Context, credential Credential) (*Identity, error)
}
