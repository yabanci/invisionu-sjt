package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/middleware"
	"invisionu-sjt/api/internal/model"
)

// WriteJSONPublic is an exported version of writeJSON for use in main.go.
func WriteJSONPublic(w http.ResponseWriter, status int, v interface{}) {
	writeJSON(w, status, v)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message, code string) {
	writeJSON(w, status, map[string]string{
		"error": message,
		"code":  code,
	})
}

func decode(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func logError(r *http.Request, op string, err error) {
	log.Printf("ERROR %s %s → %s: %v", r.Method, r.URL.Path, op, err)
}

func getUserID(r *http.Request) (uuid.UUID, bool) {
	id, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	return id, ok
}

func isCommitteeOrAdmin(r *http.Request) bool {
	role, ok := r.Context().Value(middleware.RoleKey).(model.Role)
	return ok && (role == model.RoleCommittee || role == model.RoleAdmin)
}

// validateStringLength checks input length and returns true if valid.
func validateStringLength(s string, maxLen int) bool {
	return len(s) <= maxLen
}
