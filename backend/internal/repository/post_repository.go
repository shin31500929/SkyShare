package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"skyshare/internal/domain"
	"skyshare/internal/model"
)

// PostCursor はタイムラインのページング位置（この投稿より古いものを返す）
type PostCursor struct {
	CreatedAt time.Time
	ID        string
}

// PostListFilter は一覧取得の条件
type PostListFilter struct {
	UserID string // 空なら全ユーザー
	// FeedOf を指定すると、そのユーザー本人とフォロー中のユーザーの投稿だけにする
	FeedOf string
	Before *PostCursor // nilなら最新から
	Limit  int
}

type PostRepository struct {
	db *pgxpool.Pool
}

func NewPostRepository(db *pgxpool.Pool) *PostRepository {
	return &PostRepository{db: db}
}

// 投稿者情報をJOINして取得するSELECT句
const postSelect = `
	SELECT
		p.id::text,
		p.user_id::text,
		p.image_key,
		COALESCE(p.caption, ''),
		p.captured_at,
		p.latitude,
		p.longitude,
		p.created_at,
		p.updated_at,
		COALESCE(p.time_slot, ''),
		COALESCE(to_char(p.slot_date, 'YYYY-MM-DD'), ''),
		COALESCE(p.time_zone, ''),
		p.sunrise_at,
		p.sunset_at,
		p.weather_code,
		p.temperature_c,
		p.cloud_cover,
		u.username,
		u.display_name,
		COALESCE(u.avatar_key, '')
	FROM posts p
	JOIN users u ON u.id = p.user_id
`

func scanPost(row pgx.Row) (*model.Post, error) {
	post := &model.Post{}
	var weatherCode, cloudCover *int16
	var temperature *float32
	err := row.Scan(
		&post.ID,
		&post.UserID,
		&post.ImageKey,
		&post.Caption,
		&post.CapturedAt,
		&post.Latitude,
		&post.Longitude,
		&post.CreatedAt,
		&post.UpdatedAt,
		&post.TimeSlot,
		&post.SlotDate,
		&post.TimeZone,
		&post.SunriseAt,
		&post.SunsetAt,
		&weatherCode,
		&temperature,
		&cloudCover,
		&post.Author.Username,
		&post.Author.DisplayName,
		&post.Author.AvatarKey,
	)
	if err != nil {
		return nil, err
	}
	post.Author.ID = post.UserID
	if weatherCode != nil && temperature != nil && cloudCover != nil {
		post.Weather = &model.PostWeather{
			Code:         int(*weatherCode),
			TemperatureC: math.Round(float64(*temperature)*10) / 10,
			CloudCover:   int(*cloudCover),
		}
	}
	return post, nil
}

// Create は投稿を保存し、ID・日時・投稿者情報を埋める
func (r *PostRepository) Create(ctx context.Context, post *model.Post) error {
	query := `
		WITH inserted AS (
			INSERT INTO posts (
				user_id, image_key, caption, captured_at, latitude, longitude,
				time_slot, slot_date, time_zone, sunrise_at, sunset_at,
				weather_code, temperature_c, cloud_cover
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8::date, $9, $10, $11, $12, $13, $14)
			RETURNING id, created_at, updated_at, user_id
		)
		SELECT i.id::text, i.created_at, i.updated_at, u.username, u.display_name, COALESCE(u.avatar_key, '')
		FROM inserted i
		JOIN users u ON u.id = i.user_id
	`

	var weatherCode, cloudCover, temperature any
	if post.Weather != nil {
		weatherCode = post.Weather.Code
		temperature = post.Weather.TemperatureC
		cloudCover = post.Weather.CloudCover
	}

	err := r.db.QueryRow(
		ctx,
		query,
		post.UserID,
		post.ImageKey,
		nullableString(post.Caption),
		post.CapturedAt,
		post.Latitude,
		post.Longitude,
		nullableString(post.TimeSlot),
		nullableString(post.SlotDate),
		nullableString(post.TimeZone),
		post.SunriseAt,
		post.SunsetAt,
		weatherCode,
		temperature,
		cloudCover,
	).Scan(
		&post.ID,
		&post.CreatedAt,
		&post.UpdatedAt,
		&post.Author.Username,
		&post.Author.DisplayName,
		&post.Author.AvatarKey,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch {
			case pgErr.Code == "23505" && pgErr.ConstraintName == "idx_posts_image_key":
				return fmt.Errorf("%w: %w", domain.ErrImageKeyAlreadyUsed, err)
			case pgErr.Code == "23503": // 外部キー違反（ユーザーが存在しない）
				return fmt.Errorf("%w: %w", domain.ErrUserNotFound, err)
			}
		}
		return fmt.Errorf("failed to create post: %w", err)
	}
	post.Author.ID = post.UserID
	return nil
}

func (r *PostRepository) FindByID(ctx context.Context, id string) (*model.Post, error) {
	post, err := scanPost(r.db.QueryRow(ctx, postSelect+` WHERE p.id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: %w", domain.ErrPostNotFound, err)
		}
		return nil, fmt.Errorf("failed to find post: %w", err)
	}
	return post, nil
}

// List は新しい順に投稿を返す（created_at, id の降順でキーセットページング）
func (r *PostRepository) List(ctx context.Context, filter PostListFilter) ([]*model.Post, error) {
	query := postSelect + `
		WHERE ($1::uuid IS NULL OR p.user_id = $1::uuid)
		  AND ($2::timestamptz IS NULL OR (p.created_at, p.id) < ($2::timestamptz, $3::uuid))
		  AND ($5::uuid IS NULL
		       OR p.user_id = $5::uuid
		       OR EXISTS (SELECT 1 FROM follows f WHERE f.follower_id = $5::uuid AND f.following_id = p.user_id))
		ORDER BY p.created_at DESC, p.id DESC
		LIMIT $4
	`

	var userID, beforeID any
	var beforeAt any
	if filter.UserID != "" {
		userID = filter.UserID
	}
	if filter.Before != nil {
		beforeAt = filter.Before.CreatedAt
		beforeID = filter.Before.ID
	}

	rows, err := r.db.Query(ctx, query, userID, beforeAt, beforeID, filter.Limit, nullableUUID(filter.FeedOf))
	if err != nil {
		return nil, fmt.Errorf("failed to list posts: %w", err)
	}
	defer rows.Close()

	posts := make([]*model.Post, 0, filter.Limit)
	for rows.Next() {
		post, err := scanPost(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post: %w", err)
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list posts: %w", err)
	}
	return posts, nil
}

// DeleteOwned は本人の投稿だけを削除し、削除した投稿の画像キーを返す。
// 投稿が無ければ ErrPostNotFound、他人の投稿なら deleted=false を返す。
func (r *PostRepository) DeleteOwned(ctx context.Context, id, userID string) (imageKey string, deleted bool, err error) {
	err = r.db.QueryRow(
		ctx,
		`DELETE FROM posts WHERE id = $1 AND user_id = $2 RETURNING image_key`,
		id,
		userID,
	).Scan(&imageKey)
	if err == nil {
		return imageKey, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", false, fmt.Errorf("failed to delete post: %w", err)
	}

	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM posts WHERE id = $1)`, id).Scan(&exists); err != nil {
		return "", false, fmt.Errorf("failed to check post: %w", err)
	}
	if !exists {
		return "", false, domain.ErrPostNotFound
	}
	return "", false, nil
}
