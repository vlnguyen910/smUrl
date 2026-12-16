package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/matthewhartstonge/argon2"
	"github.com/vlnguyen910/smUrl/internal/models"
)

type AuthHandler struct {
	DB *sqlx.DB
}

func NewAuthHandler(db *sqlx.DB) *AuthHandler {
	return &AuthHandler{DB: db}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Invalid request body"})
		return
	}

	if req.Name == "" || req.Email == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name, email and password is required"})
		return
	}

	existUser, err := h.getUserByEmail(req.Email)
	if err != nil && err != sql.ErrNoRows {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if (existUser != models.User{}) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "This email is already registered"})
		return
	}

	if len(req.Password) < 6 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Password length must 8 charaters or above"})
		return
	}

	cfg := argon2.DefaultConfig()
	hashedPassword, err := cfg.Hash([]byte(req.Password), nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to hash password"})
		return
	}

	var user models.User
	query := `	INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, name, email, created_at, updated_at`

	err = h.DB.Get(&user, query, req.Name, req.Email, string(hashedPassword.Encode()))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create user"})
		return
	}

	writeJSON(w, http.StatusCreated, "Register Successfully")
}

func (h *AuthHandler) getUserByEmail(email string) (models.User, error) {
	query := `SELECT id, email FROM users WHERE email = $1`
	var user models.User
	err := h.DB.Get(&user, query, email)
	return user, err
}
