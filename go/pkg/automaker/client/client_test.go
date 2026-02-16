package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAutomakerClient_ListFeatures(t *testing.T) {
	var gotAPIKey string
	var gotAuth string
	var gotProjectPath string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/features/list" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		gotAPIKey = r.Header.Get("X-API-Key")
		gotAuth = r.Header.Get("Authorization")

		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		gotProjectPath = body["projectPath"]

		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"features": []map[string]any{
				{"id": "F1", "title": "Feature 1", "status": "backlog", "priority": 1},
			},
		})
	}))
	defer srv.Close()

	c := New(srv.URL, "secret")
	features, err := c.ListFeatures(context.Background(), "/tmp/project")
	if err != nil {
		t.Fatalf("ListFeatures returned error: %v", err)
	}
	if gotAPIKey != "secret" {
		t.Fatalf("expected x-api-key header, got %q", gotAPIKey)
	}
	if gotAuth != "Bearer secret" {
		t.Fatalf("expected authorization header, got %q", gotAuth)
	}
	if gotProjectPath != "/tmp/project" {
		t.Fatalf("expected project path to be sent, got %q", gotProjectPath)
	}
	if len(features) != 1 || features[0].ID != "F1" {
		t.Fatalf("unexpected features response: %+v", features)
	}
}

func TestAutomakerClient_ListFeatures_WithBearerAPIKey(t *testing.T) {
	var gotAPIKey string
	var gotAuth string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAPIKey = r.Header.Get("X-API-Key")
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success":  true,
			"features": []map[string]any{},
		})
	}))
	defer srv.Close()

	c := New(srv.URL, "Bearer token-123")
	_, err := c.ListFeatures(context.Background(), "/tmp/project")
	if err != nil {
		t.Fatalf("ListFeatures returned error: %v", err)
	}
	if gotAPIKey != "Bearer token-123" {
		t.Fatalf("expected x-api-key header to preserve value, got %q", gotAPIKey)
	}
	if gotAuth != "Bearer token-123" {
		t.Fatalf("expected authorization header to preserve bearer prefix, got %q", gotAuth)
	}
}

func TestAutomakerClient_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusBadRequest)
	}))
	defer srv.Close()

	c := New(srv.URL, "")
	_, err := c.ListFeatures(context.Background(), "/tmp/project")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "automaker API error 400") {
		t.Fatalf("unexpected error: %v", err)
	}
}
