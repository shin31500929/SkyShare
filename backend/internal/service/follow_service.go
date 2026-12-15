package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"skyshare/internal/model"
	"skyshare/internal/repository"
)

const (
	DefaultFollowsLimit = 30
	MaxFollowsLimit     = 100

	DefaultSearchLimit = 20
	MaxSearchLimit     = 50
	maxSearchQueryLen  = 50
)

type FollowRepository interface {
	Follow(ctx context.Context, followerID, followingID string) (bool, error)
	Unfollow(ctx context.Context, followerID, followingID string) (bool, error)
	GetProfile(ctx context.Context, userID, viewerID string) (*model.UserProfile, error)
	ListFollowers(ctx context.Context, filter repository.FollowListFilter) ([]*model.FollowListItem, error)
	ListFollowing(ctx context.Context, filter repository.FollowListFilter) ([]*model.FollowListItem, error)
	UserExists(ctx context.Context, userID string) (bool, error)
	SearchUsers(ctx context.Context, query, viewerID string, limit int) ([]*model.UserSearchItem, error)
}

// FollowPage はフォロー・フォロワー一覧の1ページ分
type FollowPage struct {
	Users      []*model.FollowListItem
	NextCursor string // 空なら続きなし
}

type FollowService struct {
	repo FollowRepository
}

func NewFollowService(repo FollowRepository) *FollowService {
	return &FollowService{repo: repo}
}

// Follow は viewerID が targetID をフォローし、更新後のプロフィールを返す（フォロー済みでも成功）
func (s *FollowService) Follow(ctx context.Context, viewerID, targetID string) (*model.UserProfile, error) {
	if err := validateFollowPair(viewerID, targetID); err != nil {
		return nil, err
	}
	if _, err := s.repo.Follow(ctx, viewerID, targetID); err != nil {
		return nil, fmt.Errorf("could not follow user: %w", err)
	}
	return s.GetProfile(ctx, viewerID, targetID)
}

// Unfollow はフォローを解除し、更新後のプロフィールを返す（フォローしていなくても成功）
func (s *FollowService) Unfollow(ctx context.Context, viewerID, targetID string) (*model.UserProfile, error) {
	if err := validateFollowPair(viewerID, targetID); err != nil {
		return nil, err
	}
	if _, err := s.repo.Unfollow(ctx, viewerID, targetID); err != nil {
		return nil, fmt.Errorf("could not unfollow user: %w", err)
	}
	return s.GetProfile(ctx, viewerID, targetID)
}

// GetProfile はユーザーのプロフィール（フォロー数・関係つき）を返す
func (s *FollowService) GetProfile(ctx context.Context, viewerID, userID string) (*model.UserProfile, error) {
	if _, err := uuid.Parse(userID); err != nil {
		return nil, fmt.Errorf("%w: invalid user ID", ErrInvalidInput)
	}
	if viewerID != "" {
		if _, err := uuid.Parse(viewerID); err != nil {
			return nil, fmt.Errorf("%w: invalid viewer ID", ErrInvalidInput)
		}
	}
	profile, err := s.repo.GetProfile(ctx, userID, viewerID)
	if err != nil {
		return nil, fmt.Errorf("could not get profile: %w", err)
	}
	return profile, nil
}

// ListFollowers は userID のフォロワーを返す
func (s *FollowService) ListFollowers(ctx context.Context, viewerID, userID, cursor string, limit int) (*FollowPage, error) {
	return s.list(ctx, viewerID, userID, cursor, limit, s.repo.ListFollowers)
}

// ListFollowing は userID がフォローしているユーザーを返す
func (s *FollowService) ListFollowing(ctx context.Context, viewerID, userID, cursor string, limit int) (*FollowPage, error) {
	return s.list(ctx, viewerID, userID, cursor, limit, s.repo.ListFollowing)
}

func (s *FollowService) list(
	ctx context.Context,
	viewerID, userID, cursor string,
	limit int,
	fetch func(context.Context, repository.FollowListFilter) ([]*model.FollowListItem, error),
) (*FollowPage, error) {
	if _, err := uuid.Parse(userID); err != nil {
		return nil, fmt.Errorf("%w: invalid user ID", ErrInvalidInput)
	}
	if viewerID != "" {
		if _, err := uuid.Parse(viewerID); err != nil {
			return nil, fmt.Errorf("%w: invalid viewer ID", ErrInvalidInput)
		}
	}
	if limit <= 0 {
		limit = DefaultFollowsLimit
	}
	if limit > MaxFollowsLimit {
		limit = MaxFollowsLimit
	}

	filter := repository.FollowListFilter{UserID: userID, ViewerID: viewerID, Limit: limit + 1}
	if cursor != "" {
		before, err := decodeFollowCursor(cursor)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid cursor", ErrInvalidInput)
		}
		filter.Before = before
	}

	items, err := fetch(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("could not list follows: %w", err)
	}

	// 一覧が空のとき、ユーザーが存在しないのか0人なのかを区別する
	if len(items) == 0 && cursor == "" {
		exists, err := s.repo.UserExists(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("could not list follows: %w", err)
		}
		if !exists {
			return nil, ErrUserNotFound
		}
	}

	page := &FollowPage{Users: items}
	if len(items) > limit {
		page.Users = items[:limit]
		last := page.Users[limit-1]
		page.NextCursor = encodeFollowCursor(repository.FollowCursor{FollowedAt: last.FollowedAt, UserID: last.User.ID})
	}
	return page, nil
}

func validateFollowPair(viewerID, targetID string) error {
	if _, err := uuid.Parse(viewerID); err != nil {
		return fmt.Errorf("%w: invalid user ID", ErrInvalidInput)
	}
	if _, err := uuid.Parse(targetID); err != nil {
		return fmt.Errorf("%w: invalid user ID", ErrInvalidInput)
	}
	if strings.EqualFold(viewerID, targetID) {
		return ErrCannotFollowSelf
	}
	return nil
}

// カーソルは「フォロー日時|ユーザーID」をURLセーフなBase64にしたもの
func encodeFollowCursor(c repository.FollowCursor) string {
	raw := c.FollowedAt.UTC().Format(time.RFC3339Nano) + "|" + c.UserID
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeFollowCursor(s string) (*repository.FollowCursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	at, id, ok := strings.Cut(string(raw), "|")
	if !ok {
		return nil, errors.New("malformed cursor")
	}
	t, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return nil, err
	}
	if _, err := uuid.Parse(id); err != nil {
		return nil, err
	}
	return &repository.FollowCursor{FollowedAt: t, UserID: id}, nil
}

// SearchUsers はユーザー名・表示名でユーザーを探す。先頭の @ は無視する
func (s *FollowService) SearchUsers(ctx context.Context, viewerID, query string, limit int) ([]*model.UserSearchItem, error) {
	if viewerID != "" {
		if _, err := uuid.Parse(viewerID); err != nil {
			return nil, fmt.Errorf("%w: invalid viewer ID", ErrInvalidInput)
		}
	}
	query = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(query), "@"))
	if query == "" {
		return nil, fmt.Errorf("%w: q is required", ErrInvalidInput)
	}
	if utf8.RuneCountInString(query) > maxSearchQueryLen {
		return nil, fmt.Errorf("%w: q must be %d characters or less", ErrInvalidInput, maxSearchQueryLen)
	}
	if limit <= 0 {
		limit = DefaultSearchLimit
	}
	if limit > MaxSearchLimit {
		limit = MaxSearchLimit
	}

	items, err := s.repo.SearchUsers(ctx, query, viewerID, limit)
	if err != nil {
		return nil, fmt.Errorf("could not search users: %w", err)
	}
	return items, nil
}
