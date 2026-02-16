package tools

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"dimetron.com/automaker/pkg/automaker/client"
	automakertypes "dimetron.com/automaker/pkg/automaker/types"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var validFeatureStatuses = map[string]struct{}{
	"backlog":          {},
	"in_progress":      {},
	"waiting_approval": {},
	"verified":         {},
	"completed":        {},
	"interrupted":      {},
}

var validTaskStatuses = map[string]struct{}{
	"pending":     {},
	"in_progress": {},
	"completed":   {},
	"failed":      {},
}

type GetBoardSummaryInput struct {
	ProjectPath string `json:"projectPath,omitempty" jsonschema:"project directory path, uses AUTOMAKER_PROJECT_PATH if omitted"`
}

type GetBoardSummaryOutput struct {
	Summary string `json:"summary"`
}

func NewGetBoardSummaryHandler(c *client.AutomakerClient, defaultProject string) func(context.Context, *mcp.CallToolRequest, GetBoardSummaryInput) (*mcp.CallToolResult, GetBoardSummaryOutput, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input GetBoardSummaryInput) (*mcp.CallToolResult, GetBoardSummaryOutput, error) {
		projectPath, err := resolveProjectPath(defaultProject, input.ProjectPath)
		if err != nil {
			return nil, GetBoardSummaryOutput{}, err
		}

		features, err := c.ListFeatures(ctx, projectPath)
		if err != nil {
			return nil, GetBoardSummaryOutput{}, fmt.Errorf("list features failed: %w", err)
		}

		counts := map[string]int{}
		for _, f := range features {
			counts[normalizeStatus(f.Status)]++
		}

		var b strings.Builder
		b.WriteString(fmt.Sprintf("Board: %s\n", projectPath))
		b.WriteString(fmt.Sprintf("backlog: %d | in_progress: %d | waiting_approval: %d | verified: %d | completed: %d | interrupted: %d\n\n",
			counts["backlog"], counts["in_progress"], counts["waiting_approval"], counts["verified"], counts["completed"], counts["interrupted"],
		))
		b.WriteString("Features:\n")
		for _, f := range sortFeatures(features) {
			title := f.Title
			if title == "" {
				title = f.ID
			}
			status := normalizeStatus(f.Status)
			deps := strings.Join(f.Dependencies, ",")
			if deps == "" {
				deps = "-"
			}
			b.WriteString(fmt.Sprintf("  [%s] %q  %-16s P%d deps:[%s]\n", f.ID, title, status, normalizePriority(f.Priority), deps))
		}

		return nil, GetBoardSummaryOutput{Summary: strings.TrimSpace(b.String())}, nil
	}
}

type ListFeaturesInput struct {
	ProjectPath string `json:"projectPath,omitempty" jsonschema:"project directory path, uses AUTOMAKER_PROJECT_PATH if omitted"`
	Status      string `json:"status,omitempty" jsonschema:"filter by status: backlog,in_progress,waiting_approval,verified,completed,interrupted"`
	Category    string `json:"category,omitempty" jsonschema:"filter by category"`
	Limit       int    `json:"limit,omitempty" jsonschema:"max results (default 50)"`
}

type ListFeaturesOutput struct {
	Count    int                             `json:"count"`
	Features []automakertypes.FeatureSummary `json:"features"`
}

func NewListFeaturesHandler(c *client.AutomakerClient, defaultProject string) func(context.Context, *mcp.CallToolRequest, ListFeaturesInput) (*mcp.CallToolResult, ListFeaturesOutput, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input ListFeaturesInput) (*mcp.CallToolResult, ListFeaturesOutput, error) {
		projectPath, err := resolveProjectPath(defaultProject, input.ProjectPath)
		if err != nil {
			return nil, ListFeaturesOutput{}, err
		}

		if input.Status != "" && !isValidFeatureStatus(input.Status) {
			return nil, ListFeaturesOutput{}, fmt.Errorf("invalid status %q", input.Status)
		}

		limit := input.Limit
		if limit <= 0 {
			limit = 50
		}

		features, err := c.ListFeatures(ctx, projectPath)
		if err != nil {
			return nil, ListFeaturesOutput{}, fmt.Errorf("list features failed: %w", err)
		}

		filtered := make([]automakertypes.FeatureSummary, 0, len(features))
		for _, f := range sortFeatures(features) {
			if input.Status != "" && normalizeStatus(f.Status) != input.Status {
				continue
			}
			if input.Category != "" && f.Category != input.Category {
				continue
			}
			filtered = append(filtered, automakertypes.FeatureSummary{
				ID:           f.ID,
				Title:        f.Title,
				Status:       normalizeStatus(f.Status),
				Priority:     normalizePriority(f.Priority),
				Category:     f.Category,
				Dependencies: f.Dependencies,
				HasPlan:      f.PlanSpec != nil,
				HasError:     strings.TrimSpace(f.Error) != "",
			})
			if len(filtered) >= limit {
				break
			}
		}

		return nil, ListFeaturesOutput{
			Count:    len(filtered),
			Features: filtered,
		}, nil
	}
}

type GetFeatureInput struct {
	ProjectPath string `json:"projectPath,omitempty" jsonschema:"project directory path, uses AUTOMAKER_PROJECT_PATH if omitted"`
	FeatureID   string `json:"featureId" jsonschema:"feature ID to retrieve"`
}

type GetFeatureOutput struct {
	Feature automakertypes.Feature `json:"feature"`
}

func NewGetFeatureHandler(c *client.AutomakerClient, defaultProject string) func(context.Context, *mcp.CallToolRequest, GetFeatureInput) (*mcp.CallToolResult, GetFeatureOutput, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input GetFeatureInput) (*mcp.CallToolResult, GetFeatureOutput, error) {
		projectPath, err := resolveProjectPath(defaultProject, input.ProjectPath)
		if err != nil {
			return nil, GetFeatureOutput{}, err
		}
		if strings.TrimSpace(input.FeatureID) == "" {
			return nil, GetFeatureOutput{}, fmt.Errorf("featureId is required")
		}

		feature, err := c.GetFeature(ctx, projectPath, input.FeatureID)
		if err != nil {
			return nil, GetFeatureOutput{}, fmt.Errorf("get feature failed: %w", err)
		}
		compact := sanitizeFeature(*feature)
		return nil, GetFeatureOutput{Feature: compact}, nil
	}
}

type UpdateFeatureStatusInput struct {
	ProjectPath string `json:"projectPath,omitempty" jsonschema:"project directory path, uses AUTOMAKER_PROJECT_PATH if omitted"`
	FeatureID   string `json:"featureId" jsonschema:"feature ID to update"`
	Status      string `json:"status" jsonschema:"new status: backlog,in_progress,waiting_approval,verified,completed,interrupted"`
	Summary     string `json:"summary,omitempty" jsonschema:"brief summary of what was done"`
	Error       string `json:"error,omitempty" jsonschema:"error message if status is interrupted"`
}

type UpdateFeatureStatusOutput struct {
	Message string `json:"message"`
}

func NewUpdateFeatureStatusHandler(c *client.AutomakerClient, defaultProject string) func(context.Context, *mcp.CallToolRequest, UpdateFeatureStatusInput) (*mcp.CallToolResult, UpdateFeatureStatusOutput, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input UpdateFeatureStatusInput) (*mcp.CallToolResult, UpdateFeatureStatusOutput, error) {
		projectPath, err := resolveProjectPath(defaultProject, input.ProjectPath)
		if err != nil {
			return nil, UpdateFeatureStatusOutput{}, err
		}
		if strings.TrimSpace(input.FeatureID) == "" {
			return nil, UpdateFeatureStatusOutput{}, fmt.Errorf("featureId is required")
		}
		if !isValidFeatureStatus(input.Status) {
			return nil, UpdateFeatureStatusOutput{}, fmt.Errorf("invalid status %q", input.Status)
		}

		updates := map[string]any{"status": input.Status}
		if strings.TrimSpace(input.Summary) != "" {
			updates["summary"] = strings.TrimSpace(input.Summary)
		}
		if strings.TrimSpace(input.Error) != "" {
			updates["error"] = strings.TrimSpace(input.Error)
		}

		feature, err := c.UpdateFeature(ctx, projectPath, input.FeatureID, updates)
		if err != nil {
			return nil, UpdateFeatureStatusOutput{}, fmt.Errorf("update feature failed: %w", err)
		}
		title := feature.Title
		if title == "" {
			title = feature.ID
		}
		msg := fmt.Sprintf("Updated [%s] %q -> %s", feature.ID, title, input.Status)
		if input.Summary != "" {
			msg += "\nSummary: " + strings.TrimSpace(input.Summary)
		}
		return nil, UpdateFeatureStatusOutput{Message: msg}, nil
	}
}

type CreateFeatureInput struct {
	ProjectPath  string   `json:"projectPath,omitempty" jsonschema:"project directory path, uses AUTOMAKER_PROJECT_PATH if omitted"`
	Title        string   `json:"title" jsonschema:"feature title"`
	Description  string   `json:"description" jsonschema:"feature description/requirements"`
	Category     string   `json:"category,omitempty" jsonschema:"category grouping (default: general)"`
	Priority     int      `json:"priority,omitempty" jsonschema:"priority (1=highest, default: 5)"`
	Dependencies []string `json:"dependencies,omitempty" jsonschema:"IDs of features this depends on"`
}

type CreateFeatureOutput struct {
	Message string                 `json:"message"`
	Feature automakertypes.Feature `json:"feature"`
}

func NewCreateFeatureHandler(c *client.AutomakerClient, defaultProject string) func(context.Context, *mcp.CallToolRequest, CreateFeatureInput) (*mcp.CallToolResult, CreateFeatureOutput, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input CreateFeatureInput) (*mcp.CallToolResult, CreateFeatureOutput, error) {
		projectPath, err := resolveProjectPath(defaultProject, input.ProjectPath)
		if err != nil {
			return nil, CreateFeatureOutput{}, err
		}
		if strings.TrimSpace(input.Title) == "" {
			return nil, CreateFeatureOutput{}, fmt.Errorf("title is required")
		}
		if strings.TrimSpace(input.Description) == "" {
			return nil, CreateFeatureOutput{}, fmt.Errorf("description is required")
		}

		category := strings.TrimSpace(input.Category)
		if category == "" {
			category = "general"
		}
		priority := normalizePriority(input.Priority)

		created, err := c.CreateFeature(ctx, projectPath, map[string]any{
			"title":        strings.TrimSpace(input.Title),
			"description":  strings.TrimSpace(input.Description),
			"category":     category,
			"priority":     priority,
			"dependencies": input.Dependencies,
		})
		if err != nil {
			return nil, CreateFeatureOutput{}, fmt.Errorf("create feature failed: %w", err)
		}

		title := created.Title
		if title == "" {
			title = created.ID
		}
		msg := fmt.Sprintf("Created [%s] %q in %s (P%d)", created.ID, title, normalizeStatus(created.Status), normalizePriority(created.Priority))
		return nil, CreateFeatureOutput{
			Message: msg,
			Feature: sanitizeFeature(*created),
		}, nil
	}
}

type UpdateFeatureProgressInput struct {
	ProjectPath string `json:"projectPath,omitempty" jsonschema:"project directory path, uses AUTOMAKER_PROJECT_PATH if omitted"`
	FeatureID   string `json:"featureId" jsonschema:"feature ID"`
	TaskID      string `json:"taskId,omitempty" jsonschema:"task ID (e.g. T001) to update"`
	TaskStatus  string `json:"taskStatus,omitempty" jsonschema:"task status: pending,in_progress,completed,failed"`
	Summary     string `json:"summary,omitempty" jsonschema:"brief progress note"`
}

type UpdateFeatureProgressOutput struct {
	Message string `json:"message"`
}

func NewUpdateFeatureProgressHandler(c *client.AutomakerClient, defaultProject string) func(context.Context, *mcp.CallToolRequest, UpdateFeatureProgressInput) (*mcp.CallToolResult, UpdateFeatureProgressOutput, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input UpdateFeatureProgressInput) (*mcp.CallToolResult, UpdateFeatureProgressOutput, error) {
		projectPath, err := resolveProjectPath(defaultProject, input.ProjectPath)
		if err != nil {
			return nil, UpdateFeatureProgressOutput{}, err
		}
		if strings.TrimSpace(input.FeatureID) == "" {
			return nil, UpdateFeatureProgressOutput{}, fmt.Errorf("featureId is required")
		}
		if input.TaskStatus != "" && !isValidTaskStatus(input.TaskStatus) {
			return nil, UpdateFeatureProgressOutput{}, fmt.Errorf("invalid taskStatus %q", input.TaskStatus)
		}
		if input.TaskID == "" && strings.TrimSpace(input.Summary) == "" {
			return nil, UpdateFeatureProgressOutput{}, fmt.Errorf("provide taskId and/or summary")
		}

		feature, err := c.GetFeature(ctx, projectPath, input.FeatureID)
		if err != nil {
			return nil, UpdateFeatureProgressOutput{}, fmt.Errorf("get feature failed: %w", err)
		}

		if feature.PlanSpec == nil {
			return nil, UpdateFeatureProgressOutput{}, fmt.Errorf("feature %s has no planSpec/tasks", input.FeatureID)
		}

		updatedPlan := *feature.PlanSpec
		tasks := make([]automakertypes.ParsedTask, len(updatedPlan.Tasks))
		copy(tasks, updatedPlan.Tasks)
		updatedPlan.Tasks = tasks

		taskMessage := ""
		if input.TaskID != "" {
			updated := false
			for i := range updatedPlan.Tasks {
				if updatedPlan.Tasks[i].ID == input.TaskID {
					if input.TaskStatus != "" {
						updatedPlan.Tasks[i].Status = input.TaskStatus
					}
					updatedPlan.CurrentTaskID = input.TaskID
					taskMessage = fmt.Sprintf("Task %s %q -> %s", updatedPlan.Tasks[i].ID, updatedPlan.Tasks[i].Description, updatedPlan.Tasks[i].Status)
					updated = true
					break
				}
			}
			if !updated {
				return nil, UpdateFeatureProgressOutput{}, fmt.Errorf("task %q not found in feature %s", input.TaskID, input.FeatureID)
			}
		}

		completed := 0
		for _, t := range updatedPlan.Tasks {
			if t.Status == "completed" {
				completed++
			}
		}
		updatedPlan.TasksCompleted = completed
		updatedPlan.TasksTotal = len(updatedPlan.Tasks)

		updates := map[string]any{
			"planSpec": updatedPlan,
		}
		if strings.TrimSpace(input.Summary) != "" {
			updates["summary"] = strings.TrimSpace(input.Summary)
		}

		updatedFeature, err := c.UpdateFeature(ctx, projectPath, input.FeatureID, updates)
		if err != nil {
			return nil, UpdateFeatureProgressOutput{}, fmt.Errorf("update feature progress failed: %w", err)
		}

		title := updatedFeature.Title
		if title == "" {
			title = updatedFeature.ID
		}
		msg := fmt.Sprintf("[%s] %q", updatedFeature.ID, title)
		if taskMessage != "" {
			msg += fmt.Sprintf(" %s (%d/%d tasks done)", taskMessage, updatedPlan.TasksCompleted, updatedPlan.TasksTotal)
		}
		if strings.TrimSpace(input.Summary) != "" {
			msg += fmt.Sprintf("\nSummary: %s", strings.TrimSpace(input.Summary))
		}

		return nil, UpdateFeatureProgressOutput{Message: msg}, nil
	}
}

func resolveProjectPath(defaultProject, requested string) (string, error) {
	projectPath := strings.TrimSpace(requested)
	if projectPath == "" {
		projectPath = strings.TrimSpace(defaultProject)
	}
	if projectPath == "" {
		return "", fmt.Errorf("projectPath is required (set AUTOMAKER_PROJECT_PATH or pass it explicitly)")
	}
	return projectPath, nil
}

func sanitizeFeature(f automakertypes.Feature) automakertypes.Feature {
	f.DescriptionHistory = nil
	f.ImagePaths = nil
	f.TextFilePaths = nil
	return f
}

func isValidFeatureStatus(status string) bool {
	_, ok := validFeatureStatuses[status]
	return ok || strings.HasPrefix(status, "pipeline_")
}

func isValidTaskStatus(status string) bool {
	_, ok := validTaskStatuses[status]
	return ok
}

func normalizeStatus(status string) string {
	s := strings.TrimSpace(status)
	if s == "" {
		return "backlog"
	}
	return s
}

func normalizePriority(priority int) int {
	if priority <= 0 {
		return 5
	}
	return priority
}

func sortFeatures(features []automakertypes.Feature) []automakertypes.Feature {
	out := make([]automakertypes.Feature, len(features))
	copy(out, features)
	sort.SliceStable(out, func(i, j int) bool {
		pi := normalizePriority(out[i].Priority)
		pj := normalizePriority(out[j].Priority)
		if pi != pj {
			return pi < pj
		}
		return out[i].ID < out[j].ID
	})
	return out
}
