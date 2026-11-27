package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"skyshare/internal/model"
)

// Repositoryから返すテスト用エラー
var errTestRepository = errors.New("database error")

// テスト用のRepository
type fakeUserRepository struct {
	createCalled bool
	findCalled   bool
	createdUser  *model.User
	findUser     *model.User
	createErr    error
	findErr      error
	foundID      string
}

// Createのモック
func (f *fakeUserRepository) Create(
	ctx context.Context,
	user *model.User,
) error {
	f.createCalled = true
	f.createdUser = user
	return f.createErr
}

// FindByIDのモック
func (f *fakeUserRepository) FindByID(
	ctx context.Context,
	id string,
) (*model.User, error) {
	f.findCalled = true
	f.foundID = id
	return f.findUser, f.findErr
}

// CreateUserのテスト
func TestCreateUser(t *testing.T) {
	tests := []struct {
		name         string
		user         *model.User
		repoErr      error
		wantErr      error
		wantRepoCall bool
	}{
		{
			name: "正常なユーザー登録",
			user: &model.User{
				Username:    "test_user",
				DisplayName: "Test User",
				Bio:         "Hello",
			},
			wantRepoCall: true,
		},
		{
			name: "Usernameが短すぎる",
			user: &model.User{
				Username:    "ab",
				DisplayName: "Test User",
			},
			wantErr: ErrInvalidInput,
		},
		{
			name: "Usernameが長すぎる",
			user: &model.User{
				Username:    strings.Repeat("a", 31),
				DisplayName: "Test User",
			},
			wantErr: ErrInvalidInput,
		},
		{
			name: "Usernameに不正な文字がある",
			user: &model.User{
				Username:    "test-user",
				DisplayName: "Test User",
			},
			wantErr: ErrInvalidInput,
		},
		{
			name: "DisplayNameが空",
			user: &model.User{
				Username: "test_user",
			},
			wantErr: ErrInvalidInput,
		},
		{
			name: "DisplayNameが51文字",
			user: &model.User{
				Username:    "test_user",
				DisplayName: strings.Repeat("あ", 51),
			},
			wantErr: ErrInvalidInput,
		},
		{
			name: "Bioが501文字",
			user: &model.User{
				Username:    "test_user",
				DisplayName: "Test User",
				Bio:         strings.Repeat("あ", 501),
			},
			wantErr: ErrInvalidInput,
		},
		{
			name:    "Userがnil",
			user:    nil,
			wantErr: ErrInvalidInput,
		},
		{
			name: "Repositoryで登録エラー",
			user: &model.User{
				Username:    "test_user",
				DisplayName: "Test User",
			},
			repoErr:      errTestRepository,
			wantErr:      errTestRepository,
			wantRepoCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepository{
				createErr: tt.repoErr,
			}

			svc := NewUserService(repo)

			err := svc.CreateUser(context.Background(), tt.user)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf(
						"expected error %v, got %v",
						tt.wantErr,
						err,
					)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if repo.createCalled != tt.wantRepoCall {
				t.Errorf(
					"Create called = %v, want %v",
					repo.createCalled,
					tt.wantRepoCall,
				)
			}
		})
	}
}

// 入力値の前後の空白が削除されることを確認
func TestCreateUserTrimsWhitespace(t *testing.T) {
	repo := &fakeUserRepository{}
	svc := NewUserService(repo)

	user := &model.User{
		Username:    "  test_user  ",
		DisplayName: "  Test User  ",
		Bio:         "  Hello  ",
	}

	err := svc.CreateUser(context.Background(), user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.Username != "test_user" {
		t.Errorf(
			"Username = %q, want %q",
			user.Username,
			"test_user",
		)
	}

	if user.DisplayName != "Test User" {
		t.Errorf(
			"DisplayName = %q, want %q",
			user.DisplayName,
			"Test User",
		)
	}

	if user.Bio != "Hello" {
		t.Errorf(
			"Bio = %q, want %q",
			user.Bio,
			"Hello",
		)
	}
}

// GetUserのテスト
func TestGetUser(t *testing.T) {
	expectedUser := &model.User{
		ID:          "test-id",
		Username:    "test_user",
		DisplayName: "Test User",
	}

	tests := []struct {
		name         string
		id           string
		repoUser     *model.User
		repoErr      error
		wantErr      error
		wantRepoCall bool
	}{
		{
			name:         "正常なユーザー取得",
			id:           "test-id",
			repoUser:     expectedUser,
			wantRepoCall: true,
		},
		{
			name:    "IDが空",
			id:      "",
			wantErr: ErrInvalidInput,
		},
		{
			name:    "IDが空白のみ",
			id:      "   ",
			wantErr: ErrInvalidInput,
		},
		{
			name:         "Repositoryで取得エラー",
			id:           "test-id",
			repoErr:      errTestRepository,
			wantErr:      errTestRepository,
			wantRepoCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepository{
				findUser: tt.repoUser,
				findErr:  tt.repoErr,
			}

			svc := NewUserService(repo)

			user, err := svc.GetUser(context.Background(), tt.id)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf(
						"expected error %v, got %v",
						tt.wantErr,
						err,
					)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if repo.findCalled != tt.wantRepoCall {
				t.Errorf(
					"FindByID called = %v, want %v",
					repo.findCalled,
					tt.wantRepoCall,
				)
			}

			if tt.wantErr == nil && user != tt.repoUser {
				t.Errorf(
					"returned user does not match expected user",
				)
			}
		})
	}
}
