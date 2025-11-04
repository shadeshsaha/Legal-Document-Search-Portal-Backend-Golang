package routes

import (
	"encoding/json"
	"net/http"
	"strings"
)

// LegalDocument represents a mock document structure
type LegalDocument struct {
	ID      string `json:"_id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// Response structure
type SearchResponse struct {
	Document LegalDocument `json:"document"`
	Summary  string         `json:"summary"`
}

// Mock data
var mockDocs = []LegalDocument{
	{"1", "Freedom of Speech", "Every citizen has the right to freedom of speech without interference from the government."},
	{"2", "Contract Law", "A contract must have offer, acceptance, consideration, and mutual consent to be legally binding."},
	{"3", "Employment Law", "Employees have the right to a safe workplace and fair treatment under employment regulations."},
}

// GET /api/generate
func GenerateHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	if query == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Query is required."})
		return
	}

	query = strings.ToLower(query)
	var results []SearchResponse

	for _, doc := range mockDocs {
		if strings.Contains(strings.ToLower(doc.Title), query) ||
			strings.Contains(strings.ToLower(doc.Content), query) {

			summary := "Summary: " + doc.Content
			if len(doc.Content) > 100 {
				summary = summary[:100] + "..."
			}

			results = append(results, SearchResponse{
				Document: doc,
				Summary:  summary,
			})
		}
	}

	if len(results) == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "No matching legal documents found."})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
