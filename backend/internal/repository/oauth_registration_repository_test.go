package repository

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"skyshare/internal/domain"
	"skyshare/internal/model"
)

// テスト用の登録セッションを作成する
func createTestOAuthSession(
	t *testing.T,
	pool *pgxpool.Pool,
	repo *OAuthRegistrationRepository,
	providerUserID string,
) []byte {
	t.Helper()

	rawToken := uuid.NewString()
	hash := sha256.Sum256([]byte(rawToken))

	session := &model.OAuthRegistrationSession{
		TokenHash:      hash[:],
		Provider:       "google",
		ProviderUserID: providerUserID,
		Email:          "test@example.com",
		ExpiresAt:      time.Now().UTC().Add(10 * time.Minute),
	}

	if err := repo.Create(context.Background(), session); err != nil {
		t.Fatalf("create OAuth registration session: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(
			context.Background(),
			"DELETE FROM oauth_registration_sessions WHERE token_hash = $1",
			hash[:],
		)
	})

	return hash[:]
}

// 登録セッションが正常に保存されることを確認
func TestOAuthRegistrationRepositoryCreate(t *testing.T) {
	pool, _ := setupTestRepository(t)
	repo := NewOAuthRegistrationRepository(pool)

	hash := sha256.Sum256([]byte(uuid.NewString()))

	session := &model.OAuthRegistrationSession{
		TokenHash:      hash[:],
		Provider:       "google",
		ProviderUserID: uuid.NewString(),
		Email:          "test@example.com",
		ExpiresAt:      time.Now().UTC().Add(10 * time.Minute),
	}

	if err := repo.Create(context.Background(), session); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(
			context.Background(),
			"DELETE FROM oauth_registration_sessions WHERE token_hash = $1",
			hash[:],
		)
	})

	var (
		provider       string
		providerUserID string
		email          string
	)

	err := pool.QueryRow(
		context.Background(),
		`
		SELECT provider, provider_user_id, email
		FROM oauth_registration_sessions
		WHERE token_hash = $1
		`,
		hash[:],
	).Scan(&provider, &providerUserID, &email)

	if err != nil {
		t.Fatalf("query registration session: %v", err)
	}

	if provider != "google" {
		t.Errorf("provider = %q, want google", provider)
	}

	if providerUserID != session.ProviderUserID {
		t.Errorf("provider user ID = %q, want %q", providerUserID, session.ProviderUserID)
	}

	if email != session.Email {
		t.Errorf("email = %q, want %q", email, session.Email)
	}
}

// 正常にユーザー登録が完了することを確認
func TestOAuthRegistrationRepositoryCompleteRegistration(t *testing.T) {
	pool, _ := setupTestRepository(t)
	repo := NewOAuthRegistrationRepository(pool)

	providerUserID := uuid.NewString()
	hash := createTestOAuthSession(t, pool, repo, providerUserID)

	user, err := repo.CompleteRegistration(
		context.Background(),
		hash,
		uniqueUsername(),
	)
	if err != nil {
		t.Fatalf("CompleteRegistration() error = %v", err)
	}

	if user == nil {
		t.Fatal("expected user, got nil")
	}

	if user.ID == "" {
		t.Fatal("user ID should not be empty")
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(
			context.Background(),
			"DELETE FROM users WHERE id = $1",
			user.ID,
		)
	})

	if user.Username == "" {
		t.Error("username should not be empty")
	}

	if user.DisplayName != user.Username {
		t.Errorf("display name = %q, want %q", user.DisplayName, user.Username)
	}

	var identityCount int
	err = pool.QueryRow(
		context.Background(),
		`
		SELECT count(*)
		FROM auth_identities
		WHERE user_id = $1
		  AND provider = 'google'
		  AND provider_user_id = $2
		`,
		user.ID,
		providerUserID,
	).Scan(&identityCount)

	if err != nil {
		t.Fatalf("count OAuth identities: %v", err)
	}

	if identityCount != 1 {
		t.Fatalf("identity count = %d, want 1", identityCount)
	}

	var consumed bool
	err = pool.QueryRow(
		context.Background(),
		`
		SELECT consumed_at IS NOT NULL
		FROM oauth_registration_sessions
		WHERE token_hash = $1
		`,
		hash,
	).Scan(&consumed)

	if err != nil {
		t.Fatalf("check registration session: %v", err)
	}

	if !consumed {
		t.Fatal("registration session should be consumed")
	}
}

// 使用済みトークンを再利用できないことを確認
func TestOAuthRegistrationRepositoryRejectConsumedToken(t *testing.T) {
	pool, _ := setupTestRepository(t)
	repo := NewOAuthRegistrationRepository(pool)

	hash := createTestOAuthSession(t, pool, repo, uuid.NewString())

	username := uniqueUsername()

	user, err := repo.CompleteRegistration(
		context.Background(),
		hash,
		username,
	)
	if err != nil {
		t.Fatalf("first registration: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(
			context.Background(),
			"DELETE FROM users WHERE id = $1",
			user.ID,
		)
	})

	_, err = repo.CompleteRegistration(
		context.Background(),
		hash,
		uniqueUsername(),
	)

	if !errors.Is(err, domain.ErrOAuthRegistrationSessionConsumed) {
		t.Fatalf(
			"second registration error = %v, want %v",
			err,
			domain.ErrOAuthRegistrationSessionConsumed,
		)
	}
}

// 有効期限切れのトークンを拒否することを確認
func TestOAuthRegistrationRepositoryRejectExpiredToken(t *testing.T) {
	pool, _ := setupTestRepository(t)
	repo := NewOAuthRegistrationRepository(pool)

	hash := sha256.Sum256([]byte(uuid.NewString()))

	// CHECK (expires_at > created_at) を満たしつつ、
	// すでに有効期限が切れているレコードを作成する。
	_, err := pool.Exec(
		context.Background(),
		`
		INSERT INTO oauth_registration_sessions (
			token_hash,
			provider,
			provider_user_id,
			expires_at,
			created_at
		)
		VALUES (
			$1,
			'google',
			$2,
			CURRENT_TIMESTAMP - INTERVAL '1 minute',
			CURRENT_TIMESTAMP - INTERVAL '2 minutes'
		)
		`,
		hash[:],
		uuid.NewString(),
	)
	if err != nil {
		t.Fatalf("insert expired session: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(
			context.Background(),
			"DELETE FROM oauth_registration_sessions WHERE token_hash = $1",
			hash[:],
		)
	})

	_, err = repo.CompleteRegistration(
		context.Background(),
		hash[:],
		uniqueUsername(),
	)

	if !errors.Is(err, domain.ErrOAuthRegistrationSessionExpired) {
		t.Fatalf(
			"CompleteRegistration() error = %v, want %v",
			err,
			domain.ErrOAuthRegistrationSessionExpired,
		)
	}
}

// ユーザー名が重複した場合にロールバックされることを確認
func TestOAuthRegistrationRepositoryRollbackOnDuplicateUsername(t *testing.T) {
	pool, userRepo := setupTestRepository(t)
	repo := NewOAuthRegistrationRepository(pool)

	username := uniqueUsername()

	existingUser := &model.User{
		Username:    username,
		DisplayName: "Existing User",
	}

	if err := userRepo.Create(context.Background(), existingUser); err != nil {
		t.Fatalf("create existing user: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(
			context.Background(),
			"DELETE FROM users WHERE id = $1",
			existingUser.ID,
		)
	})

	hash := createTestOAuthSession(t, pool, repo, uuid.NewString())

	_, err := repo.CompleteRegistration(
		context.Background(),
		hash,
		username,
	)

	if !errors.Is(err, domain.ErrUsernameAlreadyExists) {
		t.Fatalf(
			"CompleteRegistration() error = %v, want %v",
			err,
			domain.ErrUsernameAlreadyExists,
		)
	}

	// 既存ユーザー以外に同じユーザー名のユーザーが
	// 作成されていないことを確認する。
	var userCount int
	err = pool.QueryRow(
		context.Background(),
		"SELECT count(*) FROM users WHERE username = $1",
		username,
	).Scan(&userCount)

	if err != nil {
		t.Fatalf("count users: %v", err)
	}

	if userCount != 1 {
		t.Fatalf("user count = %d, want 1", userCount)
	}

	// 登録セッションが消費されていないことを確認する。
	var consumed bool
	err = pool.QueryRow(
		context.Background(),
		`
		SELECT consumed_at IS NOT NULL
		FROM oauth_registration_sessions
		WHERE token_hash = $1
		`,
		hash,
	).Scan(&consumed)

	if err != nil {
		t.Fatalf("check registration session: %v", err)
	}

	if consumed {
		t.Fatal("registration session should not be consumed after rollback")
	}
}

// OAuth Identityが重複した場合にロールバックされることを確認
func TestOAuthRegistrationRepositoryRollbackOnDuplicateIdentity(t *testing.T) {
	pool, userRepo := setupTestRepository(t)
	repo := NewOAuthRegistrationRepository(pool)

	providerUserID := uuid.NewString()

	existingUser := &model.User{
		Username:    uniqueUsername(),
		DisplayName: "Existing User",
	}

	if err := userRepo.Create(context.Background(), existingUser); err != nil {
		t.Fatalf("create existing user: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(
			context.Background(),
			"DELETE FROM users WHERE id = $1",
			existingUser.ID,
		)
	})

	_, err := pool.Exec(
		context.Background(),
		`
		INSERT INTO auth_identities (
			user_id,
			provider,
			provider_user_id
		)
		VALUES ($1, 'google', $2)
		`,
		existingUser.ID,
		providerUserID,
	)
	if err != nil {
		t.Fatalf("create existing OAuth identity: %v", err)
	}

	hash := createTestOAuthSession(t, pool, repo, providerUserID)
	newUsername := uniqueUsername()

	_, err = repo.CompleteRegistration(
		context.Background(),
		hash,
		newUsername,
	)

	if !errors.Is(err, domain.ErrOAuthIdentityAlreadyExists) {
		t.Fatalf(
			"CompleteRegistration() error = %v, want %v",
			err,
			domain.ErrOAuthIdentityAlreadyExists,
		)
	}

	// ユーザー作成もロールバックされていることを確認。
	var userCount int
	err = pool.QueryRow(
		context.Background(),
		"SELECT count(*) FROM users WHERE username = $1",
		newUsername,
	).Scan(&userCount)

	if err != nil {
		t.Fatalf("count newly created users: %v", err)
	}

	if userCount != 0 {
		t.Fatalf("new user count = %d, want 0", userCount)
	}

	// 元のOAuth Identityが1件だけ存在することを確認。
	var identityCount int
	err = pool.QueryRow(
		context.Background(),
		`
		SELECT count(*)
		FROM auth_identities
		WHERE provider = 'google'
		  AND provider_user_id = $1
		`,
		providerUserID,
	).Scan(&identityCount)

	if err != nil {
		t.Fatalf("count OAuth identities: %v", err)
	}

	if identityCount != 1 {
		t.Fatalf("identity count = %d, want 1", identityCount)
	}

	// セッションも消費されていないことを確認。
	var consumed bool
	err = pool.QueryRow(
		context.Background(),
		`
		SELECT consumed_at IS NOT NULL
		FROM oauth_registration_sessions
		WHERE token_hash = $1
		`,
		hash,
	).Scan(&consumed)

	if err != nil {
		t.Fatalf("check registration session: %v", err)
	}

	if consumed {
		t.Fatal("registration session should not be consumed after rollback")
	}
}

// 同じ登録トークンを同時に使用しても二重登録されないことを確認
func TestOAuthRegistrationRepositoryConcurrentCompletion(t *testing.T) {
	pool, _ := setupTestRepository(t)
	repo := NewOAuthRegistrationRepository(pool)

	hash := createTestOAuthSession(t, pool, repo, uuid.NewString())

	type result struct {
		user *model.User
		err  error
	}

	start := make(chan struct{})
	results := make(chan result, 2)

	for range 2 {
		go func() {
			<-start

			ctx, cancel := context.WithTimeout(
				context.Background(),
				5*time.Second,
			)
			defer cancel()

			user, err := repo.CompleteRegistration(
				ctx,
				hash,
				uniqueUsername(),
			)

			results <- result{
				user: user,
				err:  err,
			}
		}()
	}

	close(start)

	successCount := 0
	consumedCount := 0

	for range 2 {
		select {
		case got := <-results:
			switch {
			case got.err == nil:
				successCount++

				if got.user == nil {
					t.Error("successful registration returned nil user")
					continue
				}

				t.Cleanup(func() {
					_, _ = pool.Exec(
						context.Background(),
						"DELETE FROM users WHERE id = $1",
						got.user.ID,
					)
				})

			case errors.Is(got.err, domain.ErrOAuthRegistrationSessionConsumed):
				consumedCount++

			default:
				t.Errorf("unexpected registration error: %v", got.err)
			}

		case <-time.After(6 * time.Second):
			t.Fatal("concurrent registration timed out")
		}
	}

	if successCount != 1 {
		t.Errorf("success count = %d, want 1", successCount)
	}

	if consumedCount != 1 {
		t.Errorf("consumed error count = %d, want 1", consumedCount)
	}

	// 登録セッションに紐づくOAuth Identityが1件だけであることを確認。
	var identityCount int
	err := pool.QueryRow(
		context.Background(),
		`
		SELECT count(*)
		FROM auth_identities ai
		JOIN oauth_registration_sessions s
		  ON s.provider = ai.provider
		 AND s.provider_user_id = ai.provider_user_id
		WHERE s.token_hash = $1
		`,
		hash,
	).Scan(&identityCount)

	if err != nil {
		t.Fatalf("count registered identities: %v", err)
	}

	if identityCount != 1 {
		t.Fatalf("identity count = %d, want 1", identityCount)
	}
}

// 未知の登録トークンを拒否することを確認
func TestOAuthRegistrationRepositoryRejectUnknownToken(t *testing.T) {
	pool, _ := setupTestRepository(t)
	repo := NewOAuthRegistrationRepository(pool)

	hash := sha256.Sum256([]byte(fmt.Sprintf("unknown-%s", uuid.NewString())))

	_, err := repo.CompleteRegistration(
		context.Background(),
		hash[:],
		uniqueUsername(),
	)

	if !errors.Is(err, domain.ErrOAuthRegistrationSessionNotFound) {
		t.Fatalf(
			"CompleteRegistration() error = %v, want %v",
			err,
			domain.ErrOAuthRegistrationSessionNotFound,
		)
	}
}
