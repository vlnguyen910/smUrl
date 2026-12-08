package main

import (
	"log"
	"net/http"

	"github.com/vlnguyen910/smUrl/internal/config"
	"github.com/vlnguyen910/smUrl/internal/routes"
)
 
func main() {  
	if err := config.Load(".env"); err != nil {
        log.Fatal("Config error:", err)
    }
    cfg := config.Get()
	r:= routes.Setup()
	if err := http.ListenAndServe(":" + cfg.Port, r); err != nil {
		panic(err)
	}
}
