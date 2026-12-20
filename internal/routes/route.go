package routes

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimdw "github.com/go-chi/chi/v5/middleware"
	"github.com/vlnguyen910/smUrl/internal/config"
	"github.com/vlnguyen910/smUrl/internal/handlers"
	"github.com/vlnguyen910/smUrl/internal/middlewares"
)

func Setup(usersHandler *handlers.UserHandler, authHandler *handlers.AuthHandler, urlHandler *handlers.UrlHandler, redirectHandler *handlers.RedirectHandler, cfg *config.Config) chi.Router {
	r := chi.NewRouter()

	r.Use(middlewares.RequestID)
	r.Use(middlewares.RequestLogger)
	r.Use(chimdw.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
			slog.Error("failed to encode health response", slog.String("error", err.Error()))
		}
	})

	r.Get("/{code}", redirectHandler.RedirectOriginalUrl)

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middlewares.NewJWTAuth(cfg).Handler)

		r.Route("/users", func(r chi.Router) {
			r.Get("/", usersHandler.ListUsers)
			r.Get("/{id}", usersHandler.GetUserById)
		})

		r.Route("/url", func(r chi.Router) {
			r.Post("/", urlHandler.CreateShortUrl)
			r.Get("/{code}", urlHandler.GetUrlByCode)
			r.Put("/{code}", urlHandler.UpdateShortUrl)
			r.Delete("/{code}", urlHandler.DeleteShortUrl)
		})
	})

	return r
}
