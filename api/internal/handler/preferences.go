package handler

import (
	"net/http"

	"invisionu-sjt/api/internal/store"
)

type PreferencesHandler struct {
	users *store.UserStore
}

func NewPreferencesHandler(users *store.UserStore) *PreferencesHandler {
	return &PreferencesHandler{users: users}
}

// ToggleBlindMode toggles the blind review mode for the current user.
func (h *PreferencesHandler) ToggleBlindMode(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	var req struct {
		BlindMode bool `json:"blind_mode"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "INVALID_BODY")
		return
	}

	if err := h.users.UpdatePreference(r.Context(), userID, "blind_mode", req.BlindMode); err != nil {
		logError(r, "ToggleBlindMode", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"blind_mode": req.BlindMode})
}

// MarkOnboardingSeen marks that the user has seen the onboarding tour.
func (h *PreferencesHandler) MarkOnboardingSeen(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	if err := h.users.UpdatePreference(r.Context(), userID, "onboarding_seen", true); err != nil {
		logError(r, "MarkOnboardingSeen", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"onboarding_seen": true})
}

// GetPreferences returns the user's preferences.
func (h *PreferencesHandler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil || user == nil {
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"blind_mode":      user.BlindMode,
		"onboarding_seen": user.OnboardingSeen,
	})
}
