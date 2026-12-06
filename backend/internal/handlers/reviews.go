package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ksindhwani/xss/backend/internal/middleware"
	"github.com/ksindhwani/xss/backend/internal/models"
)

type ReviewHandler struct {
	Pool *pgxpool.Pool
}

type createReviewRequest struct {
	Rating       int    `json:"rating"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	PhotoCaption string `json:"photoCaption"`
}

const reviewSelectCols = `
	r.id, r.hotel_id, r.user_id, u.display_name, r.rating, r.title, r.body, r.status, r.photo_caption, r.created_at
`

func scanReview(row interface{ Scan(dest ...any) error }) (models.Review, error) {
	var rv models.Review
	err := row.Scan(&rv.ID, &rv.HotelID, &rv.UserID, &rv.AuthorName, &rv.Rating, &rv.Title, &rv.Body, &rv.Status, &rv.PhotoCaption, &rv.CreatedAt)
	return rv, err
}

// ListForHotel is the PUBLIC review listing for a hotel. Everyone -- logged
// in or not -- sees every VISIBLE review here. This is the Stored XSS (#2)
// surface: a malicious review saved here fires for every single visitor.
func (h *ReviewHandler) ListForHotel(w http.ResponseWriter, r *http.Request) {
	hotelID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid hotel id")
		return
	}
	rows, err := h.Pool.Query(r.Context(),
		`SELECT `+reviewSelectCols+` FROM reviews r JOIN users u ON u.id = r.user_id
		 WHERE r.hotel_id = $1 AND r.status = 'visible' ORDER BY r.created_at DESC`, hotelID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not load reviews")
		return
	}
	defer rows.Close()

	var reviews []models.Review
	for rows.Next() {
		rv, err := scanReview(rows)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "could not read review row")
			return
		}
		reviews = append(reviews, rv)
	}
	writeJSON(w, http.StatusOK, reviews)
}

func (h *ReviewHandler) Create(w http.ResponseWriter, r *http.Request) {
	hotelID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid hotel id")
		return
	}
	var req createReviewRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Rating < 1 || req.Rating > 5 {
		writeErr(w, http.StatusBadRequest, "rating must be between 1 and 5")
		return
	}
	userID := middleware.UserID(r)

	var id int64
	err = h.Pool.QueryRow(r.Context(),
		`INSERT INTO reviews (hotel_id, user_id, rating, title, body, photo_caption)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		hotelID, userID, req.Rating, req.Title, req.Body, req.PhotoCaption).Scan(&id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not save review")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

// Mine returns the current user's own reviews, any status.
func (h *ReviewHandler) Mine(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r)
	rows, err := h.Pool.Query(r.Context(),
		`SELECT `+reviewSelectCols+` FROM reviews r JOIN users u ON u.id = r.user_id
		 WHERE r.user_id = $1 ORDER BY r.created_at DESC`, userID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not load your reviews")
		return
	}
	defer rows.Close()

	var reviews []models.Review
	for rows.Next() {
		rv, err := scanReview(rows)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "could not read review row")
			return
		}
		reviews = append(reviews, rv)
	}
	writeJSON(w, http.StatusOK, reviews)
}

// Delete lets a user delete only their OWN review. Admins use the separate
// /api/admin/reviews/:id route, which can delete anyone's.
func (h *ReviewHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid review id")
		return
	}
	userID := middleware.UserID(r)
	tag, err := h.Pool.Exec(r.Context(), `DELETE FROM reviews WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not delete review")
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, http.StatusForbidden, "you can only delete your own reviews")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

// Report flips a review to "reported": it disappears from the public page
// and appears only in the admin moderation queue. This is the trigger for
// Blind XSS (#5) -- the payload fires only once a privileged user opens it.
func (h *ReviewHandler) Report(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid review id")
		return
	}
	_, err = h.Pool.Exec(r.Context(), `UPDATE reviews SET status = 'reported' WHERE id = $1`, id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not report review")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"reported": true})
}
