package repository

import (
	"context"
	"fmt"

	"perizinan-backend/internal/database"
	"perizinan-backend/internal/entity"

	"github.com/jackc/pgx/v5"
)

type RefreshTokenRepository struct {
	db *database.DB
}

func NewRefreshTokenRepository(db *database.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

// Create creates a new refresh token
func (r *RefreshTokenRepository) Create(ctx context.Context, token *entity.RefreshToken) error {
	query := `
		INSERT INTO refresh_tokens (user_id, token, expires_at)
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
		return fmt.Errorf("failed to create refresh token: %w", err)
	}

	return nil
}

// FindByToken finds a refresh token by token string
func (r *RefreshTokenRepository) FindByToken(ctx context.Context, token string) (*entity.RefreshToken, error) {
	query := `
		SELECT id, user_id, token, expires_at, created_at
		FROM refresh_tokens
		WHERE token = $1
	`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	var refreshToken entity.RefreshToken
	err := r.db.Pool.QueryRow(ctx, query, token).Scan(
		&refreshToken.ID,
		&refreshToken.UserID,
		&refreshToken.Token,
		&refreshToken.ExpiresAt,
		&refreshToken.CreatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("refresh token not found")
		}
		return nil, fmt.Errorf("failed to find refresh token: %w", err)
	}

	return &refreshToken, nil
}

// DeleteByToken deletes a refresh token by token string
func (r *RefreshTokenRepository) DeleteByToken(ctx context.Context, token string) error {
	query := `DELETE FROM refresh_tokens WHERE token = $1`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, query, token)
	if err != nil {
		return fmt.Errorf("failed to delete refresh token: %w", err)
	}

	return nil
}

// DeleteExpired deletes all expired refresh tokens
func (r *RefreshTokenRepository) DeleteExpired(ctx context.Context) error {
	query := `DELETE FROM refresh_tokens WHERE expires_at < NOW()`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to delete expired refresh tokens: %w", err)
	}

	return nil
}

// DeleteAllForUser deletes all refresh tokens for a user
func (r *RefreshTokenRepository) DeleteAllForUser(ctx context.Context, userID int64) error {
	query := `DELETE FROM refresh_tokens WHERE user_id = $1`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete refresh tokens for user: %w", err)
	}

	return nil
}

// IsValid checks if a refresh token is valid (exists and not expired)
func (r *RefreshTokenRepository) IsValid(ctx context.Context, token string) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM refresh_tokens 
			WHERE token = $1 AND expires_at > NOW()
		)
	`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	var isValid bool
	err := r.db.Pool.QueryRow(ctx, query, token).Scan(&isValid)
	if err != nil {
		return false, fmt.Errorf("failed to validate refresh token: %w", err)
	}

	return isValid, nil
}
