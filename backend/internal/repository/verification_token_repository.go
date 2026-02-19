package repository

import (
	"context"
	"fmt"

	"perizinan-backend/internal/database"
	"perizinan-backend/internal/entity"

	"github.com/jackc/pgx/v5"
)

type VerificationTokenRepository struct {
	db *database.DB
}

func NewVerificationTokenRepository(db *database.DB) *VerificationTokenRepository {
	return &VerificationTokenRepository{db: db}
}

// Create creates a new verification token
func (r *VerificationTokenRepository) Create(ctx context.Context, token *entity.VerificationToken) error {
	query := `
		INSERT INTO verification_tokens (user_id, token, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	err := r.db.Pool.QueryRow(ctx, query,
		token.UserID,
		token.Token,
		token.ExpiresAt,
	).Scan(&token.ID, &token.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create verification token: %w", err)
	}

	return nil
}

// FindByToken finds a verification token by token string
func (r *VerificationTokenRepository) FindByToken(ctx context.Context, token string) (*entity.VerificationToken, error) {
	query := `
		SELECT id, user_id, token, expires_at, created_at
		FROM verification_tokens
		WHERE token = $1
	`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	var verificationToken entity.VerificationToken
	err := r.db.Pool.QueryRow(ctx, query, token).Scan(
		&verificationToken.ID,
		&verificationToken.UserID,
		&verificationToken.Token,
		&verificationToken.ExpiresAt,
		&verificationToken.CreatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("verification token not found")
		}
		return nil, fmt.Errorf("failed to find verification token: %w", err)
	}

	return &verificationToken, nil
}

// DeleteByToken deletes a verification token by token string
func (r *VerificationTokenRepository) DeleteByToken(ctx context.Context, token string) error {
	query := `DELETE FROM verification_tokens WHERE token = $1`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, query, token)
	if err != nil {
		return fmt.Errorf("failed to delete verification token: %w", err)
	}

	return nil
}

// DeleteByUserID deletes all verification tokens for a user
func (r *VerificationTokenRepository) DeleteByUserID(ctx context.Context, userID int64) error {
	query := `DELETE FROM verification_tokens WHERE user_id = $1`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete verification tokens for user: %w", err)
	}

	return nil
}
