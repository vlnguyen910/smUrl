package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jmoiron/sqlx"
	"github.com/matthewhartstonge/argon2"
	"github.com/vlnguyen910/smUrl/internal/config"
	"github.com/vlnguyen910/smUrl/internal/models"
	"github.com/vlnguyen910/smUrl/internal/validator"
)

type AuthHandler struct {
	DB  *sqlx.DB
	cfg config.Config
}

func NewAuthHandler(db *sqlx.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{DB: db, cfg: *cfg}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Invalid request body"})
		return
	}

	if err := validator.Validate.Struct(req); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error":  "validation failed",
			"fields": validator.FormatErrors(err),
		})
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

	cfg := argon2.DefaultConfig()
	hashedPassword, err := cfg.HashEncoded([]byte(req.Password))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to hash password"})
		return
	}

	var user models.User
	query := `	INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, name, email, created_at, updated_at`

	err = h.DB.Get(&user, query, req.Name, req.Email, string(hashedPassword))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create user"})
		return
	}

	writeJSON(w, http.StatusCreated, "Register Successfully")
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := validator.Validate.Struct(req); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error":  "validation failed",
			"fields": validator.FormatErrors(err),
		})
		return
	}

	user, err := h.getUserByEmail(req.Email)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid email or password"})
		return
	}

	ok, err := argon2.VerifyEncoded([]byte(req.Password), []byte(user.PasswordHash))
	if err != nil {
		fmt.Println(user.PasswordHash)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid email or password"})
		return
	}

	token, err := h.generateToken(user)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
		return
	}

	writeJSON(w, http.StatusOK, models.LoginRespone{Token: token})
}

func (h *AuthHandler) getUserByEmail(email string) (models.User, error) {
	var user models.User
	if err := validator.Validate.Var(email, "required,email"); err != nil {
		return user, fmt.Errorf("invalid email")
	}
	query := `SELECT id, email, password_hash FROM users WHERE email = $1`
	err := h.DB.Get(&user, query, email)
	return user, err
}

func (h *AuthHandler) generateToken(user models.User) (string, error) {
	payload := jwt.MapClaims{
		"sub":   user.ID,
		"name":  user.Name,
		"email": user.Email,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
		"iat":   time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, payload)
	return token.SignedString([]byte(h.cfg.JwtSerect))
}
