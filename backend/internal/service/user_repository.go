package service

import (
	"context"

	"skyshare/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	FindByID(ctx context.Context, id string) (*model.User, error)
	UpdateProfile(ctx context.Context, id, username, displayName, bio string) (*model.User, error)
}
