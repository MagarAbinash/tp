package params

import (
	"centroid-pricing/internal/models"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// Client defines the interface for fetching resolved params from external microservice
type Client interface {
	GetResolvedParams(ctx context.Context, accountID, symbolID int) (*models.ResolvedAccountParams, error)
}

// client implements the Client interface
type client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new params API client
func NewClient() Client {
	baseURL := os.Getenv("TRADING_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8001"
	}

	return &client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// NewClientWithURL creates a new params API client with a custom base URL
func NewClientWithURL(baseURL string) Client {
	return &client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetResolvedParams fetches resolved parameters from the external microservice
func (c *client) GetResolvedParams(ctx context.Context, accountID, symbolID int) (*models.ResolvedAccountParams, error) {
	url := fmt.Sprintf("%s/api/account/%d/symbol/%d/resolved-params", c.baseURL, accountID, symbolID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add server API key for authentication if available
	if apiKey := os.Getenv("SERVER_API_KEY"); apiKey != "" {
		req.Header.Set("X-Internal-Secret", apiKey)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var params models.ResolvedAccountParams
	if err := json.NewDecoder(resp.Body).Decode(&params); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &params, nil
}
