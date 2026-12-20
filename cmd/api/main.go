package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/vlnguyen910/smUrl/internal/config"
	"github.com/vlnguyen910/smUrl/internal/db"
	"github.com/vlnguyen910/smUrl/internal/handlers"
	"github.com/vlnguyen910/smUrl/internal/logger"
	"github.com/vlnguyen910/smUrl/internal/routes"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		os.Stderr.WriteString("Config error: " + err.Error() + "\n")
		os.Stderr.WriteString("See .env.example for required variables.\n")
		os.Exit(1)
	}

	logger.Setup(cfg.Env)
	slog.Info("starting server",
		slog.String("env", cfg.Env),
		slog.String("port", cfg.Port),
	)

	database, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		slog.Error("failed to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer database.Close()

	usersHandler := handlers.NewUserHandler(database)
	authHandler := handlers.NewAuthHandler(database, cfg)
	urlHandler := handlers.NewUrlHandler(database)
	redirectHandler := handlers.NewRedirectHandle(database)
	r := routes.Setup(usersHandler, authHandler, urlHandler, redirectHandler, cfg)
	slog.Info("server ready", slog.String("address", "http://localhost:"+cfg.Port))

	if err := http.ListenAndServe(cfg.ServerAddress(), r); err != nil {
		slog.Error("server failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
