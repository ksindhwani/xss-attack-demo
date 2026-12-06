package handlers

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ksindhwani/xss/backend/internal/models"
)

type SearchHandler struct {
	Pool *pgxpool.Pool
}

type searchResponse struct {
	Query   string         `json:"query"`
	Results []models.Hotel `json:"results"`
}

// Search backs the Reflected XSS (#1) and Polyglot XSS (#18) demos. The API
// itself just returns the query back as-is (as any JSON API does) -- it is
// the FRONTEND's job to decide how that `query` field gets rendered on
// screen. See frontend/src/pages/SearchPage.tsx.
func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")

	rows, err := h.Pool.Query(r.Context(),
		`SELECT id, name, city, country, description, image_url FROM hotels WHERE name ILIKE '%' || $1 || '%' OR city ILIKE '%' || $1 || '%' ORDER BY id`, q)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "search failed")
		return
	}
	defer rows.Close()

	var results []models.Hotel
	for rows.Next() {
		var hotel models.Hotel
		if err := rows.Scan(&hotel.ID, &hotel.Name, &hotel.City, &hotel.Country, &hotel.Description, &hotel.ImageURL); err != nil {
			writeErr(w, http.StatusInternalServerError, "could not read result row")
			return
		}
		results = append(results, hotel)
	}

	writeJSON(w, http.StatusOK, searchResponse{Query: q, Results: results})
}
