package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/vlnguyen910/smUrl/internal/config"
)

func main() {  
	if err := config.Load(".env"); err != nil {
        log.Fatal("Config error:", err)
    }

    cfg := config.Get()
    log.Printf("App running on port %s", cfg.Port)

	http.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Im alive!")
	})
	http.ListenAndServe(":" + cfg.Port, nil)
}
