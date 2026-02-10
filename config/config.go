package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// SiteConfig holds configuration for a specific website
type SiteConfig struct {
	Enabled    bool              `yaml:"enabled"`
	BaseURL    string            `yaml:"base_url"`
	SearchPath string            `yaml:"search_path"`
	Selectors  map[string]string `yaml:"selectors"`
}

// Config holds the application configuration
type Config struct {
	Server   ServerConfig            `yaml:"server"`
	Scrapers map[string]SiteConfig   `yaml:"scrapers"`
	Storage  StorageConfig          `yaml:"storage"`
	Settings map[string]interface{} `yaml:"settings"`
}

type ServerConfig struct {
	Address string `yaml:"address"`
}

type StorageConfig struct {
	Type     string            `yaml:"type"`
	MongoDB  MongoDBConfig     `yaml:"mongodb"`
	File     FileStorageConfig `yaml:"file"`
}

type MongoDBConfig struct {
	URI        string `yaml:"uri"`
	Database   string `yaml:"database"`
	Collection string `yaml:"collection"`
}

type FileStorageConfig struct {
	Directory string `yaml:"directory"`
}

// LoadConfig loads the configuration from a YAML file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Replace environment variables
	expanded := os.ExpandEnv(string(data))

	var cfg Config
	if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Set defaults
	if cfg.Server.Address == "" {
		cfg.Server.Address = ":8080"
	}

	if cfg.Storage.Type == "" {
		cfg.Storage.Type = "mongodb"
	}

	if cfg.Storage.File.Directory == "" {
		exePath, err := os.Executable()
		if err != nil {
			return nil, fmt.Errorf("failed to get executable path: %w", err)
		}
		cfg.Storage.File.Directory = filepath.Join(filepath.Dir(exePath), "data")
	}

	// Ensure data directory exists
	if cfg.Storage.Type == "file" {
		if err := os.MkdirAll(cfg.Storage.File.Directory, 0755); err != nil {
			return nil, fmt.Errorf("failed to create data directory: %w", err)
		}
	}

	return &cfg, nil
}

// GetRequestTimeout returns the request timeout duration
func (c *Config) GetRequestTimeout() time.Duration {
	timeout := "30s"
	if t, ok := c.Settings["request_timeout"].(string); ok && t != "" {
		timeout = t
	}
	duration, _ := time.ParseDuration(timeout)
	if duration == 0 {
		duration = 30 * time.Second
	}
	return duration
}

// GetUserAgent returns the user agent string
func (c *Config) GetUserAgent() string {
	if ua, ok := c.Settings["user_agent"].(string); ok && ua != "" {
		return ua
	}
	return "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"
}

// GetMaxConcurrent returns the maximum number of concurrent scrapers
func (c *Config) GetMaxConcurrent() int {
	if max, ok := c.Settings["max_concurrent"].(int); ok && max > 0 {
		return max
	}
	return 5
}

// GetRateLimit returns the rate limit (requests per second)
func (c *Config) GetRateLimit() int {
	if limit, ok := c.Settings["rate_limit"].(int); ok && limit > 0 {
		return limit
	}
	return 2
}
