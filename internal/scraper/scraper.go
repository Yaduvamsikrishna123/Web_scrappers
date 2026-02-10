package scraper

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gocolly/colly"
	"golang.org/x/net/html"
)

// Scraper handles the web scraping operations
type Scraper struct {
	userAgent      string
	requestTimeout time.Duration
	allowedDomains []string
}

// NewScraper creates a new Scraper instance with default configuration
func NewScraper() *Scraper {
	return &Scraper{
		userAgent:      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		requestTimeout: 30 * time.Second,
	}
}

// WithUserAgent sets a custom user agent for the scraper
func (s *Scraper) WithUserAgent(ua string) *Scraper {
	s.userAgent = ua
	return s
}

// WithRequestTimeout sets the timeout for HTTP requests
func (s *Scraper) WithRequestTimeout(timeout time.Duration) *Scraper {
	s.requestTimeout = timeout
	return s
}

// WithAllowedDomains sets the allowed domains for the scraper
func (s *Scraper) WithAllowedDomains(domains []string) *Scraper {
	s.allowedDomains = domains
	return s
}

// Scrape scrapes the given URL and returns the scraped data
func (s *Scraper) Scrape(ctx context.Context, targetURL string) (*ScrapedData, error) {
	// Parse the URL to get the domain
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	// Create a new collector with configuration
	c := colly.NewCollector(
		colly.UserAgent(s.userAgent),
		colly.AllowedDomains(append(s.allowedDomains, parsedURL.Hostname())...),
		colly.Async(true),
	)

	// Set request timeout
	c.SetRequestTimeout(s.requestTimeout)

	// Limit concurrency
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Parallelism: 2,
	})

	// Create a context with timeout
	if ctx == nil {
		ctx = context.Background()
	}

	// Create a new scraped data instance
	result := &ScrapedData{
		URL:       targetURL,
		ScrapedAt: time.Now(),
	}

	// Extract title and meta description
	c.OnHTML("html", func(e *colly.HTMLElement) {
		// Get page title
		result.Title = e.ChildText("title")

		// Get meta description
		e.ForEach("meta[name=description]" , func(_ int, el *colly.HTMLElement) {
			if result.Content == "" {
				result.Content = el.Attr("content")
			}
		})

		// If no meta description, use the first paragraph
		if result.Content == "" {
			result.Content = e.ChildText("p")
		}

		// Limit content length
		if len(result.Content) > 500 {
			result.Content = result.Content[:500] + "..."
		}
	})

	// Extract images
	c.OnHTML("img[src]", func(e *colly.HTMLElement) {
		src := e.Attr("src")
		if src == "" {
			return
		}
		// Convert relative URLs to absolute
		absURL := e.Request.AbsoluteURL(src)
		if absURL != "" && !contains(result.Images, absURL) {
			result.Images = append(result.Images, absURL)
		}
	})

	// Extract links
	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		href := e.Attr("href")
		if href == "" || href == "#" || strings.HasPrefix(href, "javascript:") {
			return
		}
		// Convert relative URLs to absolute
		absURL := e.Request.AbsoluteURL(href)
		if absURL != "" && !contains(result.Links, absURL) {
			result.Links = append(result.Links, absURL)
		}
	})

	// Handle errors
	c.OnError(func(r *colly.Response, err error) {
		log.Printf("Error scraping %s: %v\n", r.Request.URL, err)
	})

	// Start scraping
	err = c.Visit(targetURL)
	if err != nil {
		return nil, fmt.Errorf("failed to visit %s: %w", targetURL, err)
	}

	// Wait for all requests to complete
	c.Wait()

	return result, nil
}

// ScrapeMultiple scrapes multiple URLs concurrently
func (s *Scraper) ScrapeMultiple(ctx context.Context, urls []string) ([]*ScrapedData, error) {
	var wg sync.WaitGroup
	results := make(chan *ScrapedData, len(urls))
	errors := make(chan error, len(urls))

	for _, u := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			data, err := s.Scrape(ctx, url)
			if err != nil {
				errors <- fmt.Errorf("error scraping %s: %w", url, err)
				return
			}
			results <- data
		}(u)
	}

	// Close channels after all goroutines finish
	go func() {
		wg.Wait()
		close(results)
		close(errors)
	}()

	// Collect results
	var scrapedData []*ScrapedData
	var errs []error

	for result := range results {
		if result != nil {
			scrapedData = append(scrapedData, result)
		}
	}

	// Check for errors
	for err := range errors {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return scrapedData, fmt.Errorf("encountered %d errors during scraping, first error: %w", len(errs), errs[0])
	}

	return scrapedData, nil
}

// contains checks if a string slice contains a specific string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// getTextContent extracts text content from HTML
func getTextContent(htmlContent string) string {
	tokenizer := html.NewTokenizer(strings.NewReader(htmlContent))
	var textContent strings.Builder

	for {
		tokenType := tokenizer.Next()
		switch tokenType {
		case html.ErrorToken:
			return textContent.String()
		case html.TextToken:
			text := strings.TrimSpace(html.UnescapeString(string(tokenizer.Text())))
			if text != "" {
				textContent.WriteString(text + " ")
			}
		}
	}
}
