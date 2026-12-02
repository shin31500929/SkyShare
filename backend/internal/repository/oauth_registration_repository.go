package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn" //PostgreSQLのエラー情報
	"github.com/jackc/pgx/v5/pgtype" //PostgreSQLのデータ型の取り扱い
	"github.com/jackc/pgx/v5/pgxpool"

	"skyshare/internal/domain"
	"skyshare/internal/model"
)

type OAuthRegistrationRepository struct {
	db *pgxpool.Pool
}

// Repositoryを生成する関数
func NewOAuthRegistrationRepository(db *pgxpool.Pool) *OAuthRegistrationRepository {
	return &OAuthRegistrationRepository{db: db}
}

// Create stores a new OAuth registration session.
func (r *OAuthRegistrationRepository) Create(
	ctx context.Context,
	session *model.OAuthRegistrationSession,
) error {
	if session == nil {
		return errors.New("OAuth registration session is required")
	}

	//Tokenの長さを検証
	if len(session.TokenHash) != 32 {
		return errors.New("OAuth registration token hash must be 32 bytes")
	}

	query := `
		INSERT INTO oauth_registration_sessions (
			token_hash,
			provider,
			provider_user_id,
			email,
			expires_at
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		session.TokenHash,
		session.Provider,
		session.ProviderUserID,
		nullableString(session.Email), //空文字をSQLのNULLに変換するためのヘルパー関数
		session.ExpiresAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert OAuth registration session: %w", err)
	}

	return nil
}

// 登録セッションを検証した上でユーザー登録を完了する
func (r *OAuthRegistrationRepository) CompleteRegistration(
	ctx context.Context,
	tokenHash []byte,
	username string,
) (*model.User, error) {

	//ハッシュ値の長さを確認
	if len(tokenHash) != 32 {
		return nil, errors.New("OAuth registration token hash must be 32 bytes")
	}

	//トランザクション
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var (
		sessionID      string
		provider       string
		providerUserID string
		email          pgtype.Text
		expiresAt      pgtype.Timestamptz
		consumedAt     pgtype.Timestamptz
	)

	err = tx.QueryRow(ctx, `
		SELECT
			id::text,
			provider,
			provider_user_id,
			email,
			expires_at,
			consumed_at
		FROM oauth_registration_sessions
		WHERE token_hash = $1
		FOR UPDATE
	`, tokenHash).Scan(
		&sessionID,
		&provider,
		&providerUserID,
		&email,
		&expiresAt,
		&consumedAt,
	)

	//レコードが存在しない場合
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrOAuthRegistrationSessionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find OAuth registration session: %w", err)
	}

	//使用済みか確認する
	if consumedAt.Valid {
		return nil, domain.ErrOAuthRegistrationSessionConsumed
	}

	//有効期限の確認
	if !expiresAt.Valid {
		return nil, errors.New("OAuth registration session has no expiration")
	}

	//SQL処理
	var expired bool
	err = tx.QueryRow(ctx, `
		SELECT $1 <= clock_timestamp()
	`, expiresAt.Time).Scan(&expired)
	if err != nil {
		return nil, fmt.Errorf("failed to check registration session expiration: %w", err)
	}

	//有効期限が切れていた場合エラーを返す
	if expired {
		return nil, domain.ErrOAuthRegistrationSessionExpired
	}

	//ユーザー情報を格納する構造体を生成
	user := &model.User{
		Username:    username,
		DisplayName: username,
	}

	//usersテーブルにユーザーを登録
	err = tx.QueryRow(ctx, `
		INSERT INTO users (
			username,
			display_name,
			bio,
			avatar_key
		)
		VALUES ($1, $2, '', '')
		RETURNING
			id::text,
			created_at,
			updated_at
	`, user.Username, user.DisplayName).Scan(
		&user.ID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	//PostgreSQLのエラー判定
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" &&
				pgErr.ConstraintName == "idx_users_username_lower" {
				return nil, fmt.Errorf("%w: %w", domain.ErrUsernameAlreadyExists, err)
			}
		}

		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	//auth_identitiesへのOAuthアカウント登録
	var identityEmail interface{}
	if email.Valid {
		identityEmail = email.String
	}

	//OAuthアカウントの登録
	_, err = tx.Exec(ctx, `
		INSERT INTO auth_identities (
			user_id,
			provider,
			provider_user_id,
			email
		)
		VALUES ($1, $2, $3, $4)
	`, user.ID, provider, providerUserID, identityEmail)

	//OAuthアカウントの重複チェック
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" { //23505：unique_violation
				switch pgErr.ConstraintName {
				case "auth_identities_provider_user_unique",
					"auth_identities_user_provider_unique":
					return nil, fmt.Errorf("%w: %w", domain.ErrOAuthIdentityAlreadyExists, err)
				}
			}
		}

		return nil, fmt.Errorf("failed to create OAuth identity: %w", err)
	}

	//登録セッションを使用済みにする
	tag, err := tx.Exec(ctx, `
		UPDATE oauth_registration_sessions
		SET consumed_at = clock_timestamp()
		WHERE id = $1
		  AND consumed_at IS NULL
	`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to consume OAuth registration session: %w", err)
	}

	//SQLによって影響を受けた行数を返す
	if tag.RowsAffected() != 1 {
		return nil, errors.New("OAuth registration session consumption conflict")
	}

	//トランザクションの確定
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit OAuth registration: %w", err)
	}

	return user, nil
}
