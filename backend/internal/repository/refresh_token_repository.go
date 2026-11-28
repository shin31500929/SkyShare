package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"skyshare/internal/domain"
)

type RefreshTokenRepository struct {
	db *pgxpool.Pool
}

func NewRefreshTokenRepository(db *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

// Create stores a new refresh token hash.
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

	if err != nil {
		return fmt.Errorf("failed to create refresh token: %w", err)
	}

	return nil
}

// Rotate atomically replaces an existing refresh token.
func (r *RefreshTokenRepository) Rotate(
	ctx context.Context,
	oldHash []byte,
	newID string,
	newHash []byte,
	newExpiresAt time.Time,
) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var (
		oldID    string
		userID   string
		familyID string
		expires  time.Time
		revoked  pgtype.Timestamptz
	)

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

	err = tx.QueryRow(ctx, query, oldHash).Scan(
		&oldID,
		&userID,
		&familyID,
		&expires,
		&revoked,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrRefreshTokenNotFound
	}
	if err != nil {
		return "", fmt.Errorf("failed to find refresh token: %w", err)
	}

	// A revoked token was reused.
	// Revoke every token in the same family.
	if revoked.Valid {
		if err := revokeTokenFamily(ctx, tx, familyID); err != nil {
			return "", err
		}

		if err := tx.Commit(ctx); err != nil {
			return "", fmt.Errorf("failed to commit token reuse revocation: %w", err)
		}

		return "", domain.ErrRefreshTokenReuse
	}

	// Expired tokens cannot be rotated.
	if !expires.After(time.Now()) {
		if err := revokeTokenFamily(ctx, tx, familyID); err != nil {
			return "", err
		}

		if err := tx.Commit(ctx); err != nil {
			return "", fmt.Errorf("failed to commit token expiration: %w", err)
		}

		return "", domain.ErrRefreshTokenExpired
	}

	newTokenID, err := uuid.Parse(newID)
	if err != nil {
		return "", fmt.Errorf("invalid new token ID: %w", err)
	}

	// Insert the replacement token first because the old token
	// references it through replaced_by_token_id.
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

	if tag.RowsAffected() != 1 {
		return "", errors.New("refresh token rotation conflict")
	}

	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("failed to commit token rotation: %w", err)
	}

	return userID, nil
}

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

// Revoke revokes every token belonging to the token's family.
func (r *RefreshTokenRepository) Revoke(
	ctx context.Context,
	tokenHash []byte,
) error {
	_, err := r.db.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = COALESCE(revoked_at, CURRENT_TIMESTAMP)
		WHERE family_id = (
			SELECT family_id
			FROM refresh_tokens
			WHERE token_hash = $1
		)
	`, tokenHash)

	if err != nil {
		return fmt.Errorf("failed to revoke refresh token: %w", err)
	}

	return nil
}
