package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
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
	return scanPushDevices(rows)
}

// ListOsusowakeCandidates は、投稿者と相互フォローで、おすそわけ通知をオンにしている人の端末を返す。
// 同じ枠で2回目以降の投稿なら、続けて届かないように誰も返さない。
func (r *PushDeviceRepository) ListOsusowakeCandidates(ctx context.Context, postID string) ([]*model.OsusowakeCandidate, error) {
	rows, err := r.db.Query(ctx, `
		WITH post AS (
			SELECT p.user_id
			FROM posts p
			WHERE p.id = $1
			  AND NOT EXISTS (
			      SELECT 1 FROM posts e
			      WHERE e.user_id = p.user_id
			        AND e.time_slot = p.time_slot
			        AND e.slot_date = p.slot_date
			        AND (e.created_at, e.id) < (p.created_at, p.id)
			  )
		)
		SELECT d.user_id::text, d.token, d.time_zone, COALESCE(s.quiet_hours, TRUE)
		FROM post
		JOIN follows f ON f.following_id = post.user_id
		JOIN follows back ON back.follower_id = post.user_id AND back.following_id = f.follower_id
		JOIN push_devices d ON d.user_id = f.follower_id
		LEFT JOIN notification_settings s ON s.user_id = f.follower_id
		WHERE COALESCE(s.osusowake, TRUE)
	`, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to list osusowake candidates: %w", err)
	}
	defer rows.Close()

	var found []*model.OsusowakeCandidate
	for rows.Next() {
		c := &model.OsusowakeCandidate{}
		if err := rows.Scan(&c.UserID, &c.Token, &c.TimeZone, &c.QuietHours); err != nil {
			return nil, fmt.Errorf("failed to scan osusowake candidate: %w", err)
		}
		found = append(found, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list osusowake candidates: %w", err)
	}
	return found, nil
}

// ListMemoryDevices は、1年前の空のお知らせをオンにしていて、from〜to（YYYY-MM-DD）に空を投稿した人の端末を返す
func (r *PushDeviceRepository) ListMemoryDevices(ctx context.Context, from, to string) ([]*model.MemoryDevice, error) {
	rows, err := r.db.Query(ctx, `
		SELECT d.user_id::text, d.token, d.time_zone, days.dates
		FROM (
			SELECT user_id, array_agg(DISTINCT to_char(slot_date, 'YYYY-MM-DD')) AS dates
			FROM posts
			WHERE slot_date BETWEEN $1::date AND $2::date
			GROUP BY user_id
		) days
		JOIN push_devices d ON d.user_id = days.user_id
		LEFT JOIN notification_settings s ON s.user_id = d.user_id
		WHERE COALESCE(s.memories, TRUE)
		ORDER BY d.user_id, d.updated_at DESC
	`, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to list memory devices: %w", err)
	}
	defer rows.Close()

	var found []*model.MemoryDevice
	for rows.Next() {
		d := &model.MemoryDevice{}
		if err := rows.Scan(&d.UserID, &d.Token, &d.TimeZone, &d.Dates); err != nil {
			return nil, fmt.Errorf("failed to scan memory device: %w", err)
		}
		found = append(found, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list memory devices: %w", err)
	}
	return found, nil
}

func scanPushDevices(rows pgx.Rows) ([]*model.PushDevice, error) {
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
