package handler

import (
	"fmt"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	qrcode "github.com/skip2/go-qrcode"
	"invisionu-sjt/api/internal/store"
)

type QRHandler struct {
	invites *store.InviteStore
}

func NewQRHandler(invites *store.InviteStore) *QRHandler {
	return &QRHandler{invites: invites}
}

// GetQR generates a QR code PNG for an invite token.
// GET /api/v1/admin/invites/{id}/qr
func (h *QRHandler) GetQR(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	invites, err := h.invites.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	var token string
	for _, inv := range invites {
		if inv.ID.String() == id {
			token = inv.Token
			break
		}
	}
	if token == "" {
		writeError(w, http.StatusNotFound, "invite not found", "NOT_FOUND")
		return
	}

	// Build the registration URL with invite token
	baseURL := os.Getenv("PUBLIC_APP_URL")
	if baseURL == "" {
		baseURL = os.Getenv("CORS_ORIGINS")
	}
	if baseURL == "" {
		baseURL = "http://localhost:3000"
	}
	registrationURL := fmt.Sprintf("%s/en/login?invite=%s", baseURL, token)

	png, err := qrcode.Encode(registrationURL, qrcode.Medium, 512)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate QR", "INTERNAL")
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="invite-%s.png"`, id[:8]))
	w.Write(png) //nolint:errcheck
}
