package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/vlnguyen910/smUrl/internal/models"
	"github.com/vlnguyen910/smUrl/internal/validator"
)

type RedirectHandler struct {
	DB *sqlx.DB
}

func NewRedirectHandle(db *sqlx.DB) *RedirectHandler {
	return &RedirectHandler{DB: db}
}

func (h *RedirectHandler) RedirectOriginalUrl(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if err := validator.Validate.Var(code, "required,len=7"); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid code"})
		return
	}

	query := `SELECT original_url, expires_at, status 
						FROM short_urls
						WHERE short_code = $1`
	var shortUrl models.ShortUrl
	err := h.DB.Get(&shortUrl, query, code)
	if err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "url is not exist"})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed at fetch short urls, " + err.Error()})
		return
	}

	if shortUrl.Status != models.URLStatusActive {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url is not active"})
		return
	}

	if shortUrl.ExpiresAt.Before(time.Now()) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"errror": "url is expired"})
		return
	}

	http.Redirect(w, r, shortUrl.OriginalUrl, http.StatusSeeOther)
}
