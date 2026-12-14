package repository

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"skyshare/internal/model"
)

func cleanupIdentityUsers(t *testing.T, ids ...*string) {
	t.Helper()
	pool, _ := setupTestRepository(t)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, id := range ids {
			if *id == "" {
				continue
			}
			if _, err := pool.Exec(ctx, "DELETE FROM users WHERE id = $1", *id); err != nil {
				t.Errorf("failed to clean up user: %v", err)
			}
		}
	})
}

func TestIdentityRepository_FindOrCreateUser(t *testing.T) {
	pool, _ := setupTestRepository(t)
	repo := NewIdentityRepository(pool)
	ctx := context.Background()

	subject := "sub-" + uuid.NewString()
	var userID string
	cleanupIdentityUsers(t, &userID)

	// 初回：ユーザーとIDを作成
	user, created, err := repo.FindOrCreateUser(
		ctx, "google", subject, "first@example.com",
		&model.User{DisplayName: "Sky Lover"},
		func() (string, error) { return uniqueUsername(), nil },
	)
	if err != nil {
		t.Fatalf("FindOrCreateUser failed: %v", err)
	}
	userID = user.ID

	if !created {
		t.Error("expected first login to create a user")
	}
	if user.DisplayName != "Sky Lover" || user.Username == "" || user.CreatedAt.IsZero() {
		t.Errorf("unexpected user: %+v", user)
	}

	// 2回目：同じユーザーを返し、メールアドレスを更新する
	again, created, err := repo.FindOrCreateUser(
		ctx, "google", subject, "second@example.com",
		&model.User{DisplayName: "Ignored"},
		func() (string, error) { return uniqueUsername(), nil },
	)
	if err != nil {
		t.Fatalf("second FindOrCreateUser failed: %v", err)
	}
	if created || again.ID != user.ID || again.DisplayName != "Sky Lover" {
		t.Errorf("expected existing user, got created=%v user=%+v", created, again)
	}

	var email string
	if err := pool.QueryRow(ctx,
		"SELECT email FROM auth_identities WHERE provider = 'google' AND provider_user_id = $1",
		subject,
	).Scan(&email); err != nil {
		t.Fatal(err)
	}
	if email != "second@example.com" {
		t.Errorf("expected email to be updated, got %q", email)
	}
}

func TestIdentityRepository_SameSubjectDifferentProvider(t *testing.T) {
	pool, _ := setupTestRepository(t)
	repo := NewIdentityRepository(pool)
	ctx := context.Background()

	subject := "sub-" + uuid.NewString()
	var googleID, xID string
	cleanupIdentityUsers(t, &googleID, &xID)

	g, _, err := repo.FindOrCreateUser(ctx, "google", subject, "", &model.User{DisplayName: "G"},
		func() (string, error) { return uniqueUsername(), nil })
	if err != nil {
		t.Fatal(err)
	}
	googleID = g.ID

	x, created, err := repo.FindOrCreateUser(ctx, "x", subject, "", &model.User{DisplayName: "X"},
		func() (string, error) { return uniqueUsername(), nil })
	if err != nil {
		t.Fatal(err)
	}
	xID = x.ID

	if !created || g.ID == x.ID {
		t.Error("identities from different providers must not share a user")
	}
}

func TestIdentityRepository_RetriesUsernameCollision(t *testing.T) {
	pool, userRepo := setupTestRepository(t)
	repo := NewIdentityRepository(pool)
	ctx := context.Background()

	taken := &model.User{Username: uniqueUsername(), DisplayName: "Taken"}
	if err := userRepo.Create(ctx, taken); err != nil {
		t.Fatal(err)
	}

	var newID string
	cleanupIdentityUsers(t, &taken.ID, &newID)

	fresh := uniqueUsername()
	calls := 0
	user, _, err := repo.FindOrCreateUser(ctx, "apple", "sub-"+uuid.NewString(), "",
		&model.User{DisplayName: "New"},
		func() (string, error) {
			calls++
			if calls == 1 {
				return taken.Username, nil // 1回目は既存のユーザー名と衝突させる
			}
			return fresh, nil
		},
	)
	if err != nil {
		t.Fatalf("expected retry to succeed: %v", err)
	}
	newID = user.ID

	if user.Username != fresh || calls != 2 {
		t.Errorf("expected username %q after 2 attempts, got %q after %d", fresh, user.Username, calls)
	}
}

func TestIdentityRepository_ConcurrentFirstLogin(t *testing.T) {
	pool, _ := setupTestRepository(t)
	repo := NewIdentityRepository(pool)
	ctx := context.Background()

	subject := "sub-" + uuid.NewString()
	const workers = 5

	ids := make([]string, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			u, _, err := repo.FindOrCreateUser(ctx, "google", subject, "", &model.User{DisplayName: "Race"},
				func() (string, error) { return uniqueUsername(), nil })
			errs[i] = err
			if u != nil {
				ids[i] = u.ID
			}
		}(i)
	}
	wg.Wait()

	first := ids[0]
	cleanupIdentityUsers(t, &first)

	for i := range ids {
		if errs[i] != nil {
			t.Fatalf("worker %d failed: %v", i, errs[i])
		}
		if ids[i] != first {
			t.Fatalf("concurrent logins created different users: %v", ids)
		}
	}
}
