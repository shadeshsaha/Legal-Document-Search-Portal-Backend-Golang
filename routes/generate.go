package routes

import (
	"encoding/json"
	"net/http"
	"strings"
)

// LegalDocument represents a legal document with title and content
type LegalDocument struct {
	ID      string `json:"_id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// SearchResponse represents the response for a search query
type SearchResponse struct {
	Document LegalDocument `json:"document"`
	Summary  string         `json:"summary"`
}

// Mock data: list of legal documents
var mockDocs = []LegalDocument{
	{
		ID: "1", 
		Title: "Freedom of Speech", 
		Content: "Every citizen has the right to freedom of speech without interference from the government.",
	},
	{
		ID: "2", 
		Title: "Contract Law", 
		Content: "A contract must have offer, acceptance, consideration, and mutual consent to be legally binding.",
	},
	{
		ID: "3", 
		Title: "Employment Law", 
		Content: "Employees have the right to a safe workplace and fair treatment under employment regulations.",
	},
}

// GET: /api/generate
// GenerateHandler handles GET requests, like: /api/generate?query=law
// w http.ResponseWriter → “Response Writer”
// r *http.Request → The “Request”

func GenerateHandler(w http.ResponseWriter, r *http.Request) {
	// Enable CORS for frontend connection
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json") // Set response type to JSON

	// Get the "query" parameter
	query := strings.ToLower(r.URL.Query().Get("query"))
	if (query == "") {
		http.Error(w, `{"error": "Query is required."}`, http.StatusBadRequest)
		return
	}

	// Store search results
	var results []SearchResponse
	
	// Loop through all documents manually using their index
	for i := 0; i < len(mockDocs); i++ {
		// Take the document at index i
		doc := mockDocs[i]

		// Convert both title and content to lowercase for case-insensitive matching
		titleLower := strings.ToLower(doc.Title)
		contentLower := strings.ToLower(doc.Content)

		// Check if the query word exists in either title or content
		if strings.Contains(titleLower, query) || strings.Contains(contentLower, query) {
			// Make a short summary of the content (max 100 chars)
			contentSummary := doc.Content
			if len(contentSummary) > 100 {
				contentSummary = contentSummary[:100] + "..."
			}

			// Append result: Add this matched document to the results list
			results = append(results, SearchResponse{
				Document: doc,
				Summary:  "Summary: " + contentSummary,
			})
		}
	}

	// If no results or matching document found, return a 404 response with a message
	if (len(results) == 0) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "No matching legal documents found."})
		return
	}

	// Send results as JSON With error handling - start
	// Create a JSON encoder that writes to the response
	encoder := json.NewEncoder(w)

	// Try to encode the 'results' slice into JSON and send it to the client
	err := encoder.Encode(results)

	// Check if encoding failed
	if (err != nil) {
		// If there was an error, send an HTTP 500 response with an error message in JSON format
		http.Error(w, `{"error": "Failed to encode results."}`, http.StatusInternalServerError)
		return // Stop further execution
	}
	// Send results as JSON With error handling - end
}
