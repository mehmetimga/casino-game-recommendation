package vector

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/casino/backend/internal/config"
	"github.com/casino/backend/internal/models"
)

// QdrantClient handles communication with Qdrant vector database
type QdrantClient struct {
	baseURL         string
	CollectionGames string
	CollectionUsers string
	VectorName      string
	httpClient      *http.Client
}

// NewQdrantClient creates a new Qdrant client
func NewQdrantClient(cfg config.QdrantConfig) (*QdrantClient, error) {
	return &QdrantClient{
		baseURL:         cfg.URL,
		CollectionGames: cfg.CollectionGames,
		CollectionUsers: cfg.CollectionUsers,
		VectorName:      cfg.VectorName,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// SearchRequest represents a search request to Qdrant
type SearchRequest struct {
	Vector      []float32              `json:"vector,omitempty"`
	Positive    []string               `json:"positive,omitempty"`
	Negative    []string               `json:"negative,omitempty"`
	Filter      map[string]interface{} `json:"filter,omitempty"`
	Limit       int                    `json:"limit"`
	WithPayload bool                   `json:"with_payload"`
	WithVector  bool                   `json:"with_vector"`
	Params      map[string]interface{} `json:"params,omitempty"`
}

// SearchResponse represents a search response from Qdrant
type SearchResponse struct {
	Result []SearchResult `json:"result"`
	Status string         `json:"status"`
	Time   float64        `json:"time"`
}

// SearchResult represents a single search result
type SearchResult struct {
	ID      interface{}            `json:"id"` // Can be string or number
	Score   float64                `json:"score"`
	Payload map[string]interface{} `json:"payload"`
	Vector  interface{}            `json:"vector,omitempty"` // Can be []float32 or map[string][]float32
}

// RecommendRequest represents a recommendation request to Qdrant
type RecommendRequest struct {
	Positive    []interface{}          `json:"positive"`
	Negative    []interface{}          `json:"negative,omitempty"`
	Filter      map[string]interface{} `json:"filter,omitempty"`
	Limit       int                    `json:"limit"`
	WithPayload bool                   `json:"with_payload"`
	WithVector  bool                   `json:"with_vector"`
	Using       string                 `json:"using,omitempty"`
	Params      map[string]interface{} `json:"params,omitempty"`
}

// Search performs a vector search
func (c *QdrantClient) Search(ctx context.Context, collection string, req SearchRequest) (*SearchResponse, error) {
	url := fmt.Sprintf("%s/collections/%s/points/search", c.baseURL, collection)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("search failed with status %d: %s", resp.StatusCode, string(body))
	}

	var searchResp SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &searchResp, nil
}

// Recommend performs a recommendation query
func (c *QdrantClient) Recommend(ctx context.Context, collection string, req RecommendRequest) (*SearchResponse, error) {
	url := fmt.Sprintf("%s/collections/%s/points/recommend", c.baseURL, collection)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("recommend failed with status %d: %s", resp.StatusCode, string(body))
	}

	var searchResp SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &searchResp, nil
}

// GetPoint retrieves a single point by ID
func (c *QdrantClient) GetPoint(ctx context.Context, collection, id string) (*SearchResult, error) {
	url := fmt.Sprintf("%s/collections/%s/points/%s?with_vector=true", c.baseURL, collection, id)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("get point failed with status %d: %s", resp.StatusCode, string(body))
	}

	var response struct {
		Result SearchResult `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &response.Result, nil
}

// UpsertVector upserts a vector to the collection
func (c *QdrantClient) UpsertVector(ctx context.Context, collection string, id string, vector []float32, payload map[string]interface{}) error {
	url := fmt.Sprintf("%s/collections/%s/points", c.baseURL, collection)

	req := map[string]interface{}{
		"points": []map[string]interface{}{
			{
				"id":      id,
				"vector":  map[string]interface{}{c.VectorName: vector},
				"payload": payload,
			},
		},
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upsert failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// BuildFilter builds a filter for Qdrant queries based on user preferences and context
func (c *QdrantClient) BuildFilter(prefs *models.UserPreferences, additionalFilters map[string]interface{}) map[string]interface{} {
	must := []map[string]interface{}{}

	// Add device filter
	if len(prefs.Devices) > 0 {
		must = append(must, map[string]interface{}{
			"key": "devices",
			"match": map[string]interface{}{
				"any": prefs.Devices,
			},
		})
	}

	// Add language filter
	if len(prefs.Languages) > 0 {
		must = append(must, map[string]interface{}{
			"key": "languages",
			"match": map[string]interface{}{
				"any": prefs.Languages,
			},
		})
	}

	// Add jurisdiction filter
	if len(prefs.Jurisdictions) > 0 {
		must = append(must, map[string]interface{}{
			"key": "jurisdictions",
			"match": map[string]interface{}{
				"any": prefs.Jurisdictions,
			},
		})
	}

	// Add provider filter if specified
	if len(prefs.Providers) > 0 {
		must = append(must, map[string]interface{}{
			"key": "provider",
			"match": map[string]interface{}{
				"any": prefs.Providers,
			},
		})
	}

	// Add mechanics filter if specified
	if len(prefs.Mechanics) > 0 {
		must = append(must, map[string]interface{}{
			"key": "mechanics",
			"match": map[string]interface{}{
				"any": prefs.Mechanics,
			},
		})
	}

	// Exclude themes
	mustNot := []map[string]interface{}{}
	if len(prefs.ExcludedThemes) > 0 {
		mustNot = append(mustNot, map[string]interface{}{
			"key": "theme_tags",
			"match": map[string]interface{}{
				"any": prefs.ExcludedThemes,
			},
		})
	}

	// Add age rating filter
	must = append(must, map[string]interface{}{
		"key": "age_rating",
		"match": map[string]interface{}{
			"value": prefs.MaxAgeRating,
		},
	})

	// Add additional filters
	for key, value := range additionalFilters {
		must = append(must, map[string]interface{}{
			"key": key,
			"match": map[string]interface{}{
				"value": value,
			},
		})
	}

	filter := map[string]interface{}{
		"must": must,
	}

	if len(mustNot) > 0 {
		filter["must_not"] = mustNot
	}

	return filter
}

// ScrollPoints retrieves points by filter without vector search
func (c *QdrantClient) ScrollPoints(ctx context.Context, collection string, filter map[string]interface{}, limit int) (*SearchResponse, error) {
	url := fmt.Sprintf("%s/collections/%s/points/scroll", c.baseURL, collection)

	req := map[string]interface{}{
		"filter":       filter,
		"limit":        limit,
		"with_payload": true,
		"with_vector":  true,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("scroll failed with status %d: %s", resp.StatusCode, string(body))
	}

	var scrollResp struct {
		Result struct {
			Points []SearchResult `json:"points"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&scrollResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &SearchResponse{
		Result: scrollResp.Result.Points,
		Status: "ok",
	}, nil
}

// HealthCheck checks if Qdrant is accessible
func (c *QdrantClient) HealthCheck(ctx context.Context) error {
	url := fmt.Sprintf("%s/collections", c.baseURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("qdrant health check failed with status %d", resp.StatusCode)
	}

	return nil
}
