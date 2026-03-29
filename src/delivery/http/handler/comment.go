package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gothi/linear/src/delivery/http/middleware"
	"github.com/gothi/linear/src/delivery/http/request"
	"github.com/gothi/linear/src/delivery/http/response"
	"github.com/gothi/linear/src/internal/domain/port"
)

// CommentHandler handles comment routes.
type CommentHandler struct {
	svc port.CommentService
}

// NewCommentHandler creates a new CommentHandler.
func NewCommentHandler(svc port.CommentService) *CommentHandler {
	return &CommentHandler{svc: svc}
}

// Create godoc
// @Summary Create comment on issue
// @Tags comments
// @Security BearerAuth
// @Param iid path string true "Issue ID"
// @Success 201 {object} SwagComment
// @Router /api/v1/issues/{iid}/comments [post]
func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	iid := chi.URLParam(r, "iid")
	userID := middleware.UserIDFrom(r.Context())
	var input port.CreateCommentInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	c, err := h.svc.Create(r.Context(), iid, userID, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, c)
}

// List godoc
// @Summary List comments for issue
// @Tags comments
// @Security BearerAuth
// @Param iid path string true "Issue ID"
// @Success 200 {array} SwagComment
// @Router /api/v1/issues/{iid}/comments [get]
func (h *CommentHandler) List(w http.ResponseWriter, r *http.Request) {
	iid := chi.URLParam(r, "iid")
	comments, err := h.svc.ListByIssue(r.Context(), iid)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, comments)
}

// Update godoc
// @Summary Update comment
// @Tags comments
// @Security BearerAuth
// @Param cid path string true "Comment ID"
// @Success 200 {object} SwagComment
// @Router /api/v1/comments/{cid} [put]
func (h *CommentHandler) Update(w http.ResponseWriter, r *http.Request) {
	cid := chi.URLParam(r, "cid")
	userID := middleware.UserIDFrom(r.Context())
	var input port.UpdateCommentInput
	if err := request.Decode(r, &input); err != nil {
		response.Error(w, err)
		return
	}
	c, err := h.svc.Update(r.Context(), cid, userID, input)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, c)
}

// Delete godoc
// @Summary Delete comment
// @Tags comments
// @Security BearerAuth
// @Param cid path string true "Comment ID"
// @Success 204
// @Router /api/v1/comments/{cid} [delete]
func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	cid := chi.URLParam(r, "cid")
	userID := middleware.UserIDFrom(r.Context())
	if err := h.svc.Delete(r.Context(), cid, userID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}
