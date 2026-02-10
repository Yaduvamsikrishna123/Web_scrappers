package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"

	"web-scraper/internal/api"
	"web-scraper/internal/scraper"
	"web-scraper/internal/storage"
)

// Config holds the application configuration
type Config struct {
	Server struct {
		Address string `yaml:"address"`
	} `yaml:"server"`
	Scraper struct {
		URLs          []string `yaml:"urls"`
		UserAgent     string   `yaml:"user_agent"`
		RequestTimout string   `yaml:"request_timeout"`
	} `yaml:"scraper"`
	Storage struct {
		Type     string `yaml:"type"`
		MongoDB  struct {
			URI        string `yaml:"uri"`
			Database   string `yaml:"database"`
			Collection string `yaml:"collection"`
		} `yaml:"mongodb"`
		File struct {
			Directory string `yaml:"directory"`
		} `yaml:"file"`
	} `yaml:"storage"`
}

// loadConfig loads the configuration from a YAML file and environment variables
func loadConfig(path string) (*Config, error) {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Set default values
	if cfg.Server.Address == "" {
		cfg.Server.Address = ":8080"
	}

	if cfg.Scraper.UserAgent == "" {
		cfg.Scraper.UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"
	}

	if cfg.Storage.Type == "" {
		cfg.Storage.Type = "mongodb" // Default to mongodb since we're using it
	}

	// Override MongoDB settings with environment variables if they exist
	if uri := os.Getenv("MONGODB_URI"); uri != "" {
		cfg.Storage.MongoDB.URI = uri
	}
	if db := os.Getenv("MONGODB_DATABASE"); db != "" {
		cfg.Storage.MongoDB.Database = db
	}
	if coll := os.Getenv("MONGODB_COLLECTION"); coll != "" {
		cfg.Storage.MongoDB.Collection = coll
	}

	// Set default file storage directory if using file storage
	if cfg.Storage.Type == "file" && cfg.Storage.File.Directory == "" {
		exePath, err := os.Executable()
		if err != nil {
			return nil, fmt.Errorf("failed to get executable path: %w", err)
		}
		cfg.Storage.File.Directory = filepath.Join(filepath.Dir(exePath), "data")
	}

	return &cfg, nil
}

func main() {
	// Parse command line flags
	configPath := flag.String("config", "config/config.yaml", "path to config file")
	flag.Parse()

	// Load configuration
	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	// Initialize storage
	var store storage.Storage
	switch cfg.Storage.Type {
	case "mongodb":
		mongoStore, err := storage.ConnectMongo(
			cfg.Storage.MongoDB.URI,
			cfg.Storage.MongoDB.Database,
			cfg.Storage.MongoDB.Collection,
		)
		if err != nil {
			log.Fatalf("Failed to connect to MongoDB: %v", err)
		}
		defer func() {
			if err := mongoStore.Disconnect(); err != nil {
				log.Printf("Error disconnecting from MongoDB: %v", err)
			}
		}()
		store = mongoStore

	case "file":
		fileStore, err := storage.NewFileStorage(cfg.Storage.File.Directory)
		if err != nil {
			log.Fatalf("Failed to initialize file storage: %v", err)
		}
		store = fileStore

	default:
		log.Fatalf("Unsupported storage type: %s", cfg.Storage.Type)
	}

	// Initialize scraper
	s := scraper.NewScraper().
		WithUserAgent(cfg.Scraper.UserAgent)

	// Parse request timeout
	if cfg.Scraper.RequestTimout != "" {
		timeout, err := time.ParseDuration(cfg.Scraper.RequestTimout)
		if err != nil {
			log.Printf("Invalid request timeout format, using default: %v", err)
		} else {
			s = s.WithRequestTimeout(timeout)
		}
	}

	// Create and start the API server
	server := api.NewServer(cfg.Server.Address, s, store)

	// Set up signal handling for graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Start the server in a goroutine
	go func() {
		log.Printf("Starting server on %s\n", cfg.Server.Address)
		if err := server.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	<-stop
	log.Println("Shutting down server...")

	// Create a deadline to wait for
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Error during server shutdown: %v", err)
	}

	log.Println("Server stopped")
}
