package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/mazen160/go-random"
	"github.com/vlnguyen910/smUrl/internal/middlewares"
	"github.com/vlnguyen910/smUrl/internal/models"
	"github.com/vlnguyen910/smUrl/internal/validator"
)

type UrlHandler struct {
	DB *sqlx.DB
}

func NewUrlHandler(db *sqlx.DB) *UrlHandler {
	return &UrlHandler{DB: db}
}

const BASE_URL = "http://localhost:8080/"

func (h *UrlHandler) CreateShortUrl(w http.ResponseWriter, r *http.Request) {
	var req models.CreateShortUrlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "invalid request body, requries: originalUrl, expiresAt"})
		return
	}

	if err := validator.Validate.Struct(req); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error":  "validation failed",
			"fields": validator.FormatErrors(err),
		})
		return
	}

	if req.ExpiresAt.IsZero() {
		req.ExpiresAt = time.Now().AddDate(1, 0, 0)
	}

	shortCode, err := random.String(7)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed at create short code"})
		return
	}

	userId := middlewares.GetUserID(r.Context())
	if userId == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "login is required"})
		return
	}

	var shortUrl models.ShortUrl
	query := `INSERT INTO short_urls (user_id, short_code, original_url, expires_at)
						VALUES ($1, $2, $3, $4)
						RETURNING short_code, expires_at, status`
	err = h.DB.Get(&shortUrl, query, userId, shortCode, req.OriginalUrl, req.ExpiresAt)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed at create short url " + err.Error()})
		return
	}

	NewShortUrl := BASE_URL + shortUrl.ShortCode
	writeJSON(w, http.StatusCreated, models.CreateShortUrlRespone{
		ShortCode: shortUrl.ShortCode,
		ShortUrl:  NewShortUrl,
		ExpiresAt: shortUrl.ExpiresAt,
		Status:    shortUrl.Status,
	})
}

func (h *UrlHandler) GetUrlByCode(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if err := validator.Validate.Var(code, "len=6"); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid code"})
		return
	}

	var shortUrl models.ShortUrl
	query := `SELECT * FROM short_urls WHERE short_code = $1`
	if err := h.DB.Get(&shortUrl, query, code); err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Url is not found"})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed at fetch short url, " + err.Error()})
		return
	}
	ownerId := middlewares.GetUserID(r.Context())
	if shortUrl.UserId != ownerId {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "you have no authorized for this"})
		return
	}
	writeJSON(w, http.StatusOK, shortUrl)
}

func (h *UrlHandler) UpdateShortUrl(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if err := validator.Validate.Var(code, "len=6"); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid code"})
		return
	}

	var req models.UpdateShortUrlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "invalid request"})
		return
	}

	if err := validator.Validate.Struct(req); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error":  "validation failed",
			"fields": validator.FormatErrors(err),
		})
		return
	}

	if req.Status == "" || req.ExpiresAt.IsZero() {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "status and expiresAt is required"})
		return
	}

	query := `UPDATE short_urls 
						SET status = $1, expires_at = $2
						WHERE short_code = $3
						RETURNING short_code, original_url, status, expires_at`
	result, err := h.DB.Exec(query, req.Status, req.ExpiresAt, code)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed at update short url, " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "shorten url not found"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *UrlHandler) DeleteShortUrl(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if err := validator.Validate.Var(code, "required,len=7"); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid code"})
		return
	}

	query := "DELETE FROM short_urls WHERE short_code = $1"
	result, err := h.DB.Exec(query, code)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete short url"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "shorten url not found"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
