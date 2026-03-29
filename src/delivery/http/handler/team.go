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

// TeamHandler handles team routes.
type TeamHandler struct {
	svc port.TeamService
}

// NewTeamHandler creates a new TeamHandler.
func NewTeamHandler(svc port.TeamService) *TeamHandler {
	return &TeamHandler{svc: svc}
}

// Create godoc
// @Summary Create team
// @Tags teams
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param wid path string true "Workspace ID"
// @Param body body port.CreateTeamInput true "Create team"
// @Success 201 {object} SwagTeam
// @Router /api/v1/workspaces/{wid}/teams [post]
func (h *TeamHandler) Create(w http.ResponseWriter, r *http.Request) {
	wid := chi.URLParam(r, "wid")
	userID := middleware.UserIDFrom(r.Context())
	var input port.CreateTeamInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	t, err := h.svc.Create(r.Context(), wid, userID, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, t)
}

// List godoc
// @Summary List teams in workspace
// @Tags teams
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Success 200 {array} SwagTeam
// @Router /api/v1/workspaces/{wid}/teams [get]
func (h *TeamHandler) List(w http.ResponseWriter, r *http.Request) {
	wid := chi.URLParam(r, "wid")
	teams, err := h.svc.ListByWorkspace(r.Context(), wid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, teams)
}

// GetByID godoc
// @Summary Get team by ID
// @Tags teams
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Param tid path string true "Team ID"
// @Success 200 {object} SwagTeam
// @Router /api/v1/workspaces/{wid}/teams/{tid} [get]
func (h *TeamHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	tid := chi.URLParam(r, "tid")
	t, err := h.svc.GetByID(r.Context(), tid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, t)
}

// Update godoc
// @Summary Update team
// @Tags teams
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Param tid path string true "Team ID"
// @Success 200 {object} SwagTeam
// @Router /api/v1/workspaces/{wid}/teams/{tid} [put]
func (h *TeamHandler) Update(w http.ResponseWriter, r *http.Request) {
	tid := chi.URLParam(r, "tid")
	var input port.UpdateTeamInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	t, err := h.svc.Update(r.Context(), tid, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, t)
}

// Delete godoc
// @Summary Delete team
// @Tags teams
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Param tid path string true "Team ID"
// @Success 204
// @Router /api/v1/workspaces/{wid}/teams/{tid} [delete]
func (h *TeamHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tid := chi.URLParam(r, "tid")
	if err := h.svc.Delete(r.Context(), tid); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}

// AddMember godoc
// @Summary Add team member
// @Tags teams
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Param tid path string true "Team ID"
// @Success 201
// @Router /api/v1/workspaces/{wid}/teams/{tid}/members [post]
func (h *TeamHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	tid := chi.URLParam(r, "tid")
	var body struct {
		UserID string             `json:"user_id" validate:"required"`
		Role   entity.TeamMemberRole `json:"role" validate:"required"`
	}
	if err := request.Decode(r, &body); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.svc.AddMember(r.Context(), tid, body.UserID, body.Role); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]string{"message": "member added"})
}

// ListMembers godoc
// @Summary List team members
// @Tags teams
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Param tid path string true "Team ID"
// @Success 200 {array} SwagTeamMember
// @Router /api/v1/workspaces/{wid}/teams/{tid}/members [get]
func (h *TeamHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	tid := chi.URLParam(r, "tid")
	members, err := h.svc.ListMembers(r.Context(), tid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, members)
}

// RemoveMember godoc
// @Summary Remove team member
// @Tags teams
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Param tid path string true "Team ID"
// @Param uid path string true "User ID"
// @Success 204
// @Router /api/v1/workspaces/{wid}/teams/{tid}/members/{uid} [delete]
func (h *TeamHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	tid := chi.URLParam(r, "tid")
	uid := chi.URLParam(r, "uid")
	if err := h.svc.RemoveMember(r.Context(), tid, uid); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}
