package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/gothi/linear/src/delivery/http/middleware"
	"github.com/gothi/linear/src/delivery/http/request"
	"github.com/gothi/linear/src/delivery/http/response"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
	"github.com/gothi/linear/src/pkg/pagination"
)

// IssueHandler handles issue routes.
type IssueHandler struct {
	svc port.IssueService
}

// NewIssueHandler creates a new IssueHandler.
func NewIssueHandler(svc port.IssueService) *IssueHandler {
	return &IssueHandler{svc: svc}
}

// Create godoc
// @Summary Create issue
// @Tags issues
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param tid path string true "Team ID"
// @Success 201 {object} SwagIssue
// @Router /api/v1/teams/{tid}/issues [post]
func (h *IssueHandler) Create(w http.ResponseWriter, r *http.Request) {
	tid := chi.URLParam(r, "tid")
	userID := middleware.UserIDFrom(r.Context())
	var input port.CreateIssueInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	i, err := h.svc.Create(r.Context(), tid, userID, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, i)
}

// List godoc
// @Summary List issues for team
// @Tags issues
// @Security BearerAuth
// @Param tid path string true "Team ID"
// @Param status query string false "Filter by status"
// @Param priority query int false "Filter by priority"
// @Param assignee query string false "Filter by assignee ID"
// @Param project query string false "Filter by project ID"
// @Param cycle query string false "Filter by cycle ID"
// @Param label query string false "Filter by label ID"
// @Param page query int false "Page number"
// @Param limit query int false "Page size"
// @Success 200 {array} SwagIssue
// @Router /api/v1/teams/{tid}/issues [get]
func (h *IssueHandler) List(w http.ResponseWriter, r *http.Request) {
	tid := chi.URLParam(r, "tid")
	q := r.URL.Query()

	p := pagination.Normalize(
		intQuery(q.Get("page"), 1),
		intQuery(q.Get("limit"), 20),
	)

	filter := port.IssueFilter{
		Status:   q.Get("status"),
		Assignee: q.Get("assignee"),
		Project:  q.Get("project"),
		Cycle:    q.Get("cycle"),
		Label:    q.Get("label"),
		Page:     p.Page,
		Limit:    p.Limit,
	}

	if pStr := q.Get("priority"); pStr != "" {
		pVal, _ := strconv.Atoi(pStr)
		filter.Priority = &pVal
	}

	issues, total, err := h.svc.ListByTeam(r.Context(), tid, filter)
	if err != nil {
		response.Error(w, err)
		return
	}
	meta := pagination.BuildMeta(p.Page, p.Limit, total)
	response.JSONWithMeta(w, http.StatusOK, issues, meta)
}

// GetByID godoc
// @Summary Get issue by ID
// @Tags issues
// @Security BearerAuth
// @Param iid path string true "Issue ID"
// @Success 200 {object} SwagIssue
// @Router /api/v1/issues/{iid} [get]
func (h *IssueHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	iid := chi.URLParam(r, "iid")
	i, err := h.svc.GetByID(r.Context(), iid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, i)
}

// Update godoc
// @Summary Update issue
// @Tags issues
// @Security BearerAuth
// @Param iid path string true "Issue ID"
// @Success 200 {object} SwagIssue
// @Router /api/v1/issues/{iid} [put]
func (h *IssueHandler) Update(w http.ResponseWriter, r *http.Request) {
	iid := chi.URLParam(r, "iid")
	actorID := middleware.UserIDFrom(r.Context())
	var input port.UpdateIssueInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	i, err := h.svc.Update(r.Context(), iid, actorID, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, i)
}

// Delete godoc
// @Summary Delete issue
// @Tags issues
// @Security BearerAuth
// @Param iid path string true "Issue ID"
// @Success 204
// @Router /api/v1/issues/{iid} [delete]
func (h *IssueHandler) Delete(w http.ResponseWriter, r *http.Request) {
	iid := chi.URLParam(r, "iid")
	if err := h.svc.Delete(r.Context(), iid); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}

// Assign godoc
// @Summary Assign issue
// @Tags issues
// @Security BearerAuth
// @Param iid path string true "Issue ID"
// @Success 200
// @Router /api/v1/issues/{iid}/assign [post]
func (h *IssueHandler) Assign(w http.ResponseWriter, r *http.Request) {
	iid := chi.URLParam(r, "iid")
	actorID := middleware.UserIDFrom(r.Context())
	var body struct {
		AssigneeID string `json:"assignee_id" validate:"required"`
	}
	if err := request.Decode(r, &body); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.svc.Assign(r.Context(), iid, body.AssigneeID, actorID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "assigned"})
}

// AddLabel godoc
// @Summary Add label to issue
// @Tags issues
// @Security BearerAuth
// @Param iid path string true "Issue ID"
// @Success 201
// @Router /api/v1/issues/{iid}/labels [post]
func (h *IssueHandler) AddLabel(w http.ResponseWriter, r *http.Request) {
	iid := chi.URLParam(r, "iid")
	var body struct {
		LabelID string `json:"label_id" validate:"required"`
	}
	if err := request.Decode(r, &body); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.svc.AddLabel(r.Context(), iid, body.LabelID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]string{"message": "label added"})
}

// RemoveLabel godoc
// @Summary Remove label from issue
// @Tags issues
// @Security BearerAuth
// @Param iid path string true "Issue ID"
// @Param lid path string true "Label ID"
// @Success 204
// @Router /api/v1/issues/{iid}/labels/{lid} [delete]
func (h *IssueHandler) RemoveLabel(w http.ResponseWriter, r *http.Request) {
	iid := chi.URLParam(r, "iid")
	lid := chi.URLParam(r, "lid")
	if err := h.svc.RemoveLabel(r.Context(), iid, lid); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}

// AddRelation godoc
// @Summary Add issue relation
// @Tags issues
// @Security BearerAuth
// @Param iid path string true "Issue ID"
// @Success 201 {object} SwagIssueRelation
// @Router /api/v1/issues/{iid}/relations [post]
func (h *IssueHandler) AddRelation(w http.ResponseWriter, r *http.Request) {
	iid := chi.URLParam(r, "iid")
	var body struct {
		RelatedIssueID string                   `json:"related_issue_id" validate:"required"`
		Type           entity.IssueRelationType `json:"type" validate:"required"`
	}
	if err := request.Decode(r, &body); err != nil {
		response.Error(w, err)
		return
	}
	rel, err := h.svc.AddRelation(r.Context(), iid, body.RelatedIssueID, body.Type)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, rel)
}

// ListSubIssues godoc
// @Summary List sub-issues
// @Tags issues
// @Security BearerAuth
// @Param iid path string true "Issue ID"
// @Success 200 {array} SwagIssue
// @Router /api/v1/issues/{iid}/sub-issues [get]
func (h *IssueHandler) ListSubIssues(w http.ResponseWriter, r *http.Request) {
	iid := chi.URLParam(r, "iid")
	issues, err := h.svc.ListSubIssues(r.Context(), iid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, issues)
}

func intQuery(s string, defaultVal int) int {
	if s == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return n
}
