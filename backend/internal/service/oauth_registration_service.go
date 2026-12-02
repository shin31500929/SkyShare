package service

import (
	"context"
	"crypto/rand"		//暗号学的に安全な乱数生成
	"crypto/sha256"		//SHA-256によるハッシュ化
	"encoding/base64"	//バイナリデータを文字列に変換
	"errors"
	"fmt"
	"strings"
	"time"

	"skyshare/internal/model"
)

//登録セッションの有効期限
const oauthRegistrationTTL = 10 * time.Minute//TTL:Time To Live

type OAuthRegistrationService struct {
	repo OAuthRegistrationRepository
}


//Serviceを生成する
func NewOAuthRegistrationService(
	repo OAuthRegistrationRepository,
) (*OAuthRegistrationService, error) {

	//Repositoryが存在しない場合エラーを返す
	if repo == nil {
		return nil, errors.New("OAuth registration repository is required")
	}

	//構造体の生成
	return &OAuthRegistrationService{
		repo: repo,//受け取ったRepositoryをフィールドに設定する
	}, nil
}

// OAuth認証済みの新規ユーザーに登録用トークンを発行する。
func (s *OAuthRegistrationService) CreateRegistrationSession(
	ctx context.Context,
	provider string,	//OAuthプロバイダー
	providerUserID string,
	email string,
) (string, error) {

	//Providerの正規化
	provider = strings.TrimSpace(provider)

	//OAuthプロバイダーの検証
	switch provider {
	case "google", "apple", "x":
	default:
		return "", fmt.Errorf("%w: unsupported OAuth provider", ErrInvalidInput)
	}

	//Provider User IDの検証
	if strings.TrimSpace(providerUserID) == "" {
		return "", fmt.Errorf("%w: provider user ID is required", ErrInvalidInput)
	}

	// 暗号学的に安全な32バイトの乱数を生成する。
	randomBytes := make([]byte, 32)//32bytesのスライスを生成
	if _, err := rand.Read(randomBytes); err != nil {//ランダムなデータを生成し、そのスライスに書き込む
		return "", fmt.Errorf("failed to generate registration token: %w", err)
	}

	// クライアントに返すトークン。
	rawToken := base64.RawURLEncoding.EncodeToString(randomBytes)

	// DBにはトークンそのものを保存しない。
	tokenHash := sha256.Sum256([]byte(rawToken))

	session := &model.OAuthRegistrationSession{
		TokenHash:      tokenHash[:],	//Tokenのハッシュ値
		Provider:       provider,		//Google,Apple,X
		ProviderUserID: providerUserID,	//UAuthプロバイダー側のユーザーID
		Email:          email,			//メールアドレス
		ExpiresAt:      time.Now().UTC().Add(oauthRegistrationTTL),
	}

	//Repositoryに保存
	if err := s.repo.Create(ctx, session); err != nil {
		return "", fmt.Errorf("failed to create OAuth registration session: %w", err)
	}

	return rawToken, nil
}

// 登録用トークンを使ってユーザー登録を完了する。
func (s *OAuthRegistrationService) CompleteRegistration(
	ctx context.Context,
	rawToken string,
	username string,
) (*model.User, error) {

	//登録Tokenの検証（Tokenがからの場合エラーを返す）
	if rawToken == "" {
		return nil, fmt.Errorf("%w: registration token is required", ErrInvalidInput)
	}

	normalizedUsername, err := normalizeUsername(username)
	if err != nil {
		return nil, err
	}

	tokenHash := sha256.Sum256([]byte(rawToken))

	//Repositoryに登録処理を依頼
	user, err := s.repo.CompleteRegistration(
		ctx,
		tokenHash[:],
		normalizedUsername,
	)

	//エラー処理
	if err != nil {
		return nil, fmt.Errorf("failed to complete OAuth registration: %w", err)
	}

	return user, nil
}
