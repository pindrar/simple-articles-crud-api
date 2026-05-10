package main

import (
	"log"
	"net/http"

	"article-service/config"
	"article-service/internal/app"
)

func main() {
	cfg := config.Load()
	router := app.NewApp()

	addr := ":" + cfg.ServerPort
	log.Printf("Server listening on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
