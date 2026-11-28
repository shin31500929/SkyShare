package repository

import (
	"context"
	"errors"
	"fmt" //エラーのラップ
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"         //PostgreSQLの操作・トランザクション
	"github.com/jackc/pgx/v5/pgtype"  //PostgreSQLの方の取り扱い
	"github.com/jackc/pgx/v5/pgxpool" //DB接続プール

	"skyshare/internal/domain" //アプリケーション固有のエラー定義
)

type RefreshTokenRepository struct {
	db *pgxpool.Pool
}

// Repositoryを生成するコンストラクタ
func NewRefreshTokenRepository(db *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

// 新しいRefreshTokenの情報をDBに保持
func (r *RefreshTokenRepository) Create(
	ctx context.Context,
	id string,
	userID string,
	familyID string,
	tokenHash []byte,
	expiresAt time.Time,
) error {
	query := `
		INSERT INTO refresh_tokens (
			id,
			user_id,
			family_id,
			token_hash,
			expires_at
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		id,
		userID,
		familyID,
		tokenHash,
		expiresAt,
	)

	//DBへの保存に失敗した場合、エラーを返す
	if err != nil {
		return fmt.Errorf("failed to create refresh token: %w", err)
	}

	return nil
}

// 古いRefreshTokenを新しいRefreshTokenに交換
func (r *RefreshTokenRepository) Rotate(
	ctx context.Context,
	oldHash []byte,
	newID string,
	newHash []byte,
	newExpiresAt time.Time,
) (string, error) {

	//トランザクションを開始
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to begin transaction: %w", err)
	}
	//トランザクションが終了したら、ロールバックする
	defer tx.Rollback(ctx)

	var familyID string
	err = tx.QueryRow(ctx, `
		SELECT family_id::text
		FROM refresh_tokens
		WHERE token_hash = $1
	`, oldHash).Scan(&familyID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrRefreshTokenNotFound
	}
	if err != nil {
		return "", fmt.Errorf("failed to find refresh token family: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended($1, 0))
	`, familyID); err != nil {
		return "", fmt.Errorf("failed to lock refresh token family: %w", err)
	}

	var (
		oldID    string //古いトークンのID
		userID   string
		expires  time.Time
		revoked  pgtype.Timestamptz //失効時刻
	)

	err = tx.QueryRow(ctx, `
		SELECT family_id::text
		FROM refresh_tokens
		WHERE token_hash = $1
	`, oldHash).Scan(&familyID)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrRefreshTokenNotFound
	}

	if err != nil {
		return "", fmt.Errorf("failed to find refresh token family: %w", err)
	}

	if err := lockRefreshTokenFamily(ctx, tx, familyID); err != nil {
		return "", err
	}

	query := `
		SELECT
			id::text,
			user_id::text,
			family_id::text,
			expires_at,
			revoked_at
		FROM refresh_tokens
		WHERE token_hash = $1
		FOR UPDATE
	`

	//検索結果から1行を取得するためのメソッド
	err = tx.QueryRow(ctx, query, oldHash).Scan(
		&oldID,
		&userID,
		&familyID,
		&expires,
		&revoked,
	)

	//DBに該当するRefeshTokenが0件だった場合、エラーを返す
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrRefreshTokenNotFound
	}

	//その他のエラー
	if err != nil {
		return "", fmt.Errorf("failed to find refresh token: %w", err)
	}

	//RefreshTokenの再利用検知
	//失効済みか確認（true：失効済み, False：有効）
	if revoked.Valid {

		//Family全体を失効
		if err := revokeTokenFamily(ctx, tx, familyID); err != nil {
			return "", err
		}

		//Family全体を失効させる変更をDBに確定させるため、トランザクションをコミットする
		if err := tx.Commit(ctx); err != nil {
			return "", fmt.Errorf("failed to commit token reuse revocation: %w", err)
		}

		//RefreshTokenが再利用されたことを呼び出し元に知らせる
		return "", domain.ErrRefreshTokenReuse
	}

	//RefreshTokenの有効期限を確認

	//有効期限が切れていた場合
	if !expires.After(time.Now()) {

		//Family全体を失効させる
		if err := revokeTokenFamily(ctx, tx, familyID); err != nil {
			return "", err
		}

		if err := tx.Commit(ctx); err != nil {
			return "", fmt.Errorf("failed to commit token expiration: %w", err)
		}

		return "", domain.ErrRefreshTokenExpired
	}

	//有効期限が切れていなかった場合

	//UUIDを検証
	newTokenID, err := uuid.Parse(newID) //uuid.Parse()は文字列をUUID型に変換
	if err != nil {
		return "", fmt.Errorf("invalid new token ID: %w", err)
	}

	//新しいRefreshTokenをDBに登録
	_, err = tx.Exec(ctx, `
		INSERT INTO refresh_tokens (
			id,
			user_id,
			family_id,
			token_hash,
			expires_at
		)
		VALUES ($1, $2, $3, $4, $5)
	`,
		newTokenID,
		userID,
		familyID,
		newHash,
		newExpiresAt,
	)
	if err != nil {
		return "", fmt.Errorf("failed to insert replacement token: %w", err)
	}

	//古いRefreshTokenを失効させる
	tag, err := tx.Exec(ctx, `
		UPDATE refresh_tokens
		SET
			revoked_at = CURRENT_TIMESTAMP,
			replaced_by_token_id = $1
		WHERE id = $2
		  AND revoked_at IS NULL
	`,
		newTokenID,
		oldID,
	)
	if err != nil {
		return "", fmt.Errorf("failed to revoke old token: %w", err)
	}

	//SQLによって更新された行数を返す：期待は1行
	if tag.RowsAffected() != 1 {
		return "", errors.New("refresh token rotation conflict")
	}

	//トランザクションをコミットする
	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("failed to commit token rotation: %w", err)
	}

	return userID, nil
}

func lockRefreshTokenFamily(ctx context.Context, tx pgx.Tx, familyID string) error {
	var lockResult bool
	if err := tx.QueryRow(
		ctx,
		`SELECT pg_advisory_xact_lock(hashtext($1)) IS NULL`,
		familyID,
	).Scan(&lockResult); err != nil {
		return fmt.Errorf("failed to lock refresh token family: %w", err)
	}
	return nil
}

// 指定したFamilyい属するRepositoryTokenをすべて失効させる
func revokeTokenFamily(
	ctx context.Context,
	tx pgx.Tx,
	familyID string,
) error {
	_, err := tx.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = COALESCE(revoked_at, CURRENT_TIMESTAMP)
		WHERE family_id = $1
	`, familyID)

	if err != nil {
		return fmt.Errorf("failed to revoke token family: %w", err)
	}

	return nil
}

// ログアウト時に呼び出される
func (r *RefreshTokenRepository) Revoke(
	ctx context.Context,
	tokenHash []byte,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin revocation transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var familyID string
	err = tx.QueryRow(ctx, `
		SELECT family_id::text
		FROM refresh_tokens
		WHERE token_hash = $1
	`, tokenHash).Scan(&familyID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to find refresh token family: %w", err)
	}
	if err := lockRefreshTokenFamily(ctx, tx, familyID); err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = COALESCE(revoked_at, CURRENT_TIMESTAMP)
		WHERE family_id = $1
	`, familyID)

	//DBの更新に失敗した場合、エラーを返す
	if err != nil {
		return fmt.Errorf("failed to revoke refresh token: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit refresh token revocation: %w", err)
	}
	return nil
}
