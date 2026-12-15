package repository

import (
	"context"
	"errors"
	"fmt"

	/*
		pgx:PostgreSQL関連の機能・エラー
		pgconn:PostgreSQLから返されるエラー情報
		pgxpool:PostgreSQLのコネクションプール
		model:User構造体を利用する
	*/
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"skyshare/internal/domain"
	"skyshare/internal/model"
)

// UserRepositoryの構造体
type UserRepository struct {
	db *pgxpool.Pool //プール保持のフィールド
}

// NewUserRepository
func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

// ユーザーを作成
func (r *UserRepository) Create(
	ctx context.Context,
	user *model.User,
) error {
	query := `
		INSERT INTO users (
			username,
			display_name,
			bio,
			avatar_key
		)
		VALUES ($1, $2, $3, $4)
		RETURNING
			id::text,
			created_at,
			updated_at
	`

	//SQLを実行して1行分の結果を取得するメソッド
	err := r.db.QueryRow(
		ctx,   //処理の制御情報
		query, //実行するSQL
		user.Username,
		user.DisplayName,
		nullableString(user.Bio),
		user.AvatarKey,
	).Scan(
		&user.ID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" && //一意性制約違反
				pgErr.ConstraintName == "idx_users_username_lower" { //違反した制約の名前を確認
				return fmt.Errorf("%w: %w", domain.ErrUsernameAlreadyExists, err)
			}
		}

		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

// IDからユーザーを取得
func (r *UserRepository) FindByID(
	ctx context.Context,
	id string,
) (*model.User, error) {
	query := `
		SELECT
			id::text,
			username,
			display_name,
			COALESCE(bio, ''),
			COALESCE(avatar_key, ''),
			created_at,
			updated_at
		FROM users
		WHERE id = $1
	`

	//dbから取得した情報を格納するためのUser構造体を作成
	user := &model.User{}

	//取得したデータをUser構造体に格納
	err := r.db.QueryRow(
		ctx,
		query,
		id,
	).Scan(
		&user.ID,
		&user.Username,
		&user.DisplayName,
		&user.Bio,
		&user.AvatarKey,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	//エラー処理
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			//pgx.ErrNoRowsは検索結果が0件だったことを表すエラー
			return nil, fmt.Errorf("%w: %w", domain.ErrUserNotFound, err)
		}

		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	//成功した際、User構造体を返す
	return user, nil
}

// 空文字の場合はNULLを返す
func nullableString(value string) interface{} {
	if value == "" {
		return nil
	}

	return value
}

// プロフィール（ユーザー名・表示名・自己紹介）を更新し、更新後のユーザーを返す
func (r *UserRepository) UpdateProfile(
	ctx context.Context,
	id string,
	username string,
	displayName string,
	bio string,
) (*model.User, error) {
	query := `
		UPDATE users
		SET
			username = $2,
			display_name = $3,
			bio = $4,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING
			id::text,
			username,
			display_name,
			COALESCE(bio, ''),
			COALESCE(avatar_key, ''),
			created_at,
			updated_at
	`

	user := &model.User{}
	err := r.db.QueryRow(
		ctx,
		query,
		id,
		username,
		displayName,
		nullableString(bio),
	).Scan(
		&user.ID,
		&user.Username,
		&user.DisplayName,
		&user.Bio,
		&user.AvatarKey,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: %w", domain.ErrUserNotFound, err)
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "idx_users_username_lower" {
			return nil, fmt.Errorf("%w: %w", domain.ErrUsernameAlreadyExists, err)
		}

		return nil, fmt.Errorf("failed to update user profile: %w", err)
	}

	return user, nil
}
