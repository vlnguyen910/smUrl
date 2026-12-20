package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/vlnguyen910/smUrl/internal/config"
	"github.com/vlnguyen910/smUrl/internal/db"
	"github.com/vlnguyen910/smUrl/internal/handlers"
	"github.com/vlnguyen910/smUrl/internal/routes"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Config error: %v\n", err)
		os.Exit(1)
	}
	database, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		fmt.Printf("Failed to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	usersHandler := handlers.NewUserHandler(database)
	authHandler := handlers.NewAuthHandler(database, cfg)
	urlHandler := handlers.NewUrlHandler(database)
	redirectHandler := handlers.NewRedirectHandle(database)
	r := routes.Setup(usersHandler, authHandler, urlHandler, redirectHandler, cfg)
	fmt.Printf("Server is running at port%s", cfg.ServerAddress())

	if err := http.ListenAndServe(cfg.ServerAddress(), r); err != nil {
		panic(err)
	}
}
