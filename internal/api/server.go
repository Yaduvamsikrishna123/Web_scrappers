package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"web-scraper/internal/scraper"
	"web-scraper/internal/storage"
)

// Server represents the API server
type Server struct {
	scraper *scraper.Scraper
	storage storage.Storage
	server *http.Server
}

// NewServer creates a new API server instance
func NewServer(addr string, scraper *scraper.Scraper, storage storage.Storage) *Server {
	s := &Server{
		scraper: scraper,
		storage: storage,
	}

	r := mux.NewRouter()
	r.HandleFunc("/api/scrape", s.handleScrape).Methods("POST")
	r.HandleFunc("/api/results", s.handleListResults).Methods("GET")
	r.HandleFunc("/api/results/{url}", s.handleGetResult).Methods("GET")
	r.HandleFunc("/api/results/{url}", s.handleDeleteResult).Methods("DELETE")

	// Add CORS middleware
	handler := corsMiddleware(r)

	s.server = &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return s
}

// Start starts the HTTP server
func (s *Server) Start() error {
	log.Printf("Starting server on %s\n", s.server.Addr)
	return s.server.ListenAndServe()
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

// handleScrape handles the scrape request
func (s *Server) handleScrape(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URLs []string `json:"urls"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if len(req.URLs) == 0 {
		http.Error(w, "No URLs provided", http.StatusBadRequest)
		return
	}

	// Scrape URLs
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	results, err := s.scraper.ScrapeMultiple(ctx, req.URLs)
	if err != nil {
		http.Error(w, fmt.Sprintf("Scraping failed: %v", err), http.StatusInternalServerError)
		return
	}

	// Save results
	var savedResults []*scraper.ScrapedData
	for _, result := range results {
		// Check if the URL already exists
		existing, err := s.storage.FindByURL(result.URL)
		if err != nil {
			log.Printf("Error checking for existing URL %s: %v\n", result.URL, err)
			continue
		}

		if existing != nil {
			// Update existing record
			result.ID = existing.ID
			if err := s.storage.(interface{ Update(*scraper.ScrapedData) error }).Update(result); err != nil {
				log.Printf("Error updating URL %s: %v\n", result.URL, err)
				continue
			}
		} else {
			// Insert new record
			if _, err := s.storage.Save(result); err != nil {
				log.Printf("Error saving URL %s: %v\n", result.URL, err)
				continue
			}
		}

		savedResults = append(savedResults, result)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Scraping completed",
		"count":   len(savedResults),
		"results": savedResults,
	})
}

// handleListResults handles listing all scraped results with pagination
func (s *Server) handleListResults(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	switch {
	case limit > 100:
		limit = 100
	case limit <= 0:
		limit = 10
	}

	results, err := s.storage.ListAll(page, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to retrieve results: %v", err), http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"page":    page,
		"limit":   limit,
		"results": results,
	})
}

// handleGetResult handles getting a single result by URL
func (s *Server) handleGetResult(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	url := vars["url"]
	if url == "" {
		http.Error(w, "URL parameter is required", http.StatusBadRequest)
		return
	}

	result, err := s.storage.FindByURL(url)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to retrieve result: %v", err), http.StatusInternalServerError)
		return
	}

	if result == nil {
		http.NotFound(w, r)
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// handleDeleteResult handles deleting a result by URL
func (s *Server) handleDeleteResult(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	url := vars["url"]
	if url == "" {
		http.Error(w, "URL parameter is required", http.StatusBadRequest)
		return
	}

	if err := s.storage.Delete(url); err != nil {
		http.Error(w, fmt.Sprintf("Failed to delete result: %v", err), http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"message": "Result deleted successfully",
	})
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}

// corsMiddleware adds CORS headers to responses
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}