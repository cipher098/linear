package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gothi/linear/src/delivery/http/request"
	"github.com/gothi/linear/src/delivery/http/response"
	"github.com/gothi/linear/src/internal/domain/port"
)

// MilestoneHandler handles milestone routes.
type MilestoneHandler struct {
	svc port.MilestoneService
}

// NewMilestoneHandler creates a new MilestoneHandler.
func NewMilestoneHandler(svc port.MilestoneService) *MilestoneHandler {
	return &MilestoneHandler{svc: svc}
}

// Create godoc
// @Summary Create milestone
// @Tags milestones
// @Security BearerAuth
// @Param pid path string true "Project ID"
// @Success 201 {object} SwagMilestone
// @Router /api/v1/projects/{pid}/milestones [post]
func (h *MilestoneHandler) Create(w http.ResponseWriter, r *http.Request) {
	pid := chi.URLParam(r, "pid")
	var input port.CreateMilestoneInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	m, err := h.svc.Create(r.Context(), pid, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, m)
}

// List godoc
// @Summary List milestones for project
// @Tags milestones
// @Security BearerAuth
// @Param pid path string true "Project ID"
// @Success 200 {array} SwagMilestone
// @Router /api/v1/projects/{pid}/milestones [get]
func (h *MilestoneHandler) List(w http.ResponseWriter, r *http.Request) {
	pid := chi.URLParam(r, "pid")
	milestones, err := h.svc.ListByProject(r.Context(), pid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, milestones)
}

// GetByID godoc
// @Summary Get milestone by ID
// @Tags milestones
// @Security BearerAuth
// @Param mid path string true "Milestone ID"
// @Success 200 {object} SwagMilestone
// @Router /api/v1/milestones/{mid} [get]
func (h *MilestoneHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	mid := chi.URLParam(r, "mid")
	m, err := h.svc.GetByID(r.Context(), mid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, m)
}

// Update godoc
// @Summary Update milestone
// @Tags milestones
// @Security BearerAuth
// @Param mid path string true "Milestone ID"
// @Success 200 {object} SwagMilestone
// @Router /api/v1/milestones/{mid} [put]
func (h *MilestoneHandler) Update(w http.ResponseWriter, r *http.Request) {
	mid := chi.URLParam(r, "mid")
	var input port.UpdateMilestoneInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	m, err := h.svc.Update(r.Context(), mid, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, m)
}

// Delete godoc
// @Summary Delete milestone
// @Tags milestones
// @Security BearerAuth
// @Param mid path string true "Milestone ID"
// @Success 204
// @Router /api/v1/milestones/{mid} [delete]
func (h *MilestoneHandler) Delete(w http.ResponseWriter, r *http.Request) {
	mid := chi.URLParam(r, "mid")
	if err := h.svc.Delete(r.Context(), mid); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}
