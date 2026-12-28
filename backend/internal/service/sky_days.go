package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/google/uuid"

	"skyshare/internal/model"
	"skyshare/internal/skycolor"
)

const (
	skyColorTimeout = 5 * time.Second
	maxSkyDays      = 62
)

// 大きな写真を同時にいくつも展開してメモリを使い切らないようにする
var skyColorSlots = make(chan struct{}, 2)

// extractSkyColor は写真から空の色を取り出す。失敗しても投稿はできるように、空文字を返す
func (s *PostService) extractSkyColor(ctx context.Context, imageKey string) string {
	ctx, cancel := context.WithTimeout(ctx, skyColorTimeout)
	defer cancel()

	result := make(chan string, 1)
	go func() {
		color, err := s.readSkyColor(ctx, imageKey)
		if err != nil {
			log.Printf("could not get the sky color of a new post: %v", err)
		}
		result <- color
	}()
	select {
	case color := <-result:
		return color
	case <-ctx.Done(): // 展開は途中で止められないので、待たずに投稿を続ける
		return ""
	}
}

func (s *PostService) readSkyColor(ctx context.Context, imageKey string) (color string, err error) {
	defer func() {
		// 壊れた画像でサーバーごと止まらないようにする
		if r := recover(); r != nil {
			color, err = "", fmt.Errorf("image decoder panicked: %v", r)
		}
	}()
	select {
	case skyColorSlots <- struct{}{}:
		defer func() { <-skyColorSlots }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	data, err := s.storage.Read(ctx, imageKey, MaxImageBytes)
	if err != nil {
		return "", err
	}
	return skycolor.Extract(data)
}

// ListSkyDays は、ユーザーの from〜to（YYYY-MM-DD）の空を、枠ごとに1件ずつ日付順に返す
func (s *PostService) ListSkyDays(ctx context.Context, userID, from, to string) ([]PostView, error) {
	if _, err := uuid.Parse(userID); err != nil {
		return nil, fmt.Errorf("%w: invalid user ID", ErrInvalidInput)
	}
	start, err1 := time.Parse(time.DateOnly, from)
	end, err2 := time.Parse(time.DateOnly, to)
	if errors.Join(err1, err2) != nil {
		return nil, fmt.Errorf("%w: from and to must be YYYY-MM-DD", ErrInvalidInput)
	}
	if end.Before(start) || end.Sub(start) >= maxSkyDays*24*time.Hour {
		return nil, fmt.Errorf("%w: the range must be 1 to %d days", ErrInvalidInput, maxSkyDays)
	}
	posts, err := s.postRepo.ListSkyDays(ctx, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("could not list sky days: %w", err)
	}
	views := make([]PostView, 0, len(posts))
	for _, post := range posts {
		view, err := s.toView(ctx, post)
		if err != nil {
			return nil, err
		}
		views = append(views, *view)
	}
	return views, nil
}

// SetReaction はリアクションを付ける（on=false なら外す）。その投稿の最新の数を返す
func (s *PostService) SetReaction(ctx context.Context, userID, postID, kind string, on bool) ([]model.ReactionSummary, error) {
	if _, err := uuid.Parse(postID); err != nil {
		return nil, fmt.Errorf("%w: invalid post ID", ErrInvalidInput)
	}
	if !slices.Contains(model.ReactionKinds, kind) {
		return nil, fmt.Errorf("%w: unknown reaction", ErrInvalidInput)
	}
	if err := s.postRepo.SetReaction(ctx, postID, userID, kind, on); err != nil {
		return nil, fmt.Errorf("could not save reaction: %w", err)
	}
	found, err := s.ListReactions(ctx, userID, []string{postID})
	if err != nil {
		return nil, err
	}
	return found[postID], nil
}

// ListReactions は投稿ごとのリアクションの数を返す
func (s *PostService) ListReactions(ctx context.Context, viewerID string, postIDs []string) (map[string][]model.ReactionSummary, error) {
	if len(postIDs) == 0 {
		return nil, nil
	}
	found, err := s.postRepo.ListReactions(ctx, postIDs, viewerID)
	if err != nil {
		return nil, fmt.Errorf("could not list reactions: %w", err)
	}
	return found, nil
}
