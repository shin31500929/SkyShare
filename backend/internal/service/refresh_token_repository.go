package service

import (
	"context"
	"time"
)

type RefreshTokenRepository interface {
	Create(
		ctx context.Context,
		id string,
		userID string,
		familyID string,
		tokenHash []byte,
		expiresAt time.Time,
	) error

	Rotate(
		ctx context.Context,
		oldHash []byte,
		newID string,
		newHash []byte,
		newExpiresAt time.Time,
	) (string, error)

	Revoke(
		ctx context.Context,
		tokenHash []byte,
	) error
}
