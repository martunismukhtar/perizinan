package handler

import (
	"perizinan-backend/internal/dto"
	"perizinan-backend/internal/middleware"
	"perizinan-backend/internal/service"
	"perizinan-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Register handles user registration
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := utils.ParseBody(c, &req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body", err)
	}

	response, err := h.authService.Register(c.Context(), &req)
	if err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, err.Error(), err)
	}

	return utils.SendSuccess(c, fiber.StatusCreated, "Registration successful", response)
}

// Login handles user login
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := utils.ParseBody(c, &req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body", err)
	}

	response, err := h.authService.Login(c.Context(), &req)
	if err != nil {
		return utils.SendError(c, fiber.StatusUnauthorized, err.Error(), err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Login successful", response)
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	var req dto.RefreshTokenRequest
	if err := utils.ParseBody(c, &req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body", err)
	}

	response, err := h.authService.RefreshToken(c.Context(), &req)
	if err != nil {
		return utils.SendError(c, fiber.StatusUnauthorized, err.Error(), err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Token refreshed successfully", response)
}

// ForgotPassword handles forgot password request
func (h *AuthHandler) ForgotPassword(c *fiber.Ctx) error {
	var req dto.ForgotPasswordRequest
	if err := utils.ParseBody(c, &req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body", err)
	}

	if err := h.authService.ForgotPassword(c.Context(), &req); err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, err.Error(), err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Password reset email sent", nil)
}

// ResetPassword handles password reset
func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	var req dto.ResetPasswordRequest
	if err := utils.ParseBody(c, &req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body", err)
	}

	if err := h.authService.ResetPassword(c.Context(), &req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, err.Error(), err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Password reset successfully", nil)
}

// VerifyEmail handles email verification
func (h *AuthHandler) VerifyEmail(c *fiber.Ctx) error {
	var req dto.VerifyEmailRequest
	if err := utils.ParseBody(c, &req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body", err)
	}

	if err := h.authService.VerifyEmail(c.Context(), &req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, err.Error(), err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Email verified successfully", nil)
}

// GetMe returns the current user info
func (h *AuthHandler) GetMe(c *fiber.Ctx) error {
	userID := middleware.GetUserIDFromContext(c)
	// TODO: Implement GetMe in AuthService to return user details
	userInfo, err := h.authService.GetMe(c.Context(), userID)
	if err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, err.Error(), err)
	}
	return utils.SendSuccess(c, fiber.StatusOK, "User info retrieved", fiber.Map{
		"id":          userInfo.ID,
		"email":       userInfo.Email,
		"full_name":   userInfo.FullName,
		"is_verified": userInfo.IsVerified,
	})
}
