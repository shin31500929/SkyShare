package service

import (
	"context" //処理の制御
	"fmt"     //文字列・エラー生成
	"regexp"  //正規表現による入力チェック
	"strings" //文字列の操作
	"unicode/utf8"

	"skyshare/internal/model"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`) //ユーザー名の形式を検証するための正規表現

//UserService構造体

// Repositoryにdb操作を依頼する
type UserService struct {
	userRepo UserRepository
}

// UserServiceを生成する関数
func NewUserService(userRepo UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user profile.
func (s *UserService) CreateUser(ctx context.Context, user *model.User) error {
	//ctx：処理の期限やキャンセル情報
	//user：登録したいユーザー情報

	if user == nil {
		return fmt.Errorf("%w: user is required", ErrInvalidInput)
	}

	//TrimSpaceで前後の空白を削除
	user.Username = strings.TrimSpace(user.Username)
	user.DisplayName = strings.TrimSpace(user.DisplayName)
	user.Bio = strings.TrimSpace(user.Bio)

	if err := validateProfile(user.Username, user.DisplayName, user.Bio); err != nil {
		return err
	}

	//Repositoryへの処理依頼
	if err := s.userRepo.Create(ctx, user); err != nil {
		return fmt.Errorf("could not create user: %w", err)
	}

	return nil
}

// ユーザーIDを指定してユーザー情報を返す
func (s *UserService) GetUser(ctx context.Context, id string) (*model.User, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: user ID is required", ErrInvalidInput)
	}

	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("could not get user: %w", err)
	}

	return user, nil
}

// プロフィールの入力値を検証する（ユーザー登録・プロフィール更新で共通）
func validateProfile(username, displayName, bio string) error {
	//正規表現に一致するか判定
	if !usernamePattern.MatchString(username) {
		return fmt.Errorf("%w: username must be 3-30 characters and contain only letters, numbers, and underscores", ErrInvalidInput)
	}

	//表示名が空でないか確認
	if displayName == "" {
		return fmt.Errorf("%w: display name is required", ErrInvalidInput)
	}

	//表示名の文字数を確認
	if utf8.RuneCountInString(displayName) > 50 {
		return fmt.Errorf("%w: display name must be 50 characters or less", ErrInvalidInput)
	}

	//自己紹介の文字数を確認
	if utf8.RuneCountInString(bio) > 500 {
		return fmt.Errorf("%w: bio must be 500 characters or less", ErrInvalidInput)
	}

	return nil
}

// UpdateProfileInput はプロフィール更新の入力。nil の項目は変更しない
type UpdateProfileInput struct {
	Username    *string
	DisplayName *string
	Bio         *string
}

// UpdateProfile はログイン中のユーザー自身のプロフィールを更新する
func (s *UserService) UpdateProfile(ctx context.Context, id string, input UpdateProfileInput) (*model.User, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: user ID is required", ErrInvalidInput)
	}
	if input.Username == nil && input.DisplayName == nil && input.Bio == nil {
		return nil, fmt.Errorf("%w: nothing to update", ErrInvalidInput)
	}

	current, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("could not get user: %w", err)
	}

	username := current.Username
	displayName := current.DisplayName
	bio := current.Bio
	if input.Username != nil {
		username = strings.TrimSpace(*input.Username)
	}
	if input.DisplayName != nil {
		displayName = strings.TrimSpace(*input.DisplayName)
	}
	if input.Bio != nil {
		bio = strings.TrimSpace(*input.Bio)
	}

	if err := validateProfile(username, displayName, bio); err != nil {
		return nil, err
	}

	updated, err := s.userRepo.UpdateProfile(ctx, id, username, displayName, bio)
	if err != nil {
		return nil, fmt.Errorf("could not update user profile: %w", err)
	}

	return updated, nil
}
