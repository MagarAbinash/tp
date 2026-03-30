package service

import (
	"bytes"
	"centroid-pricing/internal/models"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type SymbolHistoryService interface {
	GetSymbolMinuteBars(ctx context.Context, symbol string, payload models.RequestBar) (*models.MinuteBarResponse, error)
}

type symbolHistoryService struct {
	BaseURL string
	Client  *http.Client
}

var symbolHistoryServiceInstance *symbolHistoryService

func NewSymbolHistoryService() SymbolHistoryService {
	if symbolHistoryServiceInstance != nil {
		return symbolHistoryServiceInstance
	}

	baseURL := os.Getenv("SYMBOL_HISTORY_URL")

	if baseURL == "" {
		log.Fatal("SYMBOL_HISTORY_URL must be set")
	}

	// Ensure protocol scheme is present
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "https://" + baseURL
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	res := &symbolHistoryService{
		BaseURL: baseURL,
		Client:  client,
	}

	symbolHistoryServiceInstance = res

	return res
}

func (a *symbolHistoryService) GetSymbolMinuteBars(ctx context.Context, symbol string, payload models.RequestBar) (*models.MinuteBarResponse, error) {
	url := fmt.Sprintf("%s/api/symbols/%s/history", a.BaseURL, symbol)

	reqBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal account: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("creating request failed: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	if apiKey := os.Getenv("SERVER_API_KEY"); apiKey != "" {
		req.Header.Set("X-Internal-Secret", apiKey)
	}

	resp, err := a.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get client stats: %s - %s", resp.Status, string(body))
	}

	var res models.MinuteBarResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w - body: %s", err, string(body))
	}

	return &res, nil
}
