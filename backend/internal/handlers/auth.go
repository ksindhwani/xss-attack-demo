package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ksindhwani/xss/backend/internal/auth"
	"github.com/ksindhwani/xss/backend/internal/middleware"
	"github.com/ksindhwani/xss/backend/internal/models"
)

type AuthHandler struct {
	Pool      *pgxpool.Pool
	JWTSecret string
}

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Email == "" || req.Password == "" {
		writeErr(w, http.StatusBadRequest, "email and password are required")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not hash password")
		return
	}

	var id int64
	err = h.Pool.QueryRow(r.Context(),
		`INSERT INTO users (email, password_hash, display_name) VALUES ($1, $2, $3) RETURNING id`,
		req.Email, hash, req.DisplayName).Scan(&id)
	if err != nil {
		writeErr(w, http.StatusConflict, "an account with that email already exists")
		return
	}

	token, _ := auth.IssueToken(h.JWTSecret, id, "user")
	writeJSON(w, http.StatusCreated, map[string]string{"token": token})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var u models.User
	err := h.Pool.QueryRow(r.Context(),
		`SELECT id, email, password_hash, role FROM users WHERE email = $1`, req.Email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if !auth.CheckPassword(u.PasswordHash, req.Password) {
		writeErr(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	token, err := auth.IssueToken(h.JWTSecret, u.ID, u.Role)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r)
	u, err := fetchUser(r.Context(), h.Pool, userID)
	if err != nil {
		writeErr(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

type updateProfileRequest struct {
	DisplayName string `json:"displayName"`
	Website     string `json:"website"`
	Bio         string `json:"bio"`
}

// UpdateProfile is used by the "Attribute-Based XSS" and "JavaScript URI XSS"
// demos: displayName is later rendered into an HTML attribute, website into
// an <a href>, on the legacy jQuery profile page.
func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	var req updateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	userID := middleware.UserID(r)
	_, err := h.Pool.Exec(r.Context(),
		`UPDATE users SET display_name = $1, website = $2, bio = $3 WHERE id = $4`,
		req.DisplayName, req.Website, req.Bio, userID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not update profile")
		return
	}
	u, _ := fetchUser(r.Context(), h.Pool, userID)
	writeJSON(w, http.StatusOK, u)
}

func fetchUser(ctx context.Context, pool *pgxpool.Pool, id int64) (models.User, error) {
	var u models.User
	err := pool.QueryRow(ctx,
		`SELECT id, email, role, display_name, website, bio, created_at FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Email, &u.Role, &u.DisplayName, &u.Website, &u.Bio, &u.CreatedAt)
	if err == pgx.ErrNoRows {
		return u, err
	}
	return u, err
}

// GetUserPublic is used by the legacy profile page to look up any user's
// public profile fields by id (for the attribute/js-uri XSS demos).
func (h *AuthHandler) GetUserPublic(w http.ResponseWriter, r *http.Request, idParam string) {
	var u models.User
	err := h.Pool.QueryRow(r.Context(),
		`SELECT id, display_name, website, bio FROM users WHERE id = $1`, idParam,
	).Scan(&u.ID, &u.DisplayName, &u.Website, &u.Bio)
	if err != nil {
		writeErr(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, u)
}
