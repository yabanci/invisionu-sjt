package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"invisionu-sjt/api/internal/store"
)

type NotificationHandler struct {
	notifs *store.NotificationStore
}

func NewNotificationHandler(notifs *store.NotificationStore) *NotificationHandler {
	return &NotificationHandler{notifs: notifs}
}

func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	notifs, err := h.notifs.ListByUser(r.Context(), userID, 30)
	if err != nil {
		logError(r, "Notifications.List", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	unread, _ := h.notifs.UnreadCount(r.Context(), userID)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"notifications": notifs,
		"unread_count":  unread,
	})
}

func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id", "INVALID_ID")
		return
	}

	if err := h.notifs.MarkRead(r.Context(), id, userID); err != nil {
		logError(r, "Notifications.MarkRead", err)
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "ok"})
}

func (h *NotificationHandler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	if err := h.notifs.MarkAllRead(r.Context(), userID); err != nil {
		logError(r, "Notifications.MarkAllRead", err)
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "ok"})
}
