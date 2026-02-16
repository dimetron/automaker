package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dimetron.com/automaker/pkg/automaker/client"
)

func TestGetFeature_SanitizesHeavyFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"feature": map[string]any{
				"id":                 "F1",
				"title":              "Auth",
				"status":             "backlog",
				"descriptionHistory": []any{map[string]any{"description": "x"}},
				"imagePaths":         []any{"img.png"},
				"textFilePaths":      []any{map[string]any{"path": "a.txt", "content": "..."}}},
		})
	}))
	defer srv.Close()

	c := client.New(srv.URL, "")
	handler := NewGetFeatureHandler(c, "/tmp/project")

	_, out, err := handler(context.Background(), nil, GetFeatureInput{FeatureID: "F1"})
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if out.Feature.ID != "F1" {
		t.Fatalf("unexpected feature ID: %q", out.Feature.ID)
	}
	if out.Feature.DescriptionHistory != nil || out.Feature.ImagePaths != nil || out.Feature.TextFilePaths != nil {
		t.Fatalf("expected heavy fields to be sanitized, got %+v", out.Feature)
	}
}

func TestListFeatures_FilterByStatusAndLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"features": []map[string]any{
				{"id": "F2", "title": "Second", "status": "backlog", "priority": 2, "category": "core"},
				{"id": "F1", "title": "First", "status": "in_progress", "priority": 1, "category": "core"},
				{"id": "F3", "title": "Third", "status": "in_progress", "priority": 3, "category": "ux"},
			},
		})
	}))
	defer srv.Close()

	c := client.New(srv.URL, "")
	handler := NewListFeaturesHandler(c, "/tmp/project")

	_, out, err := handler(context.Background(), nil, ListFeaturesInput{
		Status: "in_progress",
		Limit:  1,
	})
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if out.Count != 1 {
		t.Fatalf("expected 1 result, got %d", out.Count)
	}
	if len(out.Features) != 1 || out.Features[0].ID != "F1" {
		t.Fatalf("unexpected filtered features: %+v", out.Features)
	}
}

func TestUpdateFeatureStatus_InvalidStatus(t *testing.T) {
	c := client.New("http://example.invalid", "")
	handler := NewUpdateFeatureStatusHandler(c, "/tmp/project")

	_, _, err := handler(context.Background(), nil, UpdateFeatureStatusInput{
		FeatureID: "F1",
		Status:    "nope",
	})
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
}

func TestUpdateFeatureProgress_UpdatesTaskAndCounters(t *testing.T) {
	var seenUpdate map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/features/get":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"feature": map[string]any{
					"id":    "F1",
					"title": "Auth",
					"planSpec": map[string]any{
						"version": 1,
						"tasks": []map[string]any{
							{"id": "T001", "description": "Scaffold", "status": "completed"},
							{"id": "T002", "description": "Tests", "status": "pending"},
						},
					},
				},
			})
		case "/api/features/update":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode update body: %v", err)
			}
			updatesAny, ok := body["updates"].(map[string]any)
			if !ok {
				t.Fatalf("updates not present in body: %+v", body)
			}
			seenUpdate = updatesAny
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"feature": map[string]any{"id": "F1", "title": "Auth"},
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	c := client.New(srv.URL, "")
	handler := NewUpdateFeatureProgressHandler(c, "/tmp/project")

	_, out, err := handler(context.Background(), nil, UpdateFeatureProgressInput{
		FeatureID:  "F1",
		TaskID:     "T002",
		TaskStatus: "completed",
		Summary:    "finished tests",
	})
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if !strings.Contains(out.Message, "2/2 tasks done") {
		t.Fatalf("unexpected message: %q", out.Message)
	}
	if seenUpdate == nil {
		t.Fatal("expected update payload to be sent")
	}
	planSpec, ok := seenUpdate["planSpec"].(map[string]any)
	if !ok {
		t.Fatalf("planSpec missing from updates: %+v", seenUpdate)
	}
	if planSpec["tasksCompleted"].(float64) != 2 {
		t.Fatalf("expected tasksCompleted=2, got %+v", planSpec["tasksCompleted"])
	}
	if planSpec["tasksTotal"].(float64) != 2 {
		t.Fatalf("expected tasksTotal=2, got %+v", planSpec["tasksTotal"])
	}
}
