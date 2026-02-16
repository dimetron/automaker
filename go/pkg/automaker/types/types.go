package types

import "encoding/json"

type ParsedTask struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	FilePath    string `json:"filePath,omitempty"`
	Phase       string `json:"phase,omitempty"`
	Status      string `json:"status"`
}

type PlanSpec struct {
	Status         string       `json:"status,omitempty"`
	Content        string       `json:"content,omitempty"`
	Version        int          `json:"version,omitempty"`
	GeneratedAt    string       `json:"generatedAt,omitempty"`
	ApprovedAt     string       `json:"approvedAt,omitempty"`
	ReviewedByUser bool         `json:"reviewedByUser,omitempty"`
	TasksCompleted int          `json:"tasksCompleted,omitempty"`
	TasksTotal     int          `json:"tasksTotal,omitempty"`
	CurrentTaskID  string       `json:"currentTaskId,omitempty"`
	Tasks          []ParsedTask `json:"tasks,omitempty"`
}

type Feature struct {
	ID                 string            `json:"id"`
	Title              string            `json:"title,omitempty"`
	Category           string            `json:"category,omitempty"`
	Description        string            `json:"description,omitempty"`
	Status             string            `json:"status,omitempty"`
	Priority           int               `json:"priority,omitempty"`
	Dependencies       []string          `json:"dependencies,omitempty"`
	Spec               string            `json:"spec,omitempty"`
	Model              string            `json:"model,omitempty"`
	BranchName         string            `json:"branchName,omitempty"`
	Error              string            `json:"error,omitempty"`
	Summary            string            `json:"summary,omitempty"`
	StartedAt          string            `json:"startedAt,omitempty"`
	PlanSpec           *PlanSpec         `json:"planSpec,omitempty"`
	SkipTests          bool              `json:"skipTests,omitempty"`
	DescriptionHistory []json.RawMessage `json:"descriptionHistory,omitempty"`
	ImagePaths         []json.RawMessage `json:"imagePaths,omitempty"`
	TextFilePaths      []json.RawMessage `json:"textFilePaths,omitempty"`
}

type FeatureSummary struct {
	ID           string   `json:"id"`
	Title        string   `json:"title,omitempty"`
	Status       string   `json:"status,omitempty"`
	Priority     int      `json:"priority,omitempty"`
	Category     string   `json:"category,omitempty"`
	Dependencies []string `json:"dependencies,omitempty"`
	HasPlan      bool     `json:"hasPlan"`
	HasError     bool     `json:"hasError"`
}

type ListFeaturesResponse struct {
	Success  bool      `json:"success"`
	Features []Feature `json:"features"`
	Error    string    `json:"error,omitempty"`
}

type GetFeatureResponse struct {
	Success bool    `json:"success"`
	Feature Feature `json:"feature"`
	Error   string  `json:"error,omitempty"`
}

type UpdateFeatureResponse struct {
	Success bool    `json:"success"`
	Feature Feature `json:"feature"`
	Error   string  `json:"error,omitempty"`
}

type CreateFeatureResponse struct {
	Success bool    `json:"success"`
	Feature Feature `json:"feature"`
	Error   string  `json:"error,omitempty"`
}
