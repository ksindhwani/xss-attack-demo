package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/ksindhwani/xss/backend/internal/vulnlab"
)

type VulnFlagHandler struct {
	Flags *vulnlab.Store
}

// List is PUBLIC on purpose: the React app, the legacy jQuery app, and you
// (presenting) all need to read current flag state to decide which code
// path to run and what badge to show on screen.
func (h *VulnFlagHandler) List(w http.ResponseWriter, r *http.Request) {
	flags, err := h.Flags.All(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not load vuln flags")
		return
	}
	writeJSON(w, http.StatusOK, flags)
}

type setFlagRequest struct {
	Enabled bool `json:"enabled"`
}

// Set is ADMIN-ONLY: this is the literal "Vulnerable / Fixed switch" from
// the training deck.
func (h *VulnFlagHandler) Set(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	var req setFlagRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.Flags.Set(r.Context(), key, req.Enabled); err != nil {
		writeErr(w, http.StatusInternalServerError, "could not update flag")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"enabled": req.Enabled})
}
