package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"web-scraper/internal/scraper"
)

// FileStorage handles storing scraped data in JSON files
type FileStorage struct {
	baseDir string
	mu      sync.Mutex
}

// NewFileStorage creates a new FileStorage instance
func NewFileStorage(baseDir string) (*FileStorage, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	return &FileStorage{
		baseDir: baseDir,
	}, nil
}

// Save saves the scraped data to a JSON file
func (s *FileStorage) Save(data *scraper.ScrapedData) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Create a safe filename from the URL
	safeURL := sanitizeFilename(data.URL)
	if safeURL == "" {
		safeURL = fmt.Sprintf("scraped_%d", time.Now().UnixNano())
	}

	// Ensure the filename is unique
	filename := filepath.Join(s.baseDir, safeURL+".json")
	if _, err := os.Stat(filename); err == nil {
		filename = filepath.Join(s.baseDir, fmt.Sprintf("%s_%d.json", safeURL, time.Now().UnixNano()))
	}

	// Set the scraped timestamp
	data.ScrapedAt = time.Now()

	// Marshal data to JSON
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal data: %w", err)
	}

	// Write to file
	if err := os.WriteFile(filename, jsonData, 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	return filename, nil
}

// FindByURL searches for a file containing data for the given URL
func (s *FileStorage) FindByURL(url string) (*scraper.ScrapedData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	safeURL := sanitizeFilename(url)
	if safeURL == "" {
		return nil, nil
	}

	// Look for files that start with the sanitized URL
	pattern := filepath.Join(s.baseDir, safeURL+"*.json")
	matches, err := filepath.Glob(pattern)
	if err != nil || len(matches) == 0 {
		return nil, nil
	}

	// Read the first matching file
	data, err := os.ReadFile(matches[0])
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var result scraper.ScrapedData
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	return &result, nil
}

// ListAll returns all scraped data with pagination
func (s *FileStorage) ListAll(page, limit int) ([]scraper.ScrapedData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	files, err := filepath.Glob(filepath.Join(s.baseDir, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	// Calculate pagination bounds
	start := (page - 1) * limit
	if start >= len(files) {
		return []scraper.ScrapedData{}, nil
	}

	end := start + limit
	if end > len(files) {
		end = len(files)
	}

	var results []scraper.ScrapedData
	for _, file := range files[start:end] {
		data, err := os.ReadFile(file)
		if err != nil {
			continue // Skip files that can't be read
		}

		var result scraper.ScrapedData
		if err := json.Unmarshal(data, &result); err == nil {
			results = append(results, result)
		}
	}

	return results, nil
}

// Delete removes a file by URL
func (fs *FileStorage) Delete(url string) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	filename := filepath.Join(fs.baseDir, sanitizeFilename(url)+".json")
	
	// Check if file exists
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return fmt.Errorf("file not found for URL: %s", url)
	}

	// Delete the file
	if err := os.Remove(filename); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// Close performs any necessary cleanup (implements Storage interface)
func (fs *FileStorage) Close() error {
	// File storage doesn't require any cleanup, but we need to implement the method
	return nil
}

// sanitizeFilename creates a safe filename from a URL
func sanitizeFilename(url string) string {
	if url == "" {
		return ""
	}

	// Basic URL cleaning - you might want to enhance this
	safe := []rune(url)
	for i, r := range safe {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			continue
		}
		safe[i] = '_'
	}

	result := string(safe)
	if len(result) > 100 { // Limit filename length
		result = result[:100]
	}

	return result
}