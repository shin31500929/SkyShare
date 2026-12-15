package service

import (
	"context"

	"skyshare/internal/model"
	"skyshare/internal/repository"
)

type PostRepository interface {
	Create(ctx context.Context, post *model.Post) error
	FindByID(ctx context.Context, id string) (*model.Post, error)
	List(ctx context.Context, filter repository.PostListFilter) ([]*model.Post, error)
	DeleteOwned(ctx context.Context, id, userID string) (imageKey string, deleted bool, err error)
}
