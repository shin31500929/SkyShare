package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"skyshare/internal/model"
	"skyshare/internal/oauth"
)

const (
	defaultDisplayName = "SkyShare User"
	maxDisplayNameLen  = 50
)

var ErrUnsupportedProvider = errors.New("unsupported OAuth provider")

// IdentityRepository はOAuthアカウントとユーザーの紐づけを扱う
type IdentityRepository interface {
	FindOrCreateUser(
		ctx context.Context,
		provider string,
		providerUserID string,
		email string,
		newUser *model.User,
		generateUsername func() (string, error),
	) (*model.User, bool, error)
}

// TokenIssuer は本人確認済みユーザーにトークンを発行する（AuthService）
type TokenIssuer interface {
	IssueTokens(ctx context.Context, userID string) (*TokenPair, error)
}

// LoginResult はOAuthログインの結果
type LoginResult struct {
	Tokens    *TokenPair
	User      *model.User
	IsNewUser bool
}

// OAuthService は外部IDプロバイダーでの本人確認と、SkyShareユーザーへのログインを行う
type OAuthService struct {
	providers    map[string]oauth.Provider
	identityRepo IdentityRepository
	tokenIssuer  TokenIssuer
}

func NewOAuthService(
	providers []oauth.Provider,
	identityRepo IdentityRepository,
	tokenIssuer TokenIssuer,
) (*OAuthService, error) {
	if identityRepo == nil {
		return nil, errors.New("identity repository is required")
	}
	if tokenIssuer == nil {
		return nil, errors.New("token issuer is required")
	}

	byName := make(map[string]oauth.Provider, len(providers))
	for _, p := range providers {
		if p == nil {
			continue
		}
		byName[p.Name()] = p
	}

	return &OAuthService{
		providers:    byName,
		identityRepo: identityRepo,
		tokenIssuer:  tokenIssuer,
	}, nil
}

// Login はプロバイダーの資格情報を検証し、ユーザーを取得（初回は作成）してトークンを発行する。
// displayName はプロバイダーが名前を返さない場合（Googleで名前が取得できない場合など）に使う初回登録用の表示名。
func (s *OAuthService) Login(
	ctx context.Context,
	providerName string,
	credential oauth.Credential,
	displayName string,
) (*LoginResult, error) {
	provider, ok := s.providers[providerName]
	if !ok {
		return nil, ErrUnsupportedProvider
	}

	identity, err := provider.Authenticate(ctx, credential)
	if err != nil {
		return nil, err
	}

	newUser := &model.User{
		DisplayName: normalizeDisplayName(identity.Name, displayName),
	}

	user, created, err := s.identityRepo.FindOrCreateUser(
		ctx,
		identity.Provider,
		identity.Subject,
		identity.Email,
		newUser,
		generateUsername,
	)
	if err != nil {
		return nil, fmt.Errorf("could not sign in user: %w", err)
	}

	tokens, err := s.tokenIssuer.IssueTokens(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Tokens:    tokens,
		User:      user,
		IsNewUser: created,
	}, nil
}

// プロバイダーの名前 → クライアント指定の名前 → 既定値 の順で表示名を決める
func normalizeDisplayName(candidates ...string) string {
	for _, c := range candidates {
		name := strings.Join(strings.Fields(c), " ")
		if name == "" || !utf8.ValidString(name) {
			continue
		}
		if utf8.RuneCountInString(name) > maxDisplayNameLen {
			name = string([]rune(name)[:maxDisplayNameLen])
		}
		return name
	}
	return defaultDisplayName
}

// 初回ログイン時の仮ユーザー名（例：user_3f9a1c0b7d2e）
// users_username_format（^[a-zA-Z0-9_]{3,30}$）を満たす
func generateUsername() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "user_" + hex.EncodeToString(b), nil
}
