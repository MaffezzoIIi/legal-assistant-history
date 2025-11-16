package main

import (
	"log"
	"net/http"

	"legal-assistant-history/internal/api"
	"legal-assistant-history/internal/db"

	"github.com/gorilla/mux"
)

func main() {
	err := db.Connect()
	if err != nil {
		log.Fatalf("Could not connect to the database: %v", err)
	}

	router := mux.NewRouter()
	api.RegisterRoutes(router)

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("Could not start server: %v", err)
	}
}
