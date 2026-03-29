package handler

import (
	"net/http"

	"github.com/gothi/linear/src/delivery/http/middleware"
	"github.com/gothi/linear/src/delivery/http/request"
	"github.com/gothi/linear/src/delivery/http/response"
	"github.com/gothi/linear/src/internal/domain/port"
)

// AuthHandler handles authentication routes.
type AuthHandler struct {
	svc port.AuthService
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(svc port.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// Register godoc
// @Summary Register a new user
// @Tags auth
// @Accept json
// @Produce json
// @Param body body port.RegisterInput true "Register input"
// @Success 201 {object} port.AuthOutput
// @Failure 400 {object} map[string]interface{}
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input port.RegisterInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	out, err := h.svc.Register(r.Context(), input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, out)
}

// Login godoc
// @Summary Login with email and password
// @Tags auth
// @Accept json
// @Produce json
// @Param body body port.LoginInput true "Login input"
// @Success 200 {object} port.AuthOutput
// @Failure 401 {object} map[string]interface{}
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input port.LoginInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	out, err := h.svc.Login(r.Context(), input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, out)
}

// Refresh godoc
// @Summary Refresh access token
// @Tags auth
// @Accept json
// @Produce json
// @Param body body port.RefreshInput true "Refresh input"
// @Success 200 {object} port.AuthOutput
// @Failure 401 {object} map[string]interface{}
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var input port.RefreshInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	out, err := h.svc.Refresh(r.Context(), input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, out)
}

// Logout godoc
// @Summary Logout current user
// @Tags auth
// @Security BearerAuth
// @Success 204
// @Failure 401 {object} map[string]interface{}
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFrom(r.Context())
	// tokenID would normally come from JWT claims, but we use a simple approach
	tokenID := r.Header.Get("X-Token-ID")
	if err := h.svc.Logout(r.Context(), userID, tokenID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}

// ForgotPassword godoc
// @Summary Request password reset email
// @Tags auth
// @Accept json
// @Produce json
// @Param body body port.ForgotPasswordInput true "Forgot password input"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/auth/forgot-password [post]
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var input port.ForgotPasswordInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.svc.ForgotPassword(r.Context(), input); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "if the email exists, a reset link has been sent"})
}

// ResetPassword godoc
// @Summary Reset password using token
// @Tags auth
// @Accept json
// @Produce json
// @Param body body port.ResetPasswordInput true "Reset password input"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /api/v1/auth/reset-password [post]
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var input port.ResetPasswordInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.svc.ResetPassword(r.Context(), input); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "password reset successfully"})
}
