package handler

import (
	"net/http"
	"strings"

	"invisionu-sjt/api/internal/distance"
	"invisionu-sjt/api/internal/store"
)

type ProfileHandler struct {
	users *store.UserStore
}

func NewProfileHandler(users *store.UserStore) *ProfileHandler {
	return &ProfileHandler{users: users}
}

// PostProfile handles POST /api/v1/profile.
// Receives school_name, city, home_language from the candidate,
// computes friction score, and persists to the users table.
// Returns only the classified types — not the breakdown or explanation.
func (h *ProfileHandler) PostProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	var req struct {
		SchoolName   string `json:"school_name"`
		City         string `json:"city"`
		HomeLanguage string `json:"home_language"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", "INVALID_BODY")
		return
	}

	req.SchoolName = strings.TrimSpace(req.SchoolName)
	req.City = strings.TrimSpace(req.City)
	req.HomeLanguage = strings.TrimSpace(req.HomeLanguage)

	if req.SchoolName == "" || req.City == "" || req.HomeLanguage == "" {
		writeError(w, http.StatusBadRequest, "school_name, city, and home_language required", "VALIDATION_ERROR")
		return
	}

	if !validateStringLength(req.SchoolName, 500) || !validateStringLength(req.City, 200) || !validateStringLength(req.HomeLanguage, 50) {
		writeError(w, http.StatusBadRequest, "input too long", "VALIDATION_ERROR")
		return
	}

	validLanguages := map[string]bool{"kazakh_only": true, "russian_only": true, "bilingual": true, "trilingual": true}
	if !validLanguages[req.HomeLanguage] {
		writeError(w, http.StatusBadRequest, "invalid home_language", "VALIDATION_ERROR")
		return
	}

	result := distance.Calculate(distance.Profile{
		SchoolName: req.SchoolName,
		City:       req.City,
	})

	if err := h.users.SaveProfile(
		r.Context(), userID,
		req.SchoolName, req.City, req.HomeLanguage,
		result.SchoolType, result.RegionType, result.Score,
	); err != nil {
		logError(r, "PostProfile.SaveProfile", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"profile_completed": true,
		"school_type":       result.SchoolType,
		"region_type":       result.RegionType,
	})
}

// GetProfile handles GET /api/v1/profile.
// Returns the current user's profile completion status and classified fields.
func (h *ProfileHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		logError(r, "GetProfile.GetByID", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}
	if user == nil {
		writeError(w, http.StatusNotFound, "user not found", "NOT_FOUND")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"profile_completed": user.ProfileCompleted,
		"school_name":       user.SchoolName,
		"city":              user.City,
		"home_language":     user.HomeLanguage,
		"school_type":       user.SchoolType,
		"region_type":       user.RegionType,
	})
}
