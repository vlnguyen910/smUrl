package handlers

import (
	"encoding/json"
	"net/http"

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
	}

	writeJSON(w, http.StatusOK, users)
}
