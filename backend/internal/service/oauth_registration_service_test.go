
package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"skyshare/internal/model"
)

// OAuthRegistrationRepositoryのモック
type mockOAuthRegistrationRepository struct {
	createFunc            func(context.Context, *model.OAuthRegistrationSession) error
	completeRegistrationFunc func(context.Context, []byte, string) (*model.User, error)

	createdSession *model.OAuthRegistrationSession
	receivedHash   []byte
	receivedUsername string
}

func (m *mockOAuthRegistrationRepository) Create(
	ctx context.Context,
	session *model.OAuthRegistrationSession,
) error {
	m.createdSession = session

	if m.createFunc != nil {
		return m.createFunc(ctx, session)
	}

	return nil
}

func (m *mockOAuthRegistrationRepository) CompleteRegistration(
	ctx context.Context,
	tokenHash []byte,
	username string,
) (*model.User, error) {
	m.receivedHash = tokenHash
	m.receivedUsername = username

	if m.completeRegistrationFunc != nil {
		return m.completeRegistrationFunc(ctx, tokenHash, username)
	}

	return &model.User{
		Username:    username,
		DisplayName: username,
	}, nil
}

// Repositoryがnilの場合、Serviceを生成できないことを確認
func TestNewOAuthRegistrationService_NilRepository(t *testing.T) {
	_, err := NewOAuthRegistrationService(nil)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// 正常な登録セッション作成
func TestCreateRegistrationSession_Success(t *testing.T) {
	repo := &mockOAuthRegistrationRepository{}

	service, err := NewOAuthRegistrationService(repo)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	rawToken, err := service.CreateRegistrationSession(
		context.Background(),
		"google",
		"provider-user-123",
		"user@example.com",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if rawToken == "" {
		t.Fatal("expected registration token, got empty string")
	}

	if repo.createdSession == nil {
		t.Fatal("expected repository Create to be called")
	}

	if len(repo.createdSession.TokenHash) != 32 {
		t.Errorf(
			"expected token hash length 32, got %d",
			len(repo.createdSession.TokenHash),
		)
	}

	if repo.createdSession.Provider != "google" {
		t.Errorf("unexpected provider: %s", repo.createdSession.Provider)
	}

	if repo.createdSession.ProviderUserID != "provider-user-123" {
		t.Errorf("unexpected provider user ID: %s", repo.createdSession.ProviderUserID)
	}

	if repo.createdSession.Email != "user@example.com" {
		t.Errorf("unexpected email: %s", repo.createdSession.Email)
	}

	if time.Until(repo.createdSession.ExpiresAt) <= 0 {
		t.Error("expected expiration time in the future")
	}
}

// 許可されていないProviderを拒否する
func TestCreateRegistrationSession_InvalidProvider(t *testing.T) {
	repo := &mockOAuthRegistrationRepository{}
	service, _ := NewOAuthRegistrationService(repo)

	_, err := service.CreateRegistrationSession(
		context.Background(),
		"facebook",
		"provider-user-123",
		"user@example.com",
	)

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}

	if repo.createdSession != nil {
		t.Error("repository Create should not be called")
	}
}

// Provider User IDが空の場合、拒否する
func TestCreateRegistrationSession_EmptyProviderUserID(t *testing.T) {
	repo := &mockOAuthRegistrationRepository{}
	service, _ := NewOAuthRegistrationService(repo)

	_, err := service.CreateRegistrationSession(
		context.Background(),
		"google",
		"   ",
		"user@example.com",
	)

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

// Repositoryの保存に失敗した場合、エラーを返す
func TestCreateRegistrationSession_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockOAuthRegistrationRepository{
		createFunc: func(
			_ context.Context,
			_ *model.OAuthRegistrationSession,
		) error {
			return expectedErr
		},
	}

	service, _ := NewOAuthRegistrationService(repo)

	_, err := service.CreateRegistrationSession(
		context.Background(),
		"google",
		"provider-user-123",
		"user@example.com",
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected wrapped database error, got %v", err)
	}
}

// 正常な登録完了
func TestCompleteRegistration_Success(t *testing.T) {
	repo := &mockOAuthRegistrationRepository{}
	service, _ := NewOAuthRegistrationService(repo)

	rawToken := "test-registration-token"

	user, err := service.CompleteRegistration(
		context.Background(),
		rawToken,
		"test_user",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user == nil {
		t.Fatal("expected user, got nil")
	}

	if user.Username != "test_user" {
		t.Errorf("unexpected username: %s", user.Username)
	}

	if user.DisplayName != "test_user" {
		t.Errorf("unexpected display name: %s", user.DisplayName)
	}

	if len(repo.receivedHash) != 32 {
		t.Errorf("expected SHA-256 hash length 32, got %d", len(repo.receivedHash))
	}

	if repo.receivedUsername != "test_user" {
		t.Errorf("unexpected username passed to repository: %s", repo.receivedUsername)
	}
}

// 登録トークンが空の場合、拒否する
func TestCompleteRegistration_EmptyToken(t *testing.T) {
	repo := &mockOAuthRegistrationRepository{}
	service, _ := NewOAuthRegistrationService(repo)

	_, err := service.CompleteRegistration(
		context.Background(),
		"",
		"test_user",
	)

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}

	if repo.receivedHash != nil {
		t.Error("repository CompleteRegistration should not be called")
	}
}

// ユーザー名が不正な場合、拒否する
func TestCompleteRegistration_InvalidUsername(t *testing.T) {
	repo := &mockOAuthRegistrationRepository{}
	service, _ := NewOAuthRegistrationService(repo)

	_, err := service.CompleteRegistration(
		context.Background(),
		"test-registration-token",
		"ab",
	)

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}

	if repo.receivedHash != nil {
		t.Error("repository CompleteRegistration should not be called")
	}
}

// Repositoryの登録処理が失敗した場合、エラーを返す
func TestCompleteRegistration_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockOAuthRegistrationRepository{
		completeRegistrationFunc: func(
			_ context.Context,
			_ []byte,
			_ string,
		) (*model.User, error) {
			return nil, expectedErr
		},
	}

	service, _ := NewOAuthRegistrationService(repo)

	_, err := service.CompleteRegistration(
		context.Background(),
		"test-registration-token",
		"test_user",
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected wrapped database error, got %v", err)
	}
}
