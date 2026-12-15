package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/vlnguyen910/smUrl/internal/models"
)

type UserHandler struct {
	DB *sqlx.DB
}

func NewUserHandler(db *sqlx.DB) *UserHandler {
	return &UserHandler{DB: db}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	var users []models.User

	query := `SELECT name, email, created_at FROM users ORDER BY created_at DESC`
	err := h.DB.Select(&users, query)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed at list users"})
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func (h *UserHandler) GetUserById(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var user models.User

	query := `SELECT name, email, created_at FROM users WHERE id = $1`
	err := h.DB.Get(&user, query, id)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "User not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed at fetch user"})
		return
	}

	writeJSON(w, http.StatusOK, user)
}
