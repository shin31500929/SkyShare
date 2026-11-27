package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"skyshare/internal/domain"
	"skyshare/internal/model"
)

// テスト用DBとRepositoryを準備する
func setupTestRepository(t *testing.T) (*pgxpool.Pool, *UserRepository) {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatalf("failed to parse TEST_DATABASE_URL: %v", err)
	}

	// 開発用DBへの誤接続を防止
	if config.ConnConfig.Database != "skyshare_test" {
		t.Fatalf(
			"refusing to run tests against database %q",
			config.ConnConfig.Database,
		)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("failed to ping test database: %v", err)
	}

	repo := NewUserRepository(pool)

	t.Cleanup(func() {
		pool.Close()
	})

	return pool, repo
}

// テストごとに重複しないUsernameを生成する
func uniqueUsername() string {
	return "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
}

// Createのテスト
func TestUserRepository_Create(t *testing.T) {
	pool, repo := setupTestRepository(t)

	username := uniqueUsername()

	user := &model.User{
		Username:    username,
		DisplayName: "Test User",
		Bio:         "Test bio",
		AvatarKey:   "avatars/test.png",
	}

	err := repo.Create(context.Background(), user)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(
			context.Background(),
			"DELETE FROM users WHERE id = $1",
			user.ID,
		)
	})

	if user.ID == "" {
		t.Error("user ID should not be empty")
	}

	if _, err := uuid.Parse(user.ID); err != nil {
		t.Errorf("user ID is not a valid UUID: %v", err)
	}

	if user.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}

	if user.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should not be zero")
	}
}

// Usernameの重複検出テスト
func TestUserRepository_CreateDuplicateUsername(t *testing.T) {
	pool, repo := setupTestRepository(t)

	username := uniqueUsername()

	firstUser := &model.User{
		Username:    username,
		DisplayName: "First User",
	}

	err := repo.Create(context.Background(), firstUser)
	if err != nil {
		t.Fatalf("first Create() error = %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(
			context.Background(),
			"DELETE FROM users WHERE LOWER(username) = LOWER($1)",
			username,
		)
	})

	// 大文字・小文字だけを変えたUsername
	secondUser := &model.User{
		Username:    strings.ToUpper(username),
		DisplayName: "Second User",
	}

	err = repo.Create(context.Background(), secondUser)

	if !errors.Is(err, domain.ErrUsernameAlreadyExists) {
		t.Errorf(
			"expected ErrUsernameAlreadyExists, got %v",
			err,
		)
	}
}

// IDによるユーザー取得テスト
func TestUserRepository_FindByID(t *testing.T) {
	pool, repo := setupTestRepository(t)

	username := uniqueUsername()

	createdUser := &model.User{
		Username:    username,
		DisplayName: "Test User",
		Bio:         "Hello SkyShare",
		AvatarKey:   "avatars/test.png",
	}

	err := repo.Create(context.Background(), createdUser)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(
			context.Background(),
			"DELETE FROM users WHERE id = $1",
			createdUser.ID,
		)
	})

	foundUser, err := repo.FindByID(
		context.Background(),
		createdUser.ID,
	)

	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	if foundUser.ID != createdUser.ID {
		t.Errorf(
			"ID = %q, want %q",
			foundUser.ID,
			createdUser.ID,
		)
	}

	if foundUser.Username != username {
		t.Errorf(
			"Username = %q, want %q",
			foundUser.Username,
			username,
		)
	}

	if foundUser.DisplayName != createdUser.DisplayName {
		t.Errorf(
			"DisplayName = %q, want %q",
			foundUser.DisplayName,
			createdUser.DisplayName,
		)
	}

	if foundUser.Bio != createdUser.Bio {
		t.Errorf(
			"Bio = %q, want %q",
			foundUser.Bio,
			createdUser.Bio,
		)
	}

	if foundUser.AvatarKey != createdUser.AvatarKey {
		t.Errorf(
			"AvatarKey = %q, want %q",
			foundUser.AvatarKey,
			createdUser.AvatarKey,
		)
	}
}

// 存在しないユーザーの取得テスト
func TestUserRepository_FindByIDNotFound(t *testing.T) {
	_, repo := setupTestRepository(t)

	id := uuid.NewString()

	user, err := repo.FindByID(context.Background(), id)

	if user != nil {
		t.Errorf("expected nil user, got %+v", user)
	}

	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf(
			"expected ErrUserNotFound, got %v",
			err,
		)
	}
}

// NULL値の読み込みテスト
func TestUserRepository_FindByIDNullValues(t *testing.T) {
	pool, repo := setupTestRepository(t)

	username := uniqueUsername()

	var id string

	err := pool.QueryRow(
		context.Background(),
		`
		INSERT INTO users (
			username,
			display_name,
			bio,
			avatar_key
		)
		VALUES ($1, $2, NULL, NULL)
		RETURNING id::text
		`,
		username,
		"Null Test User",
	).Scan(&id)

	if err != nil {
		t.Fatalf("failed to insert test user: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(
			context.Background(),
			"DELETE FROM users WHERE id = $1",
			id,
		)
	})

	user, err := repo.FindByID(context.Background(), id)
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	if user.Bio != "" {
		t.Errorf("Bio = %q, want empty string", user.Bio)
	}

	if user.AvatarKey != "" {
		t.Errorf("AvatarKey = %q, want empty string", user.AvatarKey)
	}
}

// テストDBへの接続を確認する補助テスト
func TestUserRepository_TestDatabaseConnection(t *testing.T) {
	pool, _ := setupTestRepository(t)

	var databaseName string

	err := pool.QueryRow(
		context.Background(),
		"SELECT current_database()",
	).Scan(&databaseName)

	if err != nil {
		t.Fatalf("failed to get database name: %v", err)
	}

	if databaseName != "skyshare_test" {
		t.Errorf(
			"connected database = %q, want skyshare_test",
			databaseName,
		)
	}

	fmt.Printf("Connected to test database: %s\n", databaseName)
}

// pgx.ErrNoRowsがRepository内で正しく変換されることを確認する
func TestUserRepository_FindByIDReturnsWrappedError(t *testing.T) {
	_, repo := setupTestRepository(t)

	_, err := repo.FindByID(
		context.Background(),
		uuid.NewString(),
	)

	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("expected wrapped ErrUserNotFound, got %v", err)
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("expected wrapped pgx.ErrNoRows, got %v", err)
	}
}
