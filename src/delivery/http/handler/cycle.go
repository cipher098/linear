package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gothi/linear/src/delivery/http/request"
	"github.com/gothi/linear/src/delivery/http/response"
	"github.com/gothi/linear/src/internal/domain/port"
)

// CycleHandler handles cycle routes.
type CycleHandler struct {
	svc port.CycleService
}

// NewCycleHandler creates a new CycleHandler.
func NewCycleHandler(svc port.CycleService) *CycleHandler {
	return &CycleHandler{svc: svc}
}

// Create godoc
// @Summary Create cycle (sprint)
// @Tags cycles
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param tid path string true "Team ID"
// @Success 201 {object} SwagCycle
// @Router /api/v1/teams/{tid}/cycles [post]
func (h *CycleHandler) Create(w http.ResponseWriter, r *http.Request) {
	tid := chi.URLParam(r, "tid")
	var input port.CreateCycleInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	c, err := h.svc.Create(r.Context(), tid, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, c)
}

// List godoc
// @Summary List cycles for team
// @Tags cycles
// @Security BearerAuth
// @Param tid path string true "Team ID"
// @Success 200 {array} SwagCycle
// @Router /api/v1/teams/{tid}/cycles [get]
func (h *CycleHandler) List(w http.ResponseWriter, r *http.Request) {
	tid := chi.URLParam(r, "tid")
	cycles, err := h.svc.ListByTeam(r.Context(), tid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, cycles)
}

// GetByID godoc
// @Summary Get cycle by ID
// @Tags cycles
// @Security BearerAuth
// @Param tid path string true "Team ID"
// @Param cid path string true "Cycle ID"
// @Success 200 {object} SwagCycle
// @Router /api/v1/teams/{tid}/cycles/{cid} [get]
func (h *CycleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	cid := chi.URLParam(r, "cid")
	c, err := h.svc.GetByID(r.Context(), cid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, c)
}

// Update godoc
// @Summary Update cycle
// @Tags cycles
// @Security BearerAuth
// @Param tid path string true "Team ID"
// @Param cid path string true "Cycle ID"
// @Success 200 {object} SwagCycle
// @Router /api/v1/teams/{tid}/cycles/{cid} [put]
func (h *CycleHandler) Update(w http.ResponseWriter, r *http.Request) {
	cid := chi.URLParam(r, "cid")
	var input port.UpdateCycleInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	c, err := h.svc.Update(r.Context(), cid, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, c)
}

// Delete godoc
// @Summary Delete cycle
// @Tags cycles
// @Security BearerAuth
// @Param tid path string true "Team ID"
// @Param cid path string true "Cycle ID"
// @Success 204
// @Router /api/v1/teams/{tid}/cycles/{cid} [delete]
func (h *CycleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	cid := chi.URLParam(r, "cid")
	if err := h.svc.Delete(r.Context(), cid); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}

// AddIssue godoc
// @Summary Add issue to cycle
// @Tags cycles
// @Security BearerAuth
// @Param cid path string true "Cycle ID"
// @Success 201
// @Router /api/v1/cycles/{cid}/issues [post]
func (h *CycleHandler) AddIssue(w http.ResponseWriter, r *http.Request) {
	cid := chi.URLParam(r, "cid")
	var body struct {
		IssueID string `json:"issue_id" validate:"required"`
	}
	if err := request.Decode(r, &body); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.svc.AddIssue(r.Context(), cid, body.IssueID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]string{"message": "issue added to cycle"})
}

// RemoveIssue godoc
// @Summary Remove issue from cycle
// @Tags cycles
// @Security BearerAuth
// @Param cid path string true "Cycle ID"
// @Param iid path string true "Issue ID"
// @Success 204
// @Router /api/v1/cycles/{cid}/issues/{iid} [delete]
func (h *CycleHandler) RemoveIssue(w http.ResponseWriter, r *http.Request) {
	cid := chi.URLParam(r, "cid")
	iid := chi.URLParam(r, "iid")
	if err := h.svc.RemoveIssue(r.Context(), cid, iid); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}
