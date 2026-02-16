package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	automakertypes "dimetron.com/automaker/pkg/automaker/types"
)

type AutomakerClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func New(baseURL, apiKey string) *AutomakerClient {
	return &AutomakerClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *AutomakerClient) post(ctx context.Context, path string, body any, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal request body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
		if strings.HasPrefix(c.apiKey, "Bearer ") {
			req.Header.Set("Authorization", c.apiKey)
		} else {
			req.Header.Set("Authorization", "Bearer "+c.apiKey)
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("automaker API error %d: %s", resp.StatusCode, string(respBody))
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("decode response body: %w", err)
	}
	return nil
}

func (c *AutomakerClient) ListFeatures(ctx context.Context, projectPath string) ([]automakertypes.Feature, error) {
	var resp automakertypes.ListFeaturesResponse
	if err := c.post(ctx, "/api/features/list", map[string]string{"projectPath": projectPath}, &resp); err != nil {
		return nil, err
	}
	if !resp.Success {
		return nil, fmt.Errorf("automaker API: %s", resp.Error)
	}
	return resp.Features, nil
}

func (c *AutomakerClient) GetFeature(ctx context.Context, projectPath, featureID string) (*automakertypes.Feature, error) {
	var resp automakertypes.GetFeatureResponse
	body := map[string]string{
		"projectPath": projectPath,
		"featureId":   featureID,
	}
	if err := c.post(ctx, "/api/features/get", body, &resp); err != nil {
		return nil, err
	}
	if !resp.Success {
		return nil, fmt.Errorf("automaker API: %s", resp.Error)
	}
	return &resp.Feature, nil
}

func (c *AutomakerClient) UpdateFeature(ctx context.Context, projectPath, featureID string, updates map[string]any) (*automakertypes.Feature, error) {
	var resp automakertypes.UpdateFeatureResponse
	body := map[string]any{
		"projectPath": projectPath,
		"featureId":   featureID,
		"updates":     updates,
	}
	if err := c.post(ctx, "/api/features/update", body, &resp); err != nil {
		return nil, err
	}
	if !resp.Success {
		return nil, fmt.Errorf("automaker API: %s", resp.Error)
	}
	return &resp.Feature, nil
}

func (c *AutomakerClient) CreateFeature(ctx context.Context, projectPath string, feature map[string]any) (*automakertypes.Feature, error) {
	var resp automakertypes.CreateFeatureResponse
	body := map[string]any{
		"projectPath": projectPath,
		"feature":     feature,
	}
	if err := c.post(ctx, "/api/features/create", body, &resp); err != nil {
		return nil, err
	}
	if !resp.Success {
		return nil, fmt.Errorf("automaker API: %s", resp.Error)
	}
	return &resp.Feature, nil
}
