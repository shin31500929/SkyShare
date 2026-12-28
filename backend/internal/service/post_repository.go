package service

import (
	"context"
	"time"

	"skyshare/internal/model"
	"skyshare/internal/repository"
)

type PostRepository interface {
	Create(ctx context.Context, post *model.Post) error
	FindByID(ctx context.Context, id string) (*model.Post, error)
	List(ctx context.Context, filter repository.PostListFilter) ([]*model.Post, error)
	ListOnMap(ctx context.Context, bounds repository.MapBounds, since time.Time, limit int) ([]*model.Post, error)
	ListSkyDays(ctx context.Context, userID, from, to string) ([]*model.Post, error)
	SetReaction(ctx context.Context, postID, userID, kind string, on bool) error
	ListReactions(ctx context.Context, postIDs []string, viewerID string) (map[string][]model.ReactionSummary, error)
	DeleteOwned(ctx context.Context, id, userID string) (imageKey string, deleted bool, err error)
}
