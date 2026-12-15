package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"skyshare/internal/model"
)

type NotificationSettingsRepository interface {
	Find(ctx context.Context, userID string) (model.NotificationSettings, error)
	Save(ctx context.Context, userID string, settings model.NotificationSettings) error
}

// UpdateNotificationSettingsInput は nil の項目を変更しない
type UpdateNotificationSettingsInput struct {
	TimeSlots *bool
}

type NotificationService struct {
	repo NotificationSettingsRepository
}

func NewNotificationService(repo NotificationSettingsRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

func (s *NotificationService) GetSettings(ctx context.Context, userID string) (model.NotificationSettings, error) {
	if _, err := uuid.Parse(userID); err != nil {
		return model.NotificationSettings{}, fmt.Errorf("%w: invalid user ID", ErrInvalidInput)
	}
	return s.repo.Find(ctx, userID)
}

func (s *NotificationService) UpdateSettings(ctx context.Context, userID string, input UpdateNotificationSettingsInput) (model.NotificationSettings, error) {
	settings, err := s.GetSettings(ctx, userID)
	if err != nil {
		return settings, err
	}
	if input.TimeSlots == nil {
		return settings, fmt.Errorf("%w: nothing to update", ErrInvalidInput)
	}
	settings.TimeSlots = *input.TimeSlots
	if err := s.repo.Save(ctx, userID, settings); err != nil {
		return settings, fmt.Errorf("could not save notification settings: %w", err)
	}
	return settings, nil
}
