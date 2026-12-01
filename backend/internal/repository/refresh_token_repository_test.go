package repository

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"skyshare/internal/domain"
	"skyshare/internal/model"
)

func TestRefreshTokenRepositoryRotateAndDetectReuse(t *testing.T) {
	pool, userRepo := setupTestRepository(t)
	user := &model.User{Username: uniqueUsername(), DisplayName: "Test User"}
	if err := userRepo.Create(context.Background(), user); err != nil {
		t.Fatalf("create test user: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", user.ID)
	})

	repo := NewRefreshTokenRepository(pool)
	familyID := uuid.NewString()
	oldHash := sha256.Sum256([]byte(uuid.NewString()))
	newHash := sha256.Sum256([]byte(uuid.NewString()))
	if err := repo.Create(context.Background(), uuid.NewString(), user.ID, familyID, oldHash[:], time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("create refresh token: %v", err)
	}

	gotUserID, err := repo.Rotate(context.Background(), oldHash[:], uuid.NewString(), newHash[:], time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("rotate refresh token: %v", err)
	}
	if gotUserID != user.ID {
		t.Fatalf("Rotate() user ID = %q, want %q", gotUserID, user.ID)
	}

	replayHash := sha256.Sum256([]byte(uuid.NewString()))
	_, err = repo.Rotate(context.Background(), oldHash[:], uuid.NewString(), replayHash[:], time.Now().Add(time.Hour))
	if !errors.Is(err, domain.ErrRefreshTokenReuse) {
		t.Fatalf("replay error = %v, want %v", err, domain.ErrRefreshTokenReuse)
	}

	var revokedCount int
	if err := pool.QueryRow(context.Background(), `
		SELECT count(*)
		FROM refresh_tokens
		WHERE family_id = $1 AND revoked_at IS NOT NULL
	`, familyID).Scan(&revokedCount); err != nil {
		t.Fatalf("count revoked tokens: %v", err)
	}
	if revokedCount != 2 {
		t.Fatalf("revoked token count = %d, want 2", revokedCount)
	}
}

func TestRefreshTokenRepositoryRotateExpiredToken(t *testing.T) {
	pool, userRepo := setupTestRepository(t)
	user := &model.User{Username: uniqueUsername(), DisplayName: "Test User"}
	if err := userRepo.Create(context.Background(), user); err != nil {
		t.Fatalf("create test user: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", user.ID)
	})

	repo := NewRefreshTokenRepository(pool)
	tokenID := uuid.NewString()
	familyID := uuid.NewString()
	oldHash := sha256.Sum256([]byte(uuid.NewString()))
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO refresh_tokens (id, user_id, family_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP - INTERVAL '1 minute', CURRENT_TIMESTAMP - INTERVAL '1 hour')
	`, tokenID, user.ID, familyID, oldHash[:]); err != nil {
		t.Fatalf("insert expired refresh token: %v", err)
	}

	newHash := sha256.Sum256([]byte(uuid.NewString()))
	_, err := repo.Rotate(context.Background(), oldHash[:], uuid.NewString(), newHash[:], time.Now().Add(time.Hour))
	if !errors.Is(err, domain.ErrRefreshTokenExpired) {
		t.Fatalf("Rotate() error = %v, want %v", err, domain.ErrRefreshTokenExpired)
	}

	var revoked bool
	if err := pool.QueryRow(context.Background(), "SELECT revoked_at IS NOT NULL FROM refresh_tokens WHERE id = $1", tokenID).Scan(&revoked); err != nil {
		t.Fatalf("read token revocation: %v", err)
	}
	if !revoked {
		t.Fatal("expired token family was not revoked")
	}
}

func TestRefreshTokenRepositoryConcurrentReuseDoesNotDeadlock(t *testing.T) {
	pool, userRepo := setupTestRepository(t)
	user := &model.User{Username: uniqueUsername(), DisplayName: "Test User"}
	if err := userRepo.Create(context.Background(), user); err != nil {
		t.Fatalf("create test user: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", user.ID)
	})

	repo := NewRefreshTokenRepository(pool)
	familyID := uuid.NewString()
	hashes := [2][32]byte{
		sha256.Sum256([]byte(uuid.NewString())),
		sha256.Sum256([]byte(uuid.NewString())),
	}
	for i := range hashes {
		if err := repo.Create(context.Background(), uuid.NewString(), user.ID, familyID, hashes[i][:], time.Now().Add(time.Hour)); err != nil {
			t.Fatalf("create revoked token: %v", err)
		}
	}
	if _, err := pool.Exec(context.Background(), `
		UPDATE refresh_tokens SET revoked_at = CURRENT_TIMESTAMP WHERE family_id = $1
	`, familyID); err != nil {
		t.Fatalf("revoke test tokens: %v", err)
	}

	start := make(chan struct{})
	errs := make(chan error, len(hashes))
	for i := range hashes {
		go func(hash []byte) {
			<-start
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			newHash := sha256.Sum256([]byte(uuid.NewString()))
			_, err := repo.Rotate(ctx, hash, uuid.NewString(), newHash[:], time.Now().Add(time.Hour))
			errs <- err
		}(hashes[i][:])
	}
	close(start)

	for range hashes {
		if err := <-errs; !errors.Is(err, domain.ErrRefreshTokenReuse) {
			t.Errorf("concurrent Rotate() error = %v, want %v", err, domain.ErrRefreshTokenReuse)
		}
	}
}

func TestRefreshTokenRepositoryConcurrentActiveTokenReuse(t *testing.T) {
	pool, userRepo := setupTestRepository(t)

	user := &model.User{
		Username:    uniqueUsername(),
		DisplayName: "Test User",
	}
	if err := userRepo.Create(context.Background(), user); err != nil {
		t.Fatalf("create test user: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(
			context.Background(),
			"DELETE FROM users WHERE id = $1",
			user.ID,
		)
	})

	repo := NewRefreshTokenRepository(pool)
	familyID := uuid.NewString()
	oldHash := sha256.Sum256([]byte(uuid.NewString()))

	// 有効なRefresh Tokenを1つ作成する
	if err := repo.Create(
		context.Background(),
		uuid.NewString(),
		user.ID,
		familyID,
		oldHash[:],
		time.Now().Add(time.Hour),
	); err != nil {
		t.Fatalf("create refresh token: %v", err)
	}

	type rotateResult struct {
		userID string
		err    error
	}

	start := make(chan struct{})
	results := make(chan rotateResult, 2)

	// 同じRefresh Tokenを2つのgoroutineから同時に使用する
	for range 2 {
		go func() {
			<-start

			ctx, cancel := context.WithTimeout(
				context.Background(),
				5*time.Second,
			)
			defer cancel()

			newHash := sha256.Sum256([]byte(uuid.NewString()))

			userID, err := repo.Rotate(
				ctx,
				oldHash[:],
				uuid.NewString(),
				newHash[:],
				time.Now().Add(time.Hour),
			)

			results <- rotateResult{
				userID: userID,
				err:    err,
			}
		}()
	}

	// 2つの処理を同時に開始する
	close(start)

	successCount := 0
	reuseCount := 0

	for range 2 {
		select {
		case result := <-results:
			switch {
			case result.err == nil:
				successCount++
				if result.userID != user.ID {
					t.Errorf(
						"returned user ID = %q, want %q",
						result.userID,
						user.ID,
					)
				}

			case errors.Is(result.err, domain.ErrRefreshTokenReuse):
				reuseCount++

			default:
				t.Errorf("unexpected Rotate() error: %v", result.err)
			}

		case <-time.After(6 * time.Second):
			t.Fatal("concurrent Rotate() timed out")
		}
	}

	if successCount != 1 {
		t.Errorf("success count = %d, want 1", successCount)
	}
	if reuseCount != 1 {
		t.Errorf("reuse count = %d, want 1", reuseCount)
	}

	// 元のトークンと新しいトークンの両方が失効していることを確認
	var totalCount int
	var revokedCount int

	if err := pool.QueryRow(
		context.Background(),
		`
		SELECT
			count(*),
			count(*) FILTER (WHERE revoked_at IS NOT NULL)
		FROM refresh_tokens
		WHERE family_id = $1
		`,
		familyID,
	).Scan(&totalCount, &revokedCount); err != nil {
		t.Fatalf("count token family: %v", err)
	}

	if totalCount != 2 {
		t.Errorf("token count = %d, want 2", totalCount)
	}
	if revokedCount != 2 {
		t.Errorf("revoked token count = %d, want 2", revokedCount)
	}
}

func TestRefreshTokenRepositoryConcurrentRotateAndRevoke(t *testing.T) {
	pool, userRepo := setupTestRepository(t)

	user := &model.User{
		Username:    uniqueUsername(),
		DisplayName: "Test User",
	}
	if err := userRepo.Create(context.Background(), user); err != nil {
		t.Fatalf("create test user: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(
			context.Background(),
			"DELETE FROM users WHERE id = $1",
			user.ID,
		)
	})

	repo := NewRefreshTokenRepository(pool)
	familyID := uuid.NewString()
	oldHash := sha256.Sum256([]byte(uuid.NewString()))

	if err := repo.Create(
		context.Background(),
		uuid.NewString(),
		user.ID,
		familyID,
		oldHash[:],
		time.Now().Add(time.Hour),
	); err != nil {
		t.Fatalf("create refresh token: %v", err)
	}

	type result struct {
		operation string
		err       error
	}

	start := make(chan struct{})
	results := make(chan result, 2)

	// Refreshを実行
	go func() {
		<-start

		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		newHash := sha256.Sum256([]byte(uuid.NewString()))

		_, err := repo.Rotate(
			ctx,
			oldHash[:],
			uuid.NewString(),
			newHash[:],
			time.Now().Add(time.Hour),
		)

		results <- result{
			operation: "rotate",
			err:       err,
		}
	}()

	// Logout（Revoke）を実行
	go func() {
		<-start

		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		err := repo.Revoke(ctx, oldHash[:])

		results <- result{
			operation: "revoke",
			err:       err,
		}
	}()

	// 両方の処理を同時に開始
	close(start)

	for range 2 {
		select {
		case res := <-results:
			switch res.operation {
			case "rotate":
				if res.err != nil &&
					!errors.Is(res.err, domain.ErrRefreshTokenReuse) {
					t.Errorf("Rotate() unexpected error: %v", res.err)
				}

			case "revoke":
				if res.err != nil {
					t.Errorf("Revoke() error: %v", res.err)
				}
			}

		case <-time.After(6 * time.Second):
			t.Fatal("concurrent Rotate and Revoke timed out")
		}
	}

	// Family内に有効なRefresh Tokenが残っていないことを確認
	var totalCount int
	var revokedCount int

	if err := pool.QueryRow(
		context.Background(),
		`
		SELECT
			count(*),
			count(*) FILTER (WHERE revoked_at IS NOT NULL)
		FROM refresh_tokens
		WHERE family_id = $1
		`,
		familyID,
	).Scan(&totalCount, &revokedCount); err != nil {
		t.Fatalf("count token family: %v", err)
	}

	if totalCount < 1 {
		t.Fatal("token family should contain at least one token")
	}

	if totalCount != revokedCount {
		t.Errorf(
			"active token remains: total=%d revoked=%d",
			totalCount,
			revokedCount,
		)
	}
}
