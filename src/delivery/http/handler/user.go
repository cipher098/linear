package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gothi/linear/src/delivery/http/middleware"
	"github.com/gothi/linear/src/delivery/http/request"
	"github.com/gothi/linear/src/delivery/http/response"
	"github.com/gothi/linear/src/internal/domain/port"
)

// UserHandler handles user routes.
type UserHandler struct {
	svc port.UserService
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(svc port.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// GetMe godoc
// @Summary Get current user profile
// @Tags users
// @Security BearerAuth
// @Success 200 {object} SwagUser
// @Router /api/v1/me [get]
func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFrom(r.Context())
	u, err := h.svc.GetByID(r.Context(), userID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, u)
}

// UpdateMe godoc
// @Summary Update current user profile
// @Tags users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} SwagUser
// @Router /api/v1/me [put]
func (h *UserHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFrom(r.Context())
	var input port.UpdateUserInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	u, err := h.svc.UpdateMe(r.Context(), userID, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, u)
}

// GetByID godoc
// @Summary Get user by ID
// @Tags users
// @Security BearerAuth
// @Param uid path string true "User ID"
// @Success 200 {object} SwagUser
// @Router /api/v1/users/{uid} [get]
func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	uid := chi.URLParam(r, "uid")
	u, err := h.svc.GetByID(r.Context(), uid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, u)
}
