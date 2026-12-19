package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/mazen160/go-random"
	"github.com/vlnguyen910/smUrl/internal/middlewares"
	"github.com/vlnguyen910/smUrl/internal/models"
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

	if req.OriginalUrl == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url is required"})
		return
	}

	if req.ExpiresAt.IsZero() {
		req.ExpiresAt = time.Now().AddDate(1, 0, 0) // default expires at 1 year later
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
	fmt.Println(userId)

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
	}
	writeJSON(w, http.StatusOK, shortUrl)
}
