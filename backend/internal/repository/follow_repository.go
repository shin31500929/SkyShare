package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"skyshare/internal/domain"
	"skyshare/internal/model"
)

// FollowCursor はフォロー一覧のページング位置（このフォローより古いものを返す）
type FollowCursor struct {
	FollowedAt time.Time
	UserID     string
}

// FollowListFilter はフォロー・フォロワー一覧の取得条件
type FollowListFilter struct {
	UserID   string        // 一覧を見たいユーザー
	ViewerID string        // 見ている人（is_following の判定に使う）
	Before   *FollowCursor // nilなら最新から
	Limit    int
}

type FollowRepository struct {
	db *pgxpool.Pool
}

func NewFollowRepository(db *pgxpool.Pool) *FollowRepository {
	return &FollowRepository{db: db}
}

// Follow は followerID が followingID をフォローする。
// すでにフォロー済みなら何もせず created=false を返す。
func (r *FollowRepository) Follow(ctx context.Context, followerID, followingID string) (created bool, err error) {
	tag, err := r.db.Exec(
		ctx,
		`INSERT INTO follows (follower_id, following_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		followerID,
		followingID,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch {
			case pgErr.Code == "23503": // 外部キー違反（ユーザーが存在しない）
				return false, fmt.Errorf("%w: %w", domain.ErrUserNotFound, err)
			case pgErr.Code == "23514" && pgErr.ConstraintName == "follows_no_self_follow":
				return false, fmt.Errorf("%w: %w", domain.ErrCannotFollowSelf, err)
			}
		}
		return false, fmt.Errorf("failed to follow user: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// Unfollow はフォローを解除する。フォローしていなければ deleted=false を返す。
func (r *FollowRepository) Unfollow(ctx context.Context, followerID, followingID string) (deleted bool, err error) {
	tag, err := r.db.Exec(
		ctx,
		`DELETE FROM follows WHERE follower_id = $1 AND following_id = $2`,
		followerID,
		followingID,
	)
	if err != nil {
		return false, fmt.Errorf("failed to unfollow user: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// GetProfile はユーザー情報とフォロー数、viewerID との関係を返す
func (r *FollowRepository) GetProfile(ctx context.Context, userID, viewerID string) (*model.UserProfile, error) {
	query := `
		SELECT
			u.id::text,
			u.username,
			u.display_name,
			COALESCE(u.bio, ''),
			COALESCE(u.avatar_key, ''),
			u.created_at,
			u.updated_at,
			(SELECT COUNT(*) FROM follows WHERE following_id = u.id),
			(SELECT COUNT(*) FROM follows WHERE follower_id = u.id),
			EXISTS (SELECT 1 FROM follows WHERE follower_id = $2::uuid AND following_id = u.id),
			EXISTS (SELECT 1 FROM follows WHERE follower_id = u.id AND following_id = $2::uuid)
		FROM users u
		WHERE u.id = $1
	`

	profile := &model.UserProfile{}
	err := r.db.QueryRow(ctx, query, userID, nullableUUID(viewerID)).Scan(
		&profile.User.ID,
		&profile.User.Username,
		&profile.User.DisplayName,
		&profile.User.Bio,
		&profile.User.AvatarKey,
		&profile.User.CreatedAt,
		&profile.User.UpdatedAt,
		&profile.FollowerCount,
		&profile.FollowingCount,
		&profile.IsFollowing,
		&profile.IsFollowedBy,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: %w", domain.ErrUserNotFound, err)
		}
		return nil, fmt.Errorf("failed to get profile: %w", err)
	}
	return profile, nil
}

// ListFollowers は userID をフォローしている人を、フォローが新しい順に返す
func (r *FollowRepository) ListFollowers(ctx context.Context, filter FollowListFilter) ([]*model.FollowListItem, error) {
	return r.list(ctx, filter, "following_id", "follower_id")
}

// ListFollowing は userID がフォローしている人を、フォローが新しい順に返す
func (r *FollowRepository) ListFollowing(ctx context.Context, filter FollowListFilter) ([]*model.FollowListItem, error) {
	return r.list(ctx, filter, "follower_id", "following_id")
}

// list は follows を ownerColumn = userID で絞り、otherColumn 側のユーザーを返す
// （列名は呼び出し側の固定値だけを渡すこと）
func (r *FollowRepository) list(ctx context.Context, filter FollowListFilter, ownerColumn, otherColumn string) ([]*model.FollowListItem, error) {
	query := fmt.Sprintf(`
		SELECT
			u.id::text,
			u.username,
			u.display_name,
			COALESCE(u.bio, ''),
			COALESCE(u.avatar_key, ''),
			u.created_at,
			u.updated_at,
			f.created_at,
			EXISTS (SELECT 1 FROM follows v WHERE v.follower_id = $2::uuid AND v.following_id = u.id)
		FROM follows f
		JOIN users u ON u.id = f.%[2]s
		WHERE f.%[1]s = $1
		  AND ($3::timestamptz IS NULL OR (f.created_at, f.%[2]s) < ($3::timestamptz, $4::uuid))
		ORDER BY f.created_at DESC, f.%[2]s DESC
		LIMIT $5
	`, ownerColumn, otherColumn)

	var beforeAt, beforeID any
	if filter.Before != nil {
		beforeAt = filter.Before.FollowedAt
		beforeID = filter.Before.UserID
	}

	rows, err := r.db.Query(ctx, query, filter.UserID, nullableUUID(filter.ViewerID), beforeAt, beforeID, filter.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list follows: %w", err)
	}
	defer rows.Close()

	items := make([]*model.FollowListItem, 0, filter.Limit)
	for rows.Next() {
		item := &model.FollowListItem{}
		if err := rows.Scan(
			&item.User.ID,
			&item.User.Username,
			&item.User.DisplayName,
			&item.User.Bio,
			&item.User.AvatarKey,
			&item.User.CreatedAt,
			&item.User.UpdatedAt,
			&item.FollowedAt,
			&item.IsFollowing,
		); err != nil {
			return nil, fmt.Errorf("failed to scan follow: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list follows: %w", err)
	}
	return items, nil
}

// SearchUsers はユーザー名・表示名に query を含むユーザーを返す（大文字小文字を区別しない）。
// 並び順：ユーザー名が完全一致 → ユーザー名が前方一致 → 表示名が前方一致 → それ以外、同じならフォロワーが多い順
func (r *FollowRepository) SearchUsers(ctx context.Context, query, viewerID string, limit int) ([]*model.UserSearchItem, error) {
	sql := `
		WITH q AS (
			SELECT
				lower($1::text) AS exact,
				lower($2::text) || '%' AS prefix,
				'%' || lower($2::text) || '%' AS contains
		)
		SELECT
			u.id::text,
			u.username,
			u.display_name,
			COALESCE(u.bio, ''),
			COALESCE(u.avatar_key, ''),
			u.created_at,
			u.updated_at,
			EXISTS (SELECT 1 FROM follows WHERE follower_id = $3::uuid AND following_id = u.id),
			EXISTS (SELECT 1 FROM follows WHERE follower_id = u.id AND following_id = $3::uuid)
		FROM users u, q
		WHERE lower(u.username) LIKE q.contains
		   OR lower(u.display_name) LIKE q.contains
		ORDER BY
			CASE
				WHEN lower(u.username) = q.exact THEN 0
				WHEN lower(u.username) LIKE q.prefix THEN 1
				WHEN lower(u.display_name) LIKE q.prefix THEN 2
				ELSE 3
			END,
			(SELECT COUNT(*) FROM follows WHERE following_id = u.id) DESC,
			lower(u.username)
		LIMIT $4
	`

	rows, err := r.db.Query(ctx, sql, query, escapeLike(query), nullableUUID(viewerID), limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search users: %w", err)
	}
	defer rows.Close()

	items := make([]*model.UserSearchItem, 0, limit)
	for rows.Next() {
		item := &model.UserSearchItem{}
		if err := rows.Scan(
			&item.User.ID,
			&item.User.Username,
			&item.User.DisplayName,
			&item.User.Bio,
			&item.User.AvatarKey,
			&item.User.CreatedAt,
			&item.User.UpdatedAt,
			&item.IsFollowing,
			&item.IsFollowedBy,
		); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to search users: %w", err)
	}
	return items, nil
}

// escapeLike は LIKE の特殊文字（% _ \）をそのままの文字として扱えるようにする
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// UserExists はユーザーが存在するか確認する
func (r *FollowRepository) UserExists(ctx context.Context, userID string) (bool, error) {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&exists); err != nil {
		return false, fmt.Errorf("failed to check user: %w", err)
	}
	return exists, nil
}

// 空文字なら NULL として渡す
func nullableUUID(id string) any {
	if id == "" {
		return nil
	}
	return id
}
