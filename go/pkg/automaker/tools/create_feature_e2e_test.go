//go:build e2e

package tools

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"dimetron.com/automaker/pkg/automaker/client"
)

func TestCreateFeature_RealLocalDevServer(t *testing.T) {
	baseURL := strings.TrimSpace(os.Getenv("AUTOMAKER_URL"))
	if baseURL == "" {
		baseURL = "http://localhost:3008"
	}

	projectPath := strings.TrimSpace(os.Getenv("AUTOMAKER_PROJECT_PATH"))
	if projectPath == "" {
		projectPath = "/projects"
	}

	apiKey := strings.TrimSpace(os.Getenv("AUTOMAKER_API_KEY"))
	if apiKey == "" {
		apiKey = "411da89f-8acd-495a-85b6-a1c817dba723"
	}

	c := client.New(baseURL, apiKey)
	create := NewCreateFeatureHandler(c, projectPath)
	get := NewGetFeatureHandler(c, projectPath)

	title := fmt.Sprintf("Go Upgrade 1.25.7 e2e %d", time.Now().UnixNano())
	desc := "E2E test: verify CreateFeature works against real local dev server."

	_, created, err := create(context.Background(), nil, CreateFeatureInput{
		Title:       title,
		Description: desc,
		Category:    "e2e",
		Priority:    3,
	})
	if err != nil {
		t.Fatalf("CreateFeature returned error: %v", err)
	}
	if created.Feature.ID == "" {
		t.Fatal("expected created feature ID to be non-empty")
	}
	if created.Feature.Title != title {
		t.Fatalf("expected title %q, got %q", title, created.Feature.Title)
	}

	_, fetched, err := get(context.Background(), nil, GetFeatureInput{
		FeatureID: created.Feature.ID,
	})
	if err != nil {
		t.Fatalf("GetFeature returned error: %v", err)
	}
	if fetched.Feature.ID != created.Feature.ID {
		t.Fatalf("expected fetched feature ID %q, got %q", created.Feature.ID, fetched.Feature.ID)
	}
	if fetched.Feature.Title != title {
		t.Fatalf("expected fetched title %q, got %q", title, fetched.Feature.Title)
	}
}
