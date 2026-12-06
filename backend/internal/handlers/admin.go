package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ksindhwani/xss/backend/internal/models"
	"github.com/ksindhwani/xss/backend/internal/vulnlab"
)

type AdminHandler struct {
	Pool  *pgxpool.Pool
	Flags *vulnlab.Store
}

// AllReviews returns every review, any status, for the admin moderation
// panel (React). This is the privileged view where Blind XSS (#5) detonates.
func (h *AdminHandler) AllReviews(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Pool.Query(r.Context(), `SELECT `+reviewSelectCols+` FROM reviews r JOIN users u ON u.id = r.user_id ORDER BY r.created_at DESC`)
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

func (h *AdminHandler) DeleteReview(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid review id")
		return
	}
	_, err = h.Pool.Exec(r.Context(), `DELETE FROM reviews WHERE id = $1`, id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not delete review")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

// ExportHTML builds an HTML report of every review. This is the Second-Order
// XSS (#11) surface: a review body that renders safely (escaped) on the
// public page can still be unsafe here if this handler isn't careful.
//
// VULNERABLE path: raw string concatenation -- whatever is in `body` lands
// in the HTML byte-for-byte.
// FIXED path (TODO): use Go's html/template, which auto-escapes values
// substituted into {{ }}. The template and its use are already wired below;
// you only need to swap which branch runs.
func (h *AdminHandler) ExportHTML(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Pool.Query(r.Context(),
		`SELECT r.title, r.body, u.display_name FROM reviews r JOIN users u ON u.id = r.user_id ORDER BY r.created_at DESC`)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not load reviews")
		return
	}
	defer rows.Close()

	type row struct{ Title, Body, Author string }
	var items []row
	for rows.Next() {
		var it row
		if err := rows.Scan(&it.Title, &it.Body, &it.Author); err != nil {
			writeErr(w, http.StatusInternalServerError, "could not read review row")
			return
		}
		items = append(items, it)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if h.Flags.Enabled(vulnlab.SecondOrderXSS) {
		// VULNERABLE: naive string concatenation, no escaping at all.
		var sb strings.Builder
		sb.WriteString("<html><body><h1>Review export</h1>")
		for _, it := range items {
			sb.WriteString(fmt.Sprintf("<div class='review'><h3>%s</h3><p><i>by %s</i></p><p>%s</p></div>", it.Title, it.Author, it.Body))
		}
		sb.WriteString("</body></html>")
		_, _ = w.Write([]byte(sb.String()))
		return
	}

	// TODO(you): this is the fixed path. It's already using html/template,
	// which escapes {{ .Title }}, {{ .Author }}, {{ .Body }} automatically.
	// Nothing else to change here -- flipping the flag is the fix for #11.
	tmpl := template.Must(template.New("export").Parse(`
		<html><body><h1>Review export</h1>
		{{range .}}
			<div class="review"><h3>{{.Title}}</h3><p><i>by {{.Author}}</i></p><p>{{.Body}}</p></div>
		{{end}}
		</body></html>
	`))
	_ = tmpl.Execute(w, items)
}
