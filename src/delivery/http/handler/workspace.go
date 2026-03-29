package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gothi/linear/src/delivery/http/middleware"
	"github.com/gothi/linear/src/delivery/http/request"
	"github.com/gothi/linear/src/delivery/http/response"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
)

// WorkspaceHandler handles workspace routes.
type WorkspaceHandler struct {
	svc port.WorkspaceService
}

// NewWorkspaceHandler creates a new WorkspaceHandler.
func NewWorkspaceHandler(svc port.WorkspaceService) *WorkspaceHandler {
	return &WorkspaceHandler{svc: svc}
}

// Create godoc
// @Summary Create workspace
// @Tags workspaces
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body port.CreateWorkspaceInput true "Create workspace"
// @Success 201 {object} SwagWorkspace
// @Router /api/v1/workspaces [post]
func (h *WorkspaceHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFrom(r.Context())
	var input port.CreateWorkspaceInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	ws, err := h.svc.Create(r.Context(), userID, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, ws)
}

// List godoc
// @Summary List workspaces for current user
// @Tags workspaces
// @Security BearerAuth
// @Produce json
// @Success 200 {array} SwagWorkspace
// @Router /api/v1/workspaces [get]
func (h *WorkspaceHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFrom(r.Context())
	workspaces, err := h.svc.ListByUser(r.Context(), userID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, workspaces)
}

// GetByID godoc
// @Summary Get workspace by ID
// @Tags workspaces
// @Security BearerAuth
// @Produce json
// @Param wid path string true "Workspace ID"
// @Success 200 {object} SwagWorkspace
// @Failure 404 {object} map[string]interface{}
// @Router /api/v1/workspaces/{wid} [get]
func (h *WorkspaceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "wid")
	ws, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, ws)
}

// Update godoc
// @Summary Update workspace
// @Tags workspaces
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param wid path string true "Workspace ID"
// @Param body body port.UpdateWorkspaceInput true "Update workspace"
// @Success 200 {object} SwagWorkspace
// @Router /api/v1/workspaces/{wid} [put]
func (h *WorkspaceHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "wid")
	var input port.UpdateWorkspaceInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	ws, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, ws)
}

// Delete godoc
// @Summary Delete workspace
// @Tags workspaces
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Success 204
// @Failure 403 {object} map[string]interface{}
// @Router /api/v1/workspaces/{wid} [delete]
func (h *WorkspaceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "wid")
	userID := middleware.UserIDFrom(r.Context())
	if err := h.svc.Delete(r.Context(), id, userID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}

// ListMembers godoc
// @Summary List workspace members
// @Tags workspaces
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Success 200 {array} SwagWorkspaceMember
// @Router /api/v1/workspaces/{wid}/members [get]
func (h *WorkspaceHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	wid := chi.URLParam(r, "wid")
	members, err := h.svc.ListMembers(r.Context(), wid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, members)
}

// RemoveMember godoc
// @Summary Remove workspace member
// @Tags workspaces
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Param uid path string true "User ID"
// @Success 204
// @Router /api/v1/workspaces/{wid}/members/{uid} [delete]
func (h *WorkspaceHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	wid := chi.URLParam(r, "wid")
	uid := chi.URLParam(r, "uid")
	actorID := middleware.UserIDFrom(r.Context())
	if err := h.svc.RemoveMember(r.Context(), wid, actorID, uid); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}

// UpdateMemberRole godoc
// @Summary Update workspace member role
// @Tags workspaces
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Param uid path string true "User ID"
// @Success 200
// @Router /api/v1/workspaces/{wid}/members/{uid}/role [put]
func (h *WorkspaceHandler) UpdateMemberRole(w http.ResponseWriter, r *http.Request) {
	wid := chi.URLParam(r, "wid")
	uid := chi.URLParam(r, "uid")
	actorID := middleware.UserIDFrom(r.Context())
	var body struct {
		Role entity.WorkspaceMemberRole `json:"role" validate:"required"`
	}
	if err := request.Decode(r, &body); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.svc.UpdateMemberRole(r.Context(), wid, actorID, uid, body.Role); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "role updated"})
}
