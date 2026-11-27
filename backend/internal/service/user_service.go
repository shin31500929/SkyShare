package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"  //正規表現による入力チェック
	"strings" //文字列の加工

	"skyshare/internal/model"
	"skyshare/internal/repository"
)

var ErrInvalidInput = errors.New("invalid user input")
var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`)

//UserService構造体

// Repositoryにdb操作を依頼する
type UserService struct {
	userRepo *repository.UserRepository
}

// UserServiceを生成する関数
func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user profile.
func (s *UserService) CreateUser(ctx context.Context, user *model.User) error {
	//ctx：処理の期限やキャンセル情報
	//user：登録したいユーザー情報
	user.Username = strings.TrimSpace(user.Username)
	user.DisplayName = strings.TrimSpace(user.DisplayName) //空白を削除
	user.Bio = strings.TrimSpace(user.Bio)

	//正規表現に一致するか判定
	if !usernamePattern.MatchString(user.Username) {
		return fmt.Errorf("%w: username must be 3-30 characters and contain only letters, numbers, and underscores", ErrInvalidInput)
	}

	if user.DisplayName == "" {
		return fmt.Errorf("%w: display name is required", ErrInvalidInput)
	}

	if len([]rune(user.DisplayName)) > 50 {
		return fmt.Errorf("%w: display name must be 50 characters or less", ErrInvalidInput)
	}

	if len([]rune(user.Bio)) > 500 {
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
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("could not get user: %w", err)
	}

	return user, nil
}
