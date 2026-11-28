package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid" //一意なIDの生成

	"skyshare/internal/auth" //JWT・RefreshToken関連の処理
)

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type AuthService struct {
	refreshRepo RefreshTokenRepository //RefreshTokenのDB操作
	jwtManager  *auth.JWTManager       //JWTの発行・検証
	refreshTTL  time.Duration          //RefreshTokenの有効期限
}

// AuthServiceを生成するコンストラクタ
func NewAuthService(
	refreshRepo RefreshTokenRepository,
	jwtManager *auth.JWTManager,
	refreshTTL time.Duration,
) (*AuthService, error) {

	//Repositoryが存在しない場合はエラーを返す
	if refreshRepo == nil {
		return nil, errors.New("refresh token repository is required")
	}

	//JWTManagerが存在しない場合はエラーを返す
	if jwtManager == nil {
		return nil, errors.New("JWT manager is required")
	}

	//RefreshTokenの有効期間が0以下の場合はエラーを返す
	if refreshTTL <= 0 {
		return nil, errors.New("refresh token TTL must be positive")
	}

	//検証がすべて成功した場合、AuthServiceを生成する
	return &AuthService{
		refreshRepo: refreshRepo,
		jwtManager:  jwtManager,
		refreshTTL:  refreshTTL,
	}, nil
}

// IssueTokens issues an access token and an initial refresh token.
// Call this only after the user has been authenticated.
// 本人確認が済んだユーザーに対して、トークンを発行する処理
func (s *AuthService) IssueTokens(
	ctx context.Context,
	userID string,
) (*TokenPair, error) {

	//空文字や空白だけのユーザーIDを拒否する
	if strings.TrimSpace(userID) == "" {
		return nil, errors.New("user ID is required")
	}

	//JWTを生成する
	accessToken, err := s.jwtManager.GenerateAccessToken(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	//RefreshTokenを生成する
	refreshToken, err := auth.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	//RefreshTokenをハッシュ化する
	tokenHash, err := auth.HashRefreshToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to hash refresh token: %w", err)
	}

	//UUIDを生成
	tokenID := uuid.NewString()
	familyID := uuid.NewString()

	//Repositoryを通じてRegreshTokenの情報をDBに保存
	err = s.refreshRepo.Create(
		ctx,
		tokenID,                      //トークンの識別ID
		userID,                       //所有ユーザー
		familyID,                     //トークンの系列
		tokenHash,                    //ハッシュ化したトークン
		time.Now().Add(s.refreshTTL), //有効期限
	)
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	//トークンのペアを返す
	/*DB：RefreshTokenのハッシュ値を返す
	クライアント：元のRefreshTokenを返す*/
	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// AccessTokenの有効期限が切れた場合に、新しいAccessTokenとRefresTokenをはっこうする
func (s *AuthService) Refresh(
	ctx context.Context,
	rawRefreshToken string,
) (*TokenPair, error) {

	//古いRefreshTokenをハッシュ化する
	oldHash, err := auth.HashRefreshToken(rawRefreshToken)
	if err != nil {
		return nil, err
	}

	//新しいRefreshTokenを生成
	newRefreshToken, err := auth.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	//新しいRefreshTokenもDBに保存するため、ハッシュ化
	newHash, err := auth.HashRefreshToken(newRefreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to hash refresh token: %w", err)
	}

	//新しいToken IDを生成
	newTokenID := uuid.NewString()

	//RefreshTokenを交換する
	/*
		- 古いRefreshTokenが存在すること
		- 有効期限が切れていないこと
		- すでに失効していないこと
		- 古いRefreshTokenを再利用できないこと
	*/
	userID, err := s.refreshRepo.Rotate(
		ctx,
		oldHash,
		newTokenID,
		newHash,
		time.Now().Add(s.refreshTTL),
	)
	if err != nil {
		return nil, err
	}

	//新しいAccessTokenを発行
	accessToken, err := s.jwtManager.GenerateAccessToken(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	//新しいTokenPairを返す
	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

// ユーザーがログアウトするときに呼び出す関数
func (s *AuthService) Logout(

	//RefreshTokenをハッシュ化
	ctx context.Context,
	rawRefreshToken string,
) error {
	tokenHash, err := auth.HashRefreshToken(rawRefreshToken)
	if err != nil {
		return err
	}

	//Repositoryに失効処理を依頼
	return s.refreshRepo.Revoke(ctx, tokenHash)
}
