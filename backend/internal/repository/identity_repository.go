package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"skyshare/internal/model"
)

// ユーザー名の自動生成が衝突した場合に再試行する回数
const maxUsernameAttempts = 5

// IdentityRepository は外部IDプロバイダーのアカウント（auth_identities）とユーザーの紐づけを扱う
type IdentityRepository struct {
	db *pgxpool.Pool
}

func NewIdentityRepository(db *pgxpool.Pool) *IdentityRepository {
	return &IdentityRepository{db: db}
}

// FindOrCreateUser はプロバイダーのアカウントに紐づくユーザーを返す。
// 紐づくユーザーがいなければ、newUser の内容でユーザーとIDを1つのトランザクションで作成する。
// generateUsername は作成時のユーザー名を返す関数で、衝突した場合は再度呼ばれる。
// 戻り値の bool は新規作成した場合に true。
func (r *IdentityRepository) FindOrCreateUser(
	ctx context.Context,
	provider string,
	providerUserID string,
	email string,
	newUser *model.User,
	generateUsername func() (string, error),
) (*model.User, bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// 同じアカウントでの同時ログインによる二重作成を防ぐ
	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended($1, 0))
	`, "auth_identity:"+provider+":"+providerUserID); err != nil {
		return nil, false, fmt.Errorf("failed to lock identity: %w", err)
	}

	user := &model.User{}
	err = tx.QueryRow(ctx, `
		SELECT
			u.id::text,
			u.username,
			u.display_name,
			COALESCE(u.bio, ''),
			COALESCE(u.avatar_key, ''),
			u.created_at,
			u.updated_at
		FROM auth_identities ai
		JOIN users u ON u.id = ai.user_id
		WHERE ai.provider = $1
		  AND ai.provider_user_id = $2
	`, provider, providerUserID).Scan(
		&user.ID,
		&user.Username,
		&user.DisplayName,
		&user.Bio,
		&user.AvatarKey,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	switch {
	case err == nil:
		// 既存ユーザー：検証済みメールアドレスが変わっていれば更新する
		if email != "" {
			if _, err := tx.Exec(ctx, `
				UPDATE auth_identities
				SET email = $3
				WHERE provider = $1
				  AND provider_user_id = $2
				  AND email IS DISTINCT FROM $3
			`, provider, providerUserID, email); err != nil {
				return nil, false, fmt.Errorf("failed to update identity email: %w", err)
			}
		}

		if err := tx.Commit(ctx); err != nil {
			return nil, false, fmt.Errorf("failed to commit login: %w", err)
		}
		return user, false, nil

	case !errors.Is(err, pgx.ErrNoRows):
		return nil, false, fmt.Errorf("failed to find identity: %w", err)
	}

	// 新規ユーザーを作成
	created := *newUser
	inserted := false

	for attempt := 0; attempt < maxUsernameAttempts; attempt++ {
		username, err := generateUsername()
		if err != nil {
			return nil, false, fmt.Errorf("failed to generate username: %w", err)
		}

		// ユーザー名が衝突した場合は行が返らないので、別の名前で再試行する
		err = tx.QueryRow(ctx, `
			INSERT INTO users (
				username,
				display_name,
				bio,
				avatar_key
			)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT DO NOTHING
			RETURNING
				id::text,
				created_at,
				updated_at
		`,
			username,
			created.DisplayName,
			nullableString(created.Bio),
			nullableString(created.AvatarKey),
		).Scan(&created.ID, &created.CreatedAt, &created.UpdatedAt)

		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, false, fmt.Errorf("failed to create user: %w", err)
		}

		created.Username = username
		inserted = true
		break
	}

	if !inserted {
		return nil, false, errors.New("failed to allocate a unique username")
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO auth_identities (
			user_id,
			provider,
			provider_user_id,
			email
		)
		VALUES ($1, $2, $3, $4)
	`, created.ID, provider, providerUserID, nullableString(email)); err != nil {
		return nil, false, fmt.Errorf("failed to create identity: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("failed to commit signup: %w", err)
	}

	return &created, true, nil
}
