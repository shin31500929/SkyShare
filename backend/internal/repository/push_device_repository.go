package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"skyshare/internal/domain"
	"skyshare/internal/model"
)

type PushDeviceRepository struct {
	db *pgxpool.Pool
}

func NewPushDeviceRepository(db *pgxpool.Pool) *PushDeviceRepository {
	return &PushDeviceRepository{db: db}
}

// Upsert は端末を登録する。同じトークンが別のユーザーで登録されていたら付け替える（端末でログインし直したとき）
func (r *PushDeviceRepository) Upsert(ctx context.Context, d *model.PushDevice) error {
	err := r.db.QueryRow(ctx, `
		INSERT INTO push_devices (user_id, token, platform, time_zone, latitude, longitude)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (token) DO UPDATE
		SET user_id = EXCLUDED.user_id,
		    platform = EXCLUDED.platform,
		    time_zone = EXCLUDED.time_zone,
		    latitude = EXCLUDED.latitude,
		    longitude = EXCLUDED.longitude,
		    updated_at = CURRENT_TIMESTAMP
		RETURNING id::text
	`, d.UserID, d.Token, d.Platform, d.TimeZone, d.Latitude, d.Longitude).Scan(&d.ID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return fmt.Errorf("%w: %w", domain.ErrUserNotFound, err)
		}
		return fmt.Errorf("failed to save push device: %w", err)
	}
	return nil
}

// DeleteForUser はそのユーザーの端末からトークンを外す（ログアウト時）
func (r *PushDeviceRepository) DeleteForUser(ctx context.Context, userID, token string) error {
	if _, err := r.db.Exec(ctx, `DELETE FROM push_devices WHERE user_id = $1 AND token = $2`, userID, token); err != nil {
		return fmt.Errorf("failed to delete push device: %w", err)
	}
	return nil
}

// DeleteTokens は使えなくなったトークンを消す（アプリが削除されたなど）
func (r *PushDeviceRepository) DeleteTokens(ctx context.Context, tokens []string) error {
	if len(tokens) == 0 {
		return nil
	}
	if _, err := r.db.Exec(ctx, `DELETE FROM push_devices WHERE token = ANY($1)`, tokens); err != nil {
		return fmt.Errorf("failed to delete push tokens: %w", err)
	}
	return nil
}

// ListNotifiable は時間帯の通知をオンにしているユーザーの端末を返す
func (r *PushDeviceRepository) ListNotifiable(ctx context.Context) ([]*model.PushDevice, error) {
	rows, err := r.db.Query(ctx, `
		SELECT d.id::text, d.user_id::text, d.token, d.platform, d.time_zone, d.latitude, d.longitude
		FROM push_devices d
		LEFT JOIN notification_settings s ON s.user_id = d.user_id
		WHERE COALESCE(s.time_slots, TRUE)
		ORDER BY d.user_id, d.updated_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to list push devices: %w", err)
	}
	defer rows.Close()

	var devices []*model.PushDevice
	for rows.Next() {
		d := &model.PushDevice{}
		if err := rows.Scan(&d.ID, &d.UserID, &d.Token, &d.Platform, &d.TimeZone, &d.Latitude, &d.Longitude); err != nil {
			return nil, fmt.Errorf("failed to scan push device: %w", err)
		}
		devices = append(devices, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list push devices: %w", err)
	}
	return devices, nil
}

// MarkDelivered は「この人にこの枠を通知した」と記録する。すでに記録があれば false
// （サーバーが複数台でも、同じ通知を2回送らないようにする）
func (r *PushDeviceRepository) MarkDelivered(ctx context.Context, userID, slot, slotDate string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		INSERT INTO notification_deliveries (user_id, time_slot, slot_date)
		VALUES ($1, $2, $3::date)
		ON CONFLICT DO NOTHING
	`, userID, slot, slotDate)
	if err != nil {
		return false, fmt.Errorf("failed to record notification: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// DeleteDeliveriesBefore は古い送信記録を消す
func (r *PushDeviceRepository) DeleteDeliveriesBefore(ctx context.Context, before time.Time) error {
	if _, err := r.db.Exec(ctx, `DELETE FROM notification_deliveries WHERE sent_at < $1`, before); err != nil {
		return fmt.Errorf("failed to clean up notification deliveries: %w", err)
	}
	return nil
}
