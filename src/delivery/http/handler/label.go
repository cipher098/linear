package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gothi/linear/src/delivery/http/request"
	"github.com/gothi/linear/src/delivery/http/response"
	"github.com/gothi/linear/src/internal/domain/port"
)

// LabelHandler handles label routes.
type LabelHandler struct {
	svc port.LabelService
}

// NewLabelHandler creates a new LabelHandler.
func NewLabelHandler(svc port.LabelService) *LabelHandler {
	return &LabelHandler{svc: svc}
}

// Create godoc
// @Summary Create label
// @Tags labels
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Success 201 {object} SwagLabel
// @Router /api/v1/workspaces/{wid}/labels [post]
func (h *LabelHandler) Create(w http.ResponseWriter, r *http.Request) {
	wid := chi.URLParam(r, "wid")
	var input port.CreateLabelInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	l, err := h.svc.Create(r.Context(), wid, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, l)
}

// List godoc
// @Summary List labels in workspace
// @Tags labels
// @Security BearerAuth
// @Param wid path string true "Workspace ID"
// @Success 200 {array} SwagLabel
// @Router /api/v1/workspaces/{wid}/labels [get]
func (h *LabelHandler) List(w http.ResponseWriter, r *http.Request) {
	wid := chi.URLParam(r, "wid")
	labels, err := h.svc.ListByWorkspace(r.Context(), wid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, labels)
}

// Update godoc
// @Summary Update label
// @Tags labels
// @Security BearerAuth
// @Param lid path string true "Label ID"
// @Success 200 {object} SwagLabel
// @Router /api/v1/labels/{lid} [put]
func (h *LabelHandler) Update(w http.ResponseWriter, r *http.Request) {
	lid := chi.URLParam(r, "lid")
	var input port.UpdateLabelInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	l, err := h.svc.Update(r.Context(), lid, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, l)
}

// Delete godoc
// @Summary Delete label
// @Tags labels
// @Security BearerAuth
// @Param lid path string true "Label ID"
// @Success 204
// @Router /api/v1/labels/{lid} [delete]
func (h *LabelHandler) Delete(w http.ResponseWriter, r *http.Request) {
	lid := chi.URLParam(r, "lid")
	if err := h.svc.Delete(r.Context(), lid); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}
