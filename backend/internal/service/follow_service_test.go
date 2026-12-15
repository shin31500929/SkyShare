package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"skyshare/internal/domain"
	"skyshare/internal/model"
	"skyshare/internal/repository"
)

const (
	followViewerID = "11111111-1111-1111-1111-111111111111"
	followTargetID = "22222222-2222-2222-2222-222222222222"
)

type fakeFollowRepo struct {
	searchQuery string
	searchLimit int
	followed    [][2]string
	unfollowed  [][2]string
	listFilter  repository.FollowListFilter
	items       []*model.FollowListItem
	exists      bool
	profileErr  error
}

func (f *fakeFollowRepo) Follow(_ context.Context, a, b string) (bool, error) {
	f.followed = append(f.followed, [2]string{a, b})
	return true, nil
}
func (f *fakeFollowRepo) Unfollow(_ context.Context, a, b string) (bool, error) {
	f.unfollowed = append(f.unfollowed, [2]string{a, b})
	return true, nil
}
func (f *fakeFollowRepo) GetProfile(_ context.Context, userID, _ string) (*model.UserProfile, error) {
	if f.profileErr != nil {
		return nil, f.profileErr
	}
	return &model.UserProfile{User: model.User{ID: userID}, FollowerCount: 1, IsFollowing: true}, nil
}
func (f *fakeFollowRepo) ListFollowers(_ context.Context, filter repository.FollowListFilter) ([]*model.FollowListItem, error) {
	f.listFilter = filter
	if len(f.items) > filter.Limit {
		return f.items[:filter.Limit], nil
	}
	return f.items, nil
}
func (f *fakeFollowRepo) ListFollowing(ctx context.Context, filter repository.FollowListFilter) ([]*model.FollowListItem, error) {
	return f.ListFollowers(ctx, filter)
}
func (f *fakeFollowRepo) UserExists(context.Context, string) (bool, error) { return f.exists, nil }
func (f *fakeFollowRepo) SearchUsers(_ context.Context, query, _ string, limit int) ([]*model.UserSearchItem, error) {
	f.searchQuery, f.searchLimit = query, limit
	return nil, nil
}

func TestFollowService_Follow(t *testing.T) {
	repo := &fakeFollowRepo{}
	svc := NewFollowService(repo)

	profile, err := svc.Follow(context.Background(), followViewerID, followTargetID)
	if err != nil {
		t.Fatal(err)
	}
	if len(repo.followed) != 1 || repo.followed[0] != [2]string{followViewerID, followTargetID} {
		t.Fatalf("unexpected follow call: %v", repo.followed)
	}
	if profile.User.ID != followTargetID || !profile.IsFollowing {
		t.Fatalf("unexpected profile: %+v", profile)
	}

	if _, err := svc.Unfollow(context.Background(), followViewerID, followTargetID); err != nil {
		t.Fatal(err)
	}
	if len(repo.unfollowed) != 1 {
		t.Fatalf("unfollow was not called")
	}
}

func TestFollowService_FollowValidation(t *testing.T) {
	repo := &fakeFollowRepo{}
	svc := NewFollowService(repo)
	ctx := context.Background()

	if _, err := svc.Follow(ctx, followViewerID, followViewerID); !errors.Is(err, ErrCannotFollowSelf) {
		t.Fatalf("self follow: expected ErrCannotFollowSelf, got %v", err)
	}
	// 大文字小文字違いのUUIDでも自分は自分
	if _, err := svc.Follow(ctx, "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", "AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA"); !errors.Is(err, ErrCannotFollowSelf) {
		t.Fatalf("self follow (case): expected ErrCannotFollowSelf, got %v", err)
	}
	if _, err := svc.Follow(ctx, followViewerID, "not-a-uuid"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid target: expected ErrInvalidInput, got %v", err)
	}
	if len(repo.followed) != 0 {
		t.Fatalf("repository must not be called for invalid input")
	}

	repo.profileErr = domain.ErrUserNotFound
	if _, err := svc.GetProfile(ctx, followViewerID, followTargetID); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestFollowService_ListPaging(t *testing.T) {
	base := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	repo := &fakeFollowRepo{exists: true}
	for i := 0; i < 3; i++ {
		repo.items = append(repo.items, &model.FollowListItem{
			User:       model.User{ID: "3333333" + string(rune('0'+i)) + "-3333-3333-3333-333333333333"},
			FollowedAt: base.Add(-time.Duration(i) * time.Minute),
		})
	}
	svc := NewFollowService(repo)
	ctx := context.Background()

	page, err := svc.ListFollowers(ctx, followViewerID, followTargetID, "", 2)
	if err != nil {
		t.Fatal(err)
	}
	if repo.listFilter.Limit != 3 || repo.listFilter.ViewerID != followViewerID || repo.listFilter.UserID != followTargetID {
		t.Fatalf("unexpected filter: %+v", repo.listFilter)
	}
	if len(page.Users) != 2 || page.NextCursor == "" {
		t.Fatalf("unexpected page: %d users, cursor %q", len(page.Users), page.NextCursor)
	}

	if _, err := svc.ListFollowers(ctx, followViewerID, followTargetID, page.NextCursor, 2); err != nil {
		t.Fatal(err)
	}
	if repo.listFilter.Before == nil || !repo.listFilter.Before.FollowedAt.Equal(page.Users[1].FollowedAt) || repo.listFilter.Before.UserID != page.Users[1].User.ID {
		t.Fatalf("cursor was not decoded: %+v", repo.listFilter.Before)
	}

	if _, err := svc.ListFollowers(ctx, followViewerID, followTargetID, "broken!", 2); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for broken cursor, got %v", err)
	}

	// 0人のときはユーザーの存在を確認する
	repo.items = nil
	repo.exists = false
	if _, err := svc.ListFollowing(ctx, followViewerID, followTargetID, "", 0); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
	if repo.listFilter.Limit != DefaultFollowsLimit+1 {
		t.Fatalf("default limit not applied: %d", repo.listFilter.Limit)
	}
}

func TestFollowService_SearchUsers(t *testing.T) {
	viewer := "11111111-1111-1111-1111-111111111111"
	tests := []struct {
		name      string
		query     string
		limit     int
		wantQuery string
		wantLimit int
		wantErr   bool
	}{
		{"trims and drops leading @", "  @Sky_Lover ", 0, "Sky_Lover", DefaultSearchLimit, false},
		{"japanese display name", "そら", 10, "そら", 10, false},
		{"limit is capped", "sky", 500, "sky", MaxSearchLimit, false},
		{"empty", "   ", 0, "", 0, true},
		{"only @", "@", 0, "", 0, true},
		{"too long", strings.Repeat("あ", 51), 0, "", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeFollowRepo{}
			_, err := NewFollowService(repo).SearchUsers(context.Background(), viewer, tt.query, tt.limit)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidInput) {
					t.Fatalf("expected invalid input, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if repo.searchQuery != tt.wantQuery || repo.searchLimit != tt.wantLimit {
				t.Fatalf("got %q/%d, want %q/%d", repo.searchQuery, repo.searchLimit, tt.wantQuery, tt.wantLimit)
			}
		})
	}
}
