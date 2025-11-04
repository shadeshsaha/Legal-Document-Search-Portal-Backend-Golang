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
	// Create a new Gorilla Mux router
	router := mux.NewRouter()

	// Register the /api/generate route/routes:
	router.HandleFunc("/api/generate", routes.GenerateHandler).Methods("GET")

	// Enable CORS so frontend (React) can access this backend
	corsHandler := cors.New(cors.Options{
		AllowedOrigins: []string{"*"}, // Allow requests from all origins
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type"},
	}).Handler(router)

	// Define server port
	port := "4000"
	fmt.Printf("✅ Backend running on port: http://localhost:%s\n", port)
	
	// Start the server
	err := http.ListenAndServe(":"+port, corsHandler)
	if (err != nil) {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
