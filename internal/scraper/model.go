package scraper

import (
	"time"
)

// ScrapedData represents the data structure for scraped content
type ScrapedData struct {
	ID          string    `bson:"_id,omitempty" json:"id,omitempty"`
	URL         string    `bson:"url" json:"url"`
	Title       string    `bson:"title" json:"title"`
	Content     string    `bson:"content" json:"content"`
	Images      []string  `bson:"images,omitempty" json:"images,omitempty"`
	Links       []string  `bson:"links,omitempty" json:"links,omitempty"`
	ScrapedAt   time.Time `bson:"scraped_at" json:"scraped_at"`
}

// Config holds the configuration for the scraper
type Config struct {
	URLs []string `yaml:"urls"`
}