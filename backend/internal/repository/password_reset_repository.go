package repository

import (
	"context"
	"fmt"

	"perizinan-backend/internal/database"
	"perizinan-backend/internal/entity"

	"github.com/jackc/pgx/v5"
)

type PasswordResetRepository struct {
	db *database.DB
}

func NewPasswordResetRepository(db *database.DB) *PasswordResetRepository {
	return &PasswordResetRepository{db: db}
}

// Create creates a new password reset token
func (r *PasswordResetRepository) Create(ctx context.Context, reset *entity.PasswordReset) error {
	query := `
		INSERT INTO password_resets (user_id, token, expires_at, used)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	err := r.db.Pool.QueryRow(ctx, query,
		reset.UserID,
		reset.Token,
		reset.ExpiresAt,
		reset.Used,
	).Scan(&reset.ID, &reset.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create password reset token: %w", err)
	}

	return nil
}

// FindByToken finds a password reset by token string
func (r *PasswordResetRepository) FindByToken(ctx context.Context, token string) (*entity.PasswordReset, error) {
	query := `
		SELECT id, user_id, token, expires_at, used, created_at
		FROM password_resets
		WHERE token = $1
	`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	var passwordReset entity.PasswordReset
	err := r.db.Pool.QueryRow(ctx, query, token).Scan(
		&passwordReset.ID,
		&passwordReset.UserID,
		&passwordReset.Token,
		&passwordReset.ExpiresAt,
		&passwordReset.Used,
		&passwordReset.CreatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("password reset token not found")
		}
		return nil, fmt.Errorf("failed to find password reset token: %w", err)
	}

	return &passwordReset, nil
}

// MarkAsUsed marks a password reset token as used
func (r *PasswordResetRepository) MarkAsUsed(ctx context.Context, token string) error {
	query := `UPDATE password_resets SET used = true WHERE token = $1`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, query, token)
	if err != nil {
		return fmt.Errorf("failed to mark password reset token as used: %w", err)
	}

	return nil
}

// DeleteByUserID deletes all password reset tokens for a user
func (r *PasswordResetRepository) DeleteByUserID(ctx context.Context, userID int64) error {
	query := `DELETE FROM password_resets WHERE user_id = $1`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete password reset tokens for user: %w", err)
	}

	return nil
}

// DeleteExpired deletes all expired password reset tokens
func (r *PasswordResetRepository) DeleteExpired(ctx context.Context) error {
	query := `DELETE FROM password_resets WHERE expires_at < NOW()`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to delete expired password reset tokens: %w", err)
	}

	return nil
}
