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

	updateCalled bool
	updateArgs   [3]string // username, displayName, bio
	updateErr    error
}

// UpdateProfileのモック
func (f *fakeUserRepository) UpdateProfile(
	ctx context.Context,
	id, username, displayName, bio string,
) (*model.User, error) {
	f.updateCalled = true
	f.updateArgs = [3]string{username, displayName, bio}
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	return &model.User{ID: id, Username: username, DisplayName: displayName, Bio: bio}, nil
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

func strPtr(s string) *string { return &s }

// UpdateProfileのテスト
func TestUpdateProfile(t *testing.T) {
	current := &model.User{
		ID:          "test-id",
		Username:    "user_abcdef123456",
		DisplayName: "仮の名前",
		Bio:         "元の自己紹介",
	}

	tests := []struct {
		name       string
		input      UpdateProfileInput
		updateErr  error
		wantErr    error
		wantArgs   [3]string
		wantUpdate bool
	}{
		{
			name:       "ユーザー名だけ変更（他は今の値のまま）",
			input:      UpdateProfileInput{Username: strPtr("  sky_lover ")},
			wantArgs:   [3]string{"sky_lover", "仮の名前", "元の自己紹介"},
			wantUpdate: true,
		},
		{
			name: "全項目を変更",
			input: UpdateProfileInput{
				Username:    strPtr("sky_lover"),
				DisplayName: strPtr(" 空好き "),
				Bio:         strPtr(""),
			},
			wantArgs:   [3]string{"sky_lover", "空好き", ""},
			wantUpdate: true,
		},
		{
			name:    "何も指定しない",
			input:   UpdateProfileInput{},
			wantErr: ErrInvalidInput,
		},
		{
			name:    "ユーザー名の形式が不正",
			input:   UpdateProfileInput{Username: strPtr("空")},
			wantErr: ErrInvalidInput,
		},
		{
			name:    "表示名が空",
			input:   UpdateProfileInput{DisplayName: strPtr("   ")},
			wantErr: ErrInvalidInput,
		},
		{
			name:    "表示名が長すぎる",
			input:   UpdateProfileInput{DisplayName: strPtr(strings.Repeat("あ", 51))},
			wantErr: ErrInvalidInput,
		},
		{
			name:    "自己紹介が長すぎる",
			input:   UpdateProfileInput{Bio: strPtr(strings.Repeat("あ", 501))},
			wantErr: ErrInvalidInput,
		},
		{
			name:       "ユーザー名が使用済み",
			input:      UpdateProfileInput{Username: strPtr("taken_name")},
			updateErr:  ErrUsernameAlreadyExists,
			wantErr:    ErrUsernameAlreadyExists,
			wantArgs:   [3]string{"taken_name", "仮の名前", "元の自己紹介"},
			wantUpdate: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepository{findUser: current, updateErr: tt.updateErr}
			svc := NewUserService(repo)

			user, err := svc.UpdateProfile(context.Background(), "test-id", tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if repo.updateCalled != tt.wantUpdate {
				t.Fatalf("UpdateProfile called = %v, want %v", repo.updateCalled, tt.wantUpdate)
			}
			if tt.wantUpdate && repo.updateArgs != tt.wantArgs {
				t.Errorf("update args = %q, want %q", repo.updateArgs, tt.wantArgs)
			}
			if tt.wantErr == nil && user.Username != tt.wantArgs[0] {
				t.Errorf("returned username = %q, want %q", user.Username, tt.wantArgs[0])
			}
		})
	}
}

func TestUpdateProfileUserNotFound(t *testing.T) {
	repo := &fakeUserRepository{findErr: ErrUserNotFound}
	svc := NewUserService(repo)

	_, err := svc.UpdateProfile(context.Background(), "missing", UpdateProfileInput{Bio: strPtr("x")})
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
	if repo.updateCalled {
		t.Fatal("UpdateProfile should not be called")
	}
}
