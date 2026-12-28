package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"skyshare/internal/domain"
	"skyshare/internal/model"
)

type NotificationSettingsRepository struct {
	db *pgxpool.Pool
}

func NewNotificationSettingsRepository(db *pgxpool.Pool) *NotificationSettingsRepository {
	return &NotificationSettingsRepository{db: db}
}

// Find は通知の設定を返す。まだ保存していなければ既定値（すべてON）
func (r *NotificationSettingsRepository) Find(ctx context.Context, userID string) (model.NotificationSettings, error) {
	settings := model.DefaultNotificationSettings()
	err := r.db.QueryRow(ctx,
		`SELECT time_slots, osusowake, memories, quiet_hours FROM notification_settings WHERE user_id = $1`,
		userID,
	).Scan(&settings.TimeSlots, &settings.Osusowake, &settings.Memories, &settings.QuietHours)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return settings, fmt.Errorf("failed to find notification settings: %w", err)
	}
	return settings, nil
}

// Save は通知の設定を保存する
func (r *NotificationSettingsRepository) Save(ctx context.Context, userID string, settings model.NotificationSettings) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO notification_settings (user_id, time_slots, osusowake, memories, quiet_hours)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE
		SET time_slots = EXCLUDED.time_slots,
		    osusowake = EXCLUDED.osusowake,
		    memories = EXCLUDED.memories,
		    quiet_hours = EXCLUDED.quiet_hours,
		    updated_at = CURRENT_TIMESTAMP
	`, userID, settings.TimeSlots, settings.Osusowake, settings.Memories, settings.QuietHours)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return fmt.Errorf("%w: %w", domain.ErrUserNotFound, err)
		}
		return fmt.Errorf("failed to save notification settings: %w", err)
	}
	return nil
}
