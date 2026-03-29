package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gothi/linear/src/delivery/http/middleware"
	"github.com/gothi/linear/src/delivery/http/request"
	"github.com/gothi/linear/src/delivery/http/response"
	"github.com/gothi/linear/src/internal/domain/port"
)

// ProjectHandler handles project routes.
type ProjectHandler struct {
	svc port.ProjectService
}

// NewProjectHandler creates a new ProjectHandler.
func NewProjectHandler(svc port.ProjectService) *ProjectHandler {
	return &ProjectHandler{svc: svc}
}

// Create godoc
// @Summary Create project
// @Tags projects
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param wid path string true "Workspace ID"
// @Success 201 {object} SwagProject
// @Router /api/v1/workspaces/{wid}/projects [post]
func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	wid := chi.URLParam(r, "wid")
	var input port.CreateProjectInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	p, err := h.svc.Create(r.Context(), wid, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, p)
}

// List godoc
// @Summary List projects in workspace
// @Tags projects
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Success 200 {array} SwagProject
// @Router /api/v1/workspaces/{wid}/projects [get]
func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	wid := chi.URLParam(r, "wid")
	projects, err := h.svc.ListByWorkspace(r.Context(), wid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, projects)
}

// GetByID godoc
// @Summary Get project by ID
// @Tags projects
// @Security BearerAuth
// @Param pid path string true "Project ID"
// @Success 200 {object} SwagProject
// @Router /api/v1/projects/{pid} [get]
func (h *ProjectHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	pid := chi.URLParam(r, "pid")
	p, err := h.svc.GetByID(r.Context(), pid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, p)
}

// Update godoc
// @Summary Update project
// @Tags projects
// @Security BearerAuth
// @Param pid path string true "Project ID"
// @Success 200 {object} SwagProject
// @Router /api/v1/projects/{pid} [put]
func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	pid := chi.URLParam(r, "pid")
	var input port.UpdateProjectInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	p, err := h.svc.Update(r.Context(), pid, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, p)
}

// Delete godoc
// @Summary Delete project
// @Tags projects
// @Security BearerAuth
// @Param pid path string true "Project ID"
// @Success 204
// @Router /api/v1/projects/{pid} [delete]
func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	pid := chi.URLParam(r, "pid")
	if err := h.svc.Delete(r.Context(), pid); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}

// AddMember godoc
// @Summary Add project member
// @Tags projects
// @Security BearerAuth
// @Param pid path string true "Project ID"
// @Success 201
// @Router /api/v1/projects/{pid}/members [post]
func (h *ProjectHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	pid := chi.URLParam(r, "pid")
	var body struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := request.Decode(r, &body); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.svc.AddMember(r.Context(), pid, body.UserID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]string{"message": "member added"})
}

// ListMembers godoc
// @Summary List project members
// @Tags projects
// @Security BearerAuth
// @Param pid path string true "Project ID"
// @Success 200 {array} SwagProjectMember
// @Router /api/v1/projects/{pid}/members [get]
func (h *ProjectHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	pid := chi.URLParam(r, "pid")
	members, err := h.svc.ListMembers(r.Context(), pid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, members)
}

// RemoveMember godoc
// @Summary Remove project member
// @Tags projects
// @Security BearerAuth
// @Param pid path string true "Project ID"
// @Param uid path string true "User ID"
// @Success 204
// @Router /api/v1/projects/{pid}/members/{uid} [delete]
func (h *ProjectHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	pid := chi.URLParam(r, "pid")
	uid := chi.URLParam(r, "uid")
	userID := middleware.UserIDFrom(r.Context())
	_ = userID // authorization check would go here
	if err := h.svc.RemoveMember(r.Context(), pid, uid); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}
