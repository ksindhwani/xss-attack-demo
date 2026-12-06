package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ksindhwani/xss/backend/internal/models"
)

type HotelHandler struct {
	Pool *pgxpool.Pool
}

func (h *HotelHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Pool.Query(r.Context(), `SELECT id, name, city, country, description, image_url FROM hotels ORDER BY id`)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not load hotels")
		return
	}
	defer rows.Close()

	var hotels []models.Hotel
	for rows.Next() {
		var hotel models.Hotel
		if err := rows.Scan(&hotel.ID, &hotel.Name, &hotel.City, &hotel.Country, &hotel.Description, &hotel.ImageURL); err != nil {
			writeErr(w, http.StatusInternalServerError, "could not read hotel row")
			return
		}
		hotels = append(hotels, hotel)
	}
	writeJSON(w, http.StatusOK, hotels)
}

func (h *HotelHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid hotel id")
		return
	}
	var hotel models.Hotel
	err = h.Pool.QueryRow(r.Context(),
		`SELECT id, name, city, country, description, image_url FROM hotels WHERE id = $1`, id,
	).Scan(&hotel.ID, &hotel.Name, &hotel.City, &hotel.Country, &hotel.Description, &hotel.ImageURL)
	if err != nil {
		writeErr(w, http.StatusNotFound, "hotel not found")
		return
	}
	writeJSON(w, http.StatusOK, hotel)
}
