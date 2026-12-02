package service

import (
	"context" //処理の制御
	"fmt"     //文字列・エラー生成
	"strings" //文字列の操作
	"unicode/utf8"

	"skyshare/internal/model"
)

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
	user.DisplayName = strings.TrimSpace(user.DisplayName)
	user.Bio = strings.TrimSpace(user.Bio)

	//ユーザー名の正規化
	username, err := normalizeUsername(user.Username)
	if err != nil {
		return err
	}
	user.Username = username

	//表示名がから出ないか確認
	if user.DisplayName == "" {
		return fmt.Errorf("%w: display name is required", ErrInvalidInput)
	}

	//表示名の文字数を確認
	if utf8.RuneCountInString(user.DisplayName) > 50 {
		return fmt.Errorf("%w: display name must be 50 characters or less", ErrInvalidInput)
	}

	//自己紹介の文字数を確認
	if utf8.RuneCountInString(user.Bio) > 500 {
		return fmt.Errorf("%w: bio must be 500 characters or less", ErrInvalidInput)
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
