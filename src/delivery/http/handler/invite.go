package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gothi/linear/src/delivery/http/middleware"
	"github.com/gothi/linear/src/delivery/http/request"
	"github.com/gothi/linear/src/delivery/http/response"
	"github.com/gothi/linear/src/internal/domain/port"
)

// InviteHandler handles invite routes.
type InviteHandler struct {
	svc port.InviteService
}

// NewInviteHandler creates a new InviteHandler.
func NewInviteHandler(svc port.InviteService) *InviteHandler {
	return &InviteHandler{svc: svc}
}

// Create godoc
// @Summary Create workspace invite
// @Tags invites
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Success 201 {object} SwagInvite
// @Router /api/v1/workspaces/{wid}/invites [post]
func (h *InviteHandler) Create(w http.ResponseWriter, r *http.Request) {
	wid := chi.URLParam(r, "wid")
	inviterID := middleware.UserIDFrom(r.Context())
	var input port.CreateInviteInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	inv, err := h.svc.Create(r.Context(), wid, inviterID, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, inv)
}

// GetByToken godoc
// @Summary Get invite by token
// @Tags invites
// @Param token path string true "Invite token"
// @Success 200 {object} SwagInvite
// @Router /api/v1/invites/{token} [get]
func (h *InviteHandler) GetByToken(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	inv, err := h.svc.GetByToken(r.Context(), token)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, inv)
}

// Accept godoc
// @Summary Accept invite
// @Tags invites
// @Security BearerAuth
// @Param token path string true "Invite token"
// @Success 200
// @Router /api/v1/invites/{token}/accept [post]
func (h *InviteHandler) Accept(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	userID := middleware.UserIDFrom(r.Context())
	if err := h.svc.Accept(r.Context(), token, userID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "invite accepted"})
}
