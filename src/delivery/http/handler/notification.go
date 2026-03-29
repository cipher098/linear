package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gothi/linear/src/delivery/http/middleware"
	"github.com/gothi/linear/src/delivery/http/response"
	"github.com/gothi/linear/src/internal/domain/port"
)

// NotificationHandler handles notification routes.
type NotificationHandler struct {
	svc port.NotificationService
}

// NewNotificationHandler creates a new NotificationHandler.
func NewNotificationHandler(svc port.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

// List godoc
// @Summary List notifications for current user
// @Tags notifications
// @Security BearerAuth
// @Param unread query bool false "Only unread"
// @Success 200 {array} SwagNotification
// @Router /api/v1/notifications [get]
func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFrom(r.Context())
	onlyUnread := r.URL.Query().Get("unread") == "true"
	notifications, err := h.svc.ListForUser(r.Context(), userID, onlyUnread)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, notifications)
}

// MarkRead godoc
// @Summary Mark notification as read
// @Tags notifications
// @Security BearerAuth
// @Param nid path string true "Notification ID"
// @Success 200
// @Router /api/v1/notifications/{nid}/read [put]
func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	nid := chi.URLParam(r, "nid")
	userID := middleware.UserIDFrom(r.Context())
	if err := h.svc.MarkRead(r.Context(), nid, userID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "marked as read"})
}

// MarkAllRead godoc
// @Summary Mark all notifications as read
// @Tags notifications
// @Security BearerAuth
// @Success 200
// @Router /api/v1/notifications/read-all [put]
func (h *NotificationHandler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFrom(r.Context())
	if err := h.svc.MarkAllRead(r.Context(), userID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "all marked as read"})
}
