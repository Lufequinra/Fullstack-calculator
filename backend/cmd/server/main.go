// Command server starts the calculator REST API.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/example/fullstack-calculator/backend/internal/handlers"
	"github.com/example/fullstack-calculator/backend/internal/service"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	svc := service.New()
	router := handlers.NewRouter(svc)

	addr := ":" + port
	log.Printf("calculator API listening on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
