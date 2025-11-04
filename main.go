package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"legal-backend/routes"
)

func main() {
	router := mux.NewRouter()

	// Register routes
	router.HandleFunc("/api/generate", routes.GenerateHandler).Methods("GET")

	// Enable CORS for frontend access
	handler := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type"},
	}).Handler(router)

	port := "4000"
	fmt.Printf("✅ Backend running on port: http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
