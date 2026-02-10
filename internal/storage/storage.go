package storage

import "web-scraper/internal/scraper"

// Storage defines the interface for storing and retrieving scraped data
type Storage interface {
	// Save stores a new scraped data record and returns its ID
	Save(data *scraper.ScrapedData) (string, error)

	// FindByURL finds a document by its URL
	FindByURL(url string) (*scraper.ScrapedData, error)

	// ListAll retrieves all scraped data with pagination
	ListAll(page, limit int) ([]scraper.ScrapedData, error)

	// Delete removes a document by URL
	Delete(url string) error

	// Close performs any necessary cleanup
	Close() error
}

// StorageType represents the type of storage to use
type StorageType string

const (
	// StorageTypeMongoDB represents MongoDB storage
	StorageTypeMongoDB StorageType = "mongodb"
	// StorageTypeFile represents file-based storage
	StorageTypeFile StorageType = "file"
)
