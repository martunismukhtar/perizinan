package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"perizinan-backend/internal/dto"
	"perizinan-backend/internal/entity"
	"perizinan-backend/internal/repository"
	"perizinan-backend/internal/utils"

	"github.com/google/uuid"
)

type AuthService struct {
	userRepo              *repository.UserRepository
	refreshTokenRepo      *repository.RefreshTokenRepository
	verificationTokenRepo *repository.VerificationTokenRepository
	passwordResetRepo     *repository.PasswordResetRepository
	jwtSecret             string
	accessExpiration      time.Duration
	refreshExpiration     time.Duration
}

func NewAuthService(
	userRepo *repository.UserRepository,
	refreshTokenRepo *repository.RefreshTokenRepository,
	verificationTokenRepo *repository.VerificationTokenRepository,
	passwordResetRepo *repository.PasswordResetRepository,
	jwtSecret string,
	accessExpiration time.Duration,
	refreshExpiration time.Duration,
) *AuthService {
	return &AuthService{
		userRepo:              userRepo,
		refreshTokenRepo:      refreshTokenRepo,
		verificationTokenRepo: verificationTokenRepo,
		passwordResetRepo:     passwordResetRepo,
		jwtSecret:             jwtSecret,
		accessExpiration:      accessExpiration,
		refreshExpiration:     refreshExpiration,
	}
}

// Register registers a new user
func (s *AuthService) Register(ctx context.Context, req *dto.RegisterRequest) (*dto.AuthResponse, error) {
	// Check if email already exists
	exists, err := s.userRepo.CheckEmailExists(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check email: %w", err)
	}
	if exists {
		return nil, errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &entity.User{
		Email:      req.Email,
		Password:   hashedPassword,
		FullName:   req.FullName,
		IsVerified: false,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Generate verification token
	verificationToken := uuid.New().String()
	expirationTime := time.Now().Add(24 * time.Hour)

	verificationTokenEntity := &entity.VerificationToken{
		UserID:    user.ID,
		Token:     verificationToken,
		ExpiresAt: expirationTime,
	}

	if err := s.verificationTokenRepo.Create(ctx, verificationTokenEntity); err != nil {
		return nil, fmt.Errorf("failed to create verification token: %w", err)
	}

	// TODO: Send verification email using SMTP mock service

	// Generate tokens
	accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, s.jwtSecret, s.accessExpiration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken := uuid.New().String()
	refreshTokenEntity := &entity.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(s.refreshExpiration),
	}

	if err := s.refreshTokenRepo.Create(ctx, refreshTokenEntity); err != nil {
		return nil, fmt.Errorf("failed to create refresh token: %w", err)
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// Login authenticates a user
func (s *AuthService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.AuthResponse, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid email")
	}

	// Check password
	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("invalid password")
	}

	// Generate access token
	accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, s.jwtSecret, s.accessExpiration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate refresh token
	refreshToken := uuid.New().String()
	refreshTokenEntity := &entity.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(s.refreshExpiration),
	}

	if err := s.refreshTokenRepo.Create(ctx, refreshTokenEntity); err != nil {
		return nil, fmt.Errorf("failed to create refresh token: %w", err)
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// RefreshToken generates a new access token
func (s *AuthService) RefreshToken(ctx context.Context, req *dto.RefreshTokenRequest) (*dto.AuthResponse, error) {
	// Validate refresh token
	valid, err := s.refreshTokenRepo.IsValid(ctx, req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to validate refresh token: %w", err)
	}
	if !valid {
		return nil, errors.New("invalid or expired refresh token")
	}

	// Get refresh token details
	refreshToken, err := s.refreshTokenRepo.FindByToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to find refresh token: %w", err)
	}

	// Get user
	user, err := s.userRepo.FindByID(ctx, refreshToken.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	// Generate new access token
	accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, s.jwtSecret, s.accessExpiration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: req.RefreshToken,
	}, nil
}

// ForgotPassword generates a password reset token
func (s *AuthService) ForgotPassword(ctx context.Context, req *dto.ForgotPasswordRequest) error {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		// Don't reveal if email exists or not
		return nil
	}

	// Delete old password reset tokens for this user
	if err := s.passwordResetRepo.DeleteByUserID(ctx, user.ID); err != nil {
		return fmt.Errorf("failed to delete old password reset tokens: %w", err)
	}

	// Generate new password reset token
	resetToken := uuid.New().String()
	expirationTime := time.Now().Add(1 * time.Hour)

	passwordReset := &entity.PasswordReset{
		UserID:    user.ID,
		Token:     resetToken,
		ExpiresAt: expirationTime,
		Used:      false,
	}

	if err := s.passwordResetRepo.Create(ctx, passwordReset); err != nil {
		return fmt.Errorf("failed to create password reset token: %w", err)
	}

	// TODO: Send password reset email using SMTP mock service

	return nil
}

// ResetPassword resets user password
func (s *AuthService) ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error {
	// Find password reset token
	passwordReset, err := s.passwordResetRepo.FindByToken(ctx, req.Token)
	if err != nil {
		return errors.New("invalid or expired reset token")
	}

	// Check if already used
	if passwordReset.Used {
		return errors.New("reset token already used")
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update user password
	if err := s.userRepo.UpdatePassword(ctx, passwordReset.UserID, hashedPassword); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Mark token as used
	if err := s.passwordResetRepo.MarkAsUsed(ctx, req.Token); err != nil {
		return fmt.Errorf("failed to mark reset token as used: %w", err)
	}

	return nil
}

// VerifyEmail verifies user email
func (s *AuthService) VerifyEmail(ctx context.Context, req *dto.VerifyEmailRequest) error {
	// Find verification token
	verificationToken, err := s.verificationTokenRepo.FindByToken(ctx, req.Token)
	if err != nil {
		return errors.New("invalid or expired verification token")
	}

	// Update user verification status
	if err := s.userRepo.UpdateVerification(ctx, verificationToken.UserID, true); err != nil {
		return fmt.Errorf("failed to update verification status: %w", err)
	}

	// Delete verification token
	if err := s.verificationTokenRepo.DeleteByToken(ctx, req.Token); err != nil {
		return fmt.Errorf("failed to delete verification token: %w", err)
	}

	return nil
}

// GetMe returns current user info
func (s *AuthService) GetMe(ctx context.Context, userID int64) (*dto.UserInfoResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	return &dto.UserInfoResponse{
		ID:         user.ID,
		Email:      user.Email,
		FullName:   user.FullName,
		IsVerified: user.IsVerified,
	}, nil
}
