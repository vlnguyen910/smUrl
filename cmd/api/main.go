package main

import (
	"fmt"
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
		fmt.Fprintf(os.Stderr, "Config error: %s\n", err.Error())
		fmt.Fprintln(os.Stderr, "See .env.example for required variables.")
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
	defer func() {
		if err := database.Close(); err != nil {
			slog.Error("failed to close database", slog.String("error", err.Error()))
		}
	}()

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
