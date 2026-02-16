# Design Doc: `automaker-tools` MCP Server (Go)

**Status**: Draft  
**Author**: automaker team  
**Date**: 2026-02-13  
**SDK**: [modelcontextprotocol/go-sdk](https://github.com/modelcontextprotocol/go-sdk) v1.3.0+

---

## 1. Problem Statement

Automaker's AI agents are instructed (via `libs/prompts/src/defaults.ts`) to use an `UpdateFeatureStatus` MCP tool to manage Kanban features during autonomous implementation. However, **this MCP server does not exist** — it is only referenced as a planned integration.

Today, features/tasks are managed exclusively through REST endpoints (`/api/features/*`) and WebSocket events (`/api/events`). Agents have no programmatic way to:

- Query the Kanban board to understand what to work on
- Report progress on tasks back to the board
- Update feature status as implementation progresses
- Create sub-features discovered during implementation

## 2. Goals

1. **Bridge the gap** between agent prompts and reality — implement the `automaker-tools` MCP server
2. **Token-optimized** — return compact responses sized for LLM context windows
3. **Minimal tool surface** — 6 tools that cover the agent workflow without overwhelming context
4. **Zero coupling** — standalone Go binary that talks to Automaker via its existing REST API
5. **Deployable anywhere** — stdio transport for local, SSE/HTTP for Docker sidecar

## 3. Non-Goals

- Replacing the existing REST API or WebSocket events
- Implementing worktree/git operations via MCP (agents already have Bash/file tools)
- Auto-mode orchestration (start/stop/verify) — that's the server's job, not the agent's
- Real-time event streaming over MCP (WebSocket handles this)

## 4. Architecture

```
┌─────────────────────────────────────────────────────────┐
│  AI Agent (Claude / Codex / Cursor)                     │
│  ┌────────────────────────────────────────────────────┐ │
│  │ Tools: Read, Write, Edit, Bash, Grep, ...          │ │
│  │        + automaker-tools MCP ◄─────────────────┐   │ │
│  └────────────────────────────────────────────────┘   │ │
└───────────────────────────────────────────────────────┘ │
                        │ stdio / SSE                     │
                        ▼                                 │
┌──────────────────────────────────┐                      │
│  automaker-tools (Go binary)     │                      │
│  ┌────────────────────────────┐  │                      │
│  │  MCP Server (go-sdk)       │  │                      │
│  │  ├─ ListFeatures           │  │                      │
│  │  ├─ GetFeature             │  │                      │
│  │  ├─ UpdateFeatureStatus    │  │                      │
│  │  ├─ CreateFeature          │  │                      │
│  │  ├─ UpdateFeatureProgress  │  │                      │
│  │  └─ GetBoardSummary        │  │                      │
│  └────────────────────────────┘  │                      │
│  ┌────────────────────────────┐  │                      │
│  │  HTTP Client               │──┼──► Automaker Server  │
│  │  (REST API adapter)        │  │    POST /api/features/*
│  └────────────────────────────┘  │    port 3008         │
└──────────────────────────────────┘                      │
```

### 4.1 Component Placement

| Deployment | Transport | How it connects |
|---|---|---|
| **Local dev** | stdio | Agent spawns `automaker-tools` as subprocess |
| **Docker** | stdio | Bundled in server container, agent spawns it |
| **Remote** | SSE/HTTP | Runs as sidecar, agent connects via URL |

### 4.2 Configuration

All configuration via environment variables (set by Automaker when spawning):

| Variable | Required | Default | Description |
|---|---|---|---|
| `AUTOMAKER_URL` | Yes | `http://localhost:3008` | Automaker server base URL |
| `AUTOMAKER_API_KEY` | No | — | API key for authentication |
| `AUTOMAKER_PROJECT_PATH` | No | — | Default project path (avoids passing it per-call) |
| `AUTOMAKER_TRANSPORT` | No | `stdio` | Transport: `stdio`, `sse`, `http` |
| `AUTOMAKER_SSE_PORT` | No | `3009` | Port for SSE/HTTP transport |

## 5. Data Model Reference

### 5.1 Feature (source: `libs/types/src/feature.ts`)

```typescript
interface Feature {
  id: string;
  title?: string;
  category: string;           // grouping label
  description: string;        // main feature description
  status?: string;            // Kanban column
  priority?: number;          // sort order
  dependencies?: string[];    // feature IDs this depends on
  spec?: string;              // specification text
  model?: string;             // AI model to use
  branchName?: string;        // git branch for worktree
  error?: string;             // last error message
  summary?: string;           // completion summary
  startedAt?: string;         // ISO timestamp
  planSpec?: PlanSpec;        // planning mode state
  skipTests?: boolean;
}
```

### 5.2 Kanban Statuses (source: `libs/types/src/pipeline.ts`)

| Status | Column | Description |
|---|---|---|
| `backlog` | Backlog | Not yet started |
| `in_progress` | In Progress | Agent is implementing |
| `interrupted` | In Progress | Agent was stopped mid-work |
| `waiting_approval` | Waiting Approval | Implementation done, needs review |
| `verified` | Verified | Approved by user |
| `completed` | (archived) | Done and merged |
| `pipeline_*` | Custom | User-defined pipeline steps |

### 5.3 ParsedTask (sub-tasks within a feature)

```typescript
interface ParsedTask {
  id: string;          // e.g. "T001"
  description: string; // e.g. "Create user model"
  filePath?: string;   // e.g. "src/models/user.ts"
  phase?: string;      // e.g. "Phase 1: Foundation"
  status: 'pending' | 'in_progress' | 'completed' | 'failed';
}
```

## 6. MCP Tools Design

### Design Principles

1. **Compact responses** — strip `descriptionHistory`, `imagePaths`, `textFilePaths` and other verbose fields from list responses. Full detail only on `GetFeature`.
2. **Semantic names** — `UpdateFeatureStatus` matches what's already in agent prompts.
3. **Default project path** — if `AUTOMAKER_PROJECT_PATH` is set, `projectPath` becomes optional in all tools.
4. **Idempotent** — all updates are safe to retry.
5. **Structured I/O** — Go structs with `jsonschema` tags for auto-generated schemas.

---

### Tool 1: `GetBoardSummary`

**Purpose**: Token-efficient overview of the entire Kanban board. Agents call this first to orient themselves.

**Input**:
```go
type GetBoardSummaryInput struct {
    ProjectPath string `json:"projectPath,omitempty" jsonschema:"project directory path, uses AUTOMAKER_PROJECT_PATH if omitted"`
}
```

**Output** (text, ~200 tokens):
```
Board: /path/to/project
backlog: 5 | in_progress: 2 | waiting_approval: 1 | verified: 3

Features:
  [abc123] "User auth"          backlog     P1  deps:[]
  [def456] "Payment flow"       in_progress P2  deps:[abc123]
  [ghi789] "Dashboard charts"   backlog     P3  deps:[]
  ...
```

**Backend call**: `POST /api/features/list`

**Why text, not JSON**: For board summaries, a compact text table is far more token-efficient than a JSON array. Agents parse natural language better than they parse large JSON structures.

---

### Tool 2: `ListFeatures`

**Purpose**: Filtered feature list with compact JSON output. For programmatic use when the agent needs to process features.

**Input**:
```go
type ListFeaturesInput struct {
    ProjectPath string `json:"projectPath,omitempty" jsonschema:"project directory path"`
    Status      string `json:"status,omitempty"      jsonschema:"filter by status: backlog,in_progress,waiting_approval,verified,completed,interrupted"`
    Category    string `json:"category,omitempty"     jsonschema:"filter by category"`
    Limit       int    `json:"limit,omitempty"        jsonschema:"max results (default 50)"`
}
```

**Output** (JSON):
```json
{
  "count": 2,
  "features": [
    {
      "id": "abc123",
      "title": "User authentication",
      "status": "backlog",
      "priority": 1,
      "category": "auth",
      "dependencies": [],
      "hasPlan": true,
      "hasError": false
    }
  ]
}
```

**Backend call**: `POST /api/features/list` + client-side filtering

**Optimization**: Returns a compact `FeatureSummary` struct, not the full `Feature` object. Fields like `description`, `descriptionHistory`, `imagePaths`, `planSpec.content` are excluded.

---

### Tool 3: `GetFeature`

**Purpose**: Full feature detail for the feature the agent is working on.

**Input**:
```go
type GetFeatureInput struct {
    ProjectPath string `json:"projectPath,omitempty" jsonschema:"project directory path"`
    FeatureID   string `json:"featureId"             jsonschema:"feature ID to retrieve"`
}
```

**Output** (JSON): Full feature object including `description`, `spec`, `planSpec` with tasks, `dependencies`, `error`, `summary`. Excludes `descriptionHistory` and `imagePaths` (binary data is useless to agents).

**Backend call**: `POST /api/features/get`

---

### Tool 4: `UpdateFeatureStatus`

**Purpose**: The primary tool agents use to report status changes. This is the tool already referenced in `libs/prompts/src/defaults.ts`.

**Input**:
```go
type UpdateFeatureStatusInput struct {
    ProjectPath string `json:"projectPath,omitempty" jsonschema:"project directory path"`
    FeatureID   string `json:"featureId"             jsonschema:"feature ID to update"`
    Status      string `json:"status"                jsonschema:"new status: backlog,in_progress,waiting_approval,verified,completed,interrupted"`
    Summary     string `json:"summary,omitempty"     jsonschema:"brief summary of what was done"`
    Error       string `json:"error,omitempty"       jsonschema:"error message if status is failed/interrupted"`
}
```

**Output** (text):
```
Updated [abc123] "User authentication" → waiting_approval
Summary: Implemented JWT auth with refresh tokens, added middleware and tests.
```

**Backend call**: `POST /api/features/update` with `{ projectPath, featureId, updates: { status, summary, error } }`

---

### Tool 5: `CreateFeature`

**Purpose**: Agents create new features when they discover sub-tasks or follow-up work during implementation.

**Input**:
```go
type CreateFeatureInput struct {
    ProjectPath  string   `json:"projectPath,omitempty"  jsonschema:"project directory path"`
    Title        string   `json:"title"                  jsonschema:"feature title"`
    Description  string   `json:"description"            jsonschema:"feature description/requirements"`
    Category     string   `json:"category,omitempty"     jsonschema:"category grouping (default: general)"`
    Priority     int      `json:"priority,omitempty"     jsonschema:"priority (1=highest, default: 5)"`
    Dependencies []string `json:"dependencies,omitempty" jsonschema:"IDs of features this depends on"`
}
```

**Output** (text):
```
Created [xyz789] "Fix token refresh race condition" in backlog (P3)
```

**Backend call**: `POST /api/features/create`

---

### Tool 6: `UpdateFeatureProgress`

**Purpose**: Report task-level progress within a feature's plan. Updates individual `ParsedTask` status and the overall plan completion counters.

**Input**:
```go
type UpdateFeatureProgressInput struct {
    ProjectPath string `json:"projectPath,omitempty" jsonschema:"project directory path"`
    FeatureID   string `json:"featureId"             jsonschema:"feature ID"`
    TaskID      string `json:"taskId,omitempty"      jsonschema:"task ID (e.g. T001) to update"`
    TaskStatus  string `json:"taskStatus,omitempty"  jsonschema:"task status: pending,in_progress,completed,failed"`
    Summary     string `json:"summary,omitempty"     jsonschema:"brief progress note"`
}
```

**Output** (text):
```
[abc123] Task T003 "Add rate limiting" → completed (5/8 tasks done)
```

**Backend call**: `POST /api/features/update` with planSpec task updates

---

## 7. Go Implementation

### 7.1 Project Structure

```
tools/automaker-mcp/
├── main.go                 # Entry point, server setup, transport selection
├── config.go               # Environment variable loading
├── client.go               # HTTP client for Automaker REST API
├── client_test.go
├── tools/
│   ├── board_summary.go    # GetBoardSummary handler
│   ├── list_features.go    # ListFeatures handler
│   ├── get_feature.go      # GetFeature handler
│   ├── update_status.go    # UpdateFeatureStatus handler
│   ├── create_feature.go   # CreateFeature handler
│   ├── update_progress.go  # UpdateFeatureProgress handler
│   └── tools_test.go       # Tool handler tests
├── types/
│   ├── feature.go          # Feature, FeatureSummary, ParsedTask structs
│   └── api.go              # API request/response types
├── go.mod
├── go.sum
├── Dockerfile              # Multi-stage build
└── README.md
```

### 7.2 Core Implementation (`main.go`)

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
    cfg, err := LoadConfig()
    if err != nil {
        log.Fatalf("config error: %v", err)
    }

    // HTTP client to Automaker REST API
    apiClient := NewAutomakerClient(cfg.AutomakerURL, cfg.APIKey)

    // Create MCP server
    server := mcp.NewServer(
        &mcp.Implementation{
            Name:    "automaker-tools",
            Version: "1.0.0",
        },
        nil,
    )

    // Register tools
    mcp.AddTool(server, &mcp.Tool{
        Name:        "GetBoardSummary",
        Description: "Get a compact overview of the Kanban board with feature counts per status and a brief feature listing. Call this first to orient yourself.",
    }, NewGetBoardSummaryHandler(apiClient, cfg.ProjectPath))

    mcp.AddTool(server, &mcp.Tool{
        Name:        "ListFeatures",
        Description: "List features with optional filtering by status or category. Returns compact JSON summaries.",
    }, NewListFeaturesHandler(apiClient, cfg.ProjectPath))

    mcp.AddTool(server, &mcp.Tool{
        Name:        "GetFeature",
        Description: "Get full details for a specific feature including description, spec, plan, and tasks.",
    }, NewGetFeatureHandler(apiClient, cfg.ProjectPath))

    mcp.AddTool(server, &mcp.Tool{
        Name:        "UpdateFeatureStatus",
        Description: "Update feature status on the Kanban board. Use this to move features between columns (backlog, in_progress, waiting_approval, etc).",
    }, NewUpdateFeatureStatusHandler(apiClient, cfg.ProjectPath))

    mcp.AddTool(server, &mcp.Tool{
        Name:        "CreateFeature",
        Description: "Create a new feature on the Kanban board. Use when discovering sub-tasks or follow-up work during implementation.",
    }, NewCreateFeatureHandler(apiClient, cfg.ProjectPath))

    mcp.AddTool(server, &mcp.Tool{
        Name:        "UpdateFeatureProgress",
        Description: "Report task-level progress within a feature's plan. Updates individual task status and completion counters.",
    }, NewUpdateFeatureProgressHandler(apiClient, cfg.ProjectPath))

    // Run with selected transport
    if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
        fmt.Fprintf(os.Stderr, "server error: %v\n", err)
        os.Exit(1)
    }
}
```

### 7.3 HTTP Client (`client.go`)

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "time"
)

type AutomakerClient struct {
    baseURL    string
    apiKey     string
    httpClient *http.Client
}

func NewAutomakerClient(baseURL, apiKey string) *AutomakerClient {
    return &AutomakerClient{
        baseURL: baseURL,
        apiKey:  apiKey,
        httpClient: &http.Client{
            Timeout: 30 * time.Second,
        },
    }
}

func (c *AutomakerClient) post(path string, body any, result any) error {
    payload, err := json.Marshal(body)
    if err != nil {
        return fmt.Errorf("marshal request: %w", err)
    }

    req, err := http.NewRequest("POST", c.baseURL+path, bytes.NewReader(payload))
    if err != nil {
        return fmt.Errorf("create request: %w", err)
    }

    req.Header.Set("Content-Type", "application/json")
    if c.apiKey != "" {
        req.Header.Set("Authorization", "Bearer "+c.apiKey)
    }

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return fmt.Errorf("request failed: %w", err)
    }
    defer resp.Body.Close()

    respBody, err := io.ReadAll(resp.Body)
    if err != nil {
        return fmt.Errorf("read response: %w", err)
    }

    if resp.StatusCode >= 400 {
        return fmt.Errorf("API error %d: %s", resp.StatusCode, string(respBody))
    }

    if result != nil {
        if err := json.Unmarshal(respBody, result); err != nil {
            return fmt.Errorf("unmarshal response: %w", err)
        }
    }
    return nil
}

// ListFeatures calls POST /api/features/list
func (c *AutomakerClient) ListFeatures(projectPath string) ([]Feature, error) {
    var resp struct {
        Success  bool      `json:"success"`
        Features []Feature `json:"features"`
        Error    string    `json:"error"`
    }
    err := c.post("/api/features/list", map[string]string{
        "projectPath": projectPath,
    }, &resp)
    if err != nil {
        return nil, err
    }
    if !resp.Success {
        return nil, fmt.Errorf("API: %s", resp.Error)
    }
    return resp.Features, nil
}

// GetFeature calls POST /api/features/get
func (c *AutomakerClient) GetFeature(projectPath, featureID string) (*Feature, error) {
    var resp struct {
        Success bool    `json:"success"`
        Feature Feature `json:"feature"`
        Error   string  `json:"error"`
    }
    err := c.post("/api/features/get", map[string]string{
        "projectPath": projectPath,
        "featureId":   featureID,
    }, &resp)
    if err != nil {
        return nil, err
    }
    if !resp.Success {
        return nil, fmt.Errorf("API: %s", resp.Error)
    }
    return &resp.Feature, nil
}

// UpdateFeature calls POST /api/features/update
func (c *AutomakerClient) UpdateFeature(projectPath, featureID string, updates map[string]any) (*Feature, error) {
    var resp struct {
        Success bool    `json:"success"`
        Feature Feature `json:"feature"`
        Error   string  `json:"error"`
    }
    body := map[string]any{
        "projectPath": projectPath,
        "featureId":   featureID,
        "updates":     updates,
    }
    err := c.post("/api/features/update", body, &resp)
    if err != nil {
        return nil, err
    }
    if !resp.Success {
        return nil, fmt.Errorf("API: %s", resp.Error)
    }
    return &resp.Feature, nil
}

// CreateFeature calls POST /api/features/create
func (c *AutomakerClient) CreateFeature(projectPath string, feature map[string]any) (*Feature, error) {
    var resp struct {
        Success bool    `json:"success"`
        Feature Feature `json:"feature"`
        Error   string  `json:"error"`
    }
    body := map[string]any{
        "projectPath": projectPath,
        "feature":     feature,
    }
    err := c.post("/api/features/create", body, &resp)
    if err != nil {
        return nil, err
    }
    if !resp.Success {
        return nil, fmt.Errorf("API: %s", resp.Error)
    }
    return &resp.Feature, nil
}
```

### 7.4 Example Tool Handler (`tools/update_status.go`)

```go
package tools

import (
    "context"
    "fmt"

    "github.com/modelcontextprotocol/go-sdk/mcp"
)

type UpdateFeatureStatusInput struct {
    ProjectPath string `json:"projectPath,omitempty" jsonschema:"project directory path, uses default if omitted"`
    FeatureID   string `json:"featureId"             jsonschema:"feature ID to update"`
    Status      string `json:"status"                jsonschema:"new status: backlog,in_progress,waiting_approval,verified,completed,interrupted"`
    Summary     string `json:"summary,omitempty"     jsonschema:"brief summary of what was done"`
    Error       string `json:"error,omitempty"        jsonschema:"error message if status is failed/interrupted"`
}

type UpdateFeatureStatusOutput struct {
    Message string `json:"message"`
}

func NewUpdateFeatureStatusHandler(client *AutomakerClient, defaultProject string) func(
    ctx context.Context,
    req *mcp.CallToolRequest,
    input UpdateFeatureStatusInput,
) (*mcp.CallToolResult, UpdateFeatureStatusOutput, error) {

    return func(ctx context.Context, req *mcp.CallToolRequest, input UpdateFeatureStatusInput) (
        *mcp.CallToolResult, UpdateFeatureStatusOutput, error,
    ) {
        projectPath := input.ProjectPath
        if projectPath == "" {
            projectPath = defaultProject
        }
        if projectPath == "" {
            return nil, UpdateFeatureStatusOutput{},
                fmt.Errorf("projectPath is required (set AUTOMAKER_PROJECT_PATH or pass explicitly)")
        }

        updates := map[string]any{
            "status": input.Status,
        }
        if input.Summary != "" {
            updates["summary"] = input.Summary
        }
        if input.Error != "" {
            updates["error"] = input.Error
        }

        feature, err := client.UpdateFeature(projectPath, input.FeatureID, updates)
        if err != nil {
            return nil, UpdateFeatureStatusOutput{}, fmt.Errorf("update failed: %w", err)
        }

        title := feature.Title
        if title == "" {
            title = feature.ID
        }

        msg := fmt.Sprintf("Updated [%s] %q → %s", feature.ID, title, input.Status)
        if input.Summary != "" {
            msg += fmt.Sprintf("\nSummary: %s", input.Summary)
        }

        return nil, UpdateFeatureStatusOutput{Message: msg}, nil
    }
}
```

## 8. MCP Server Configuration in Automaker

### 8.1 Settings UI Registration

When the MCP server binary is built, users configure it in Settings → MCP Servers:

```json
{
  "id": "automaker-tools",
  "name": "Automaker Tools",
  "type": "stdio",
  "command": "automaker-mcp",
  "args": [],
  "env": {
    "AUTOMAKER_URL": "http://localhost:3008",
    "AUTOMAKER_PROJECT_PATH": "/path/to/project"
  },
  "enabled": true
}
```

### 8.2 Auto-Configuration

The Automaker server should auto-inject this MCP server config when spawning agents, so users don't need to configure it manually. In `sdk-options.ts`:

```typescript
// Auto-inject automaker-tools MCP server for agents
const automakerToolsMcp: McpStdioServerConfig = {
  command: 'automaker-mcp',
  args: [],
  env: {
    AUTOMAKER_URL: `http://localhost:${PORT}`,
    AUTOMAKER_API_KEY: apiKey,
    AUTOMAKER_PROJECT_PATH: projectPath,
  },
};
```

### 8.3 Codex Provider (TOML)

For the Codex provider, the config manager already generates this format:

```toml
[mcp_servers.automaker-tools]
command = "automaker-mcp"
args = []
startup_timeout_sec = 10
tool_timeout_sec = 60
enabled_tools = ["UpdateFeatureStatus", "GetBoardSummary", "GetFeature", "ListFeatures", "CreateFeature", "UpdateFeatureProgress"]

[mcp_servers.automaker-tools.env]
AUTOMAKER_URL = "http://localhost:3008"
AUTOMAKER_PROJECT_PATH = "/path/to/project"
```

## 9. Docker Integration

### 9.1 Multi-Stage Build

Add a Go build stage to the existing `Dockerfile`:

```dockerfile
# --- Go MCP Server build ---
FROM golang:1.23-alpine AS mcp-builder
WORKDIR /build
COPY tools/automaker-mcp/ .
RUN go mod download && \
    CGO_ENABLED=0 GOOS=linux go build -o /automaker-mcp .

# --- Server stage (existing) ---
FROM node:22-slim AS server
# ... existing server setup ...
COPY --from=mcp-builder /automaker-mcp /usr/local/bin/automaker-mcp
```

### 9.2 Docker Compose

No changes needed — the binary runs inside the server container, spawned as a stdio subprocess by agents. The `AUTOMAKER_URL` would be `http://localhost:3008` since it's in the same container.

## 10. Token Budget Analysis

Typical agent context budgets are 100K-200K tokens. Here's the token impact per tool call:

| Tool | Input tokens | Output tokens | Notes |
|---|---|---|---|
| `GetBoardSummary` | ~30 | ~200 | One-line-per-feature format |
| `ListFeatures` | ~40 | ~150 per feature | Compact JSON summaries |
| `GetFeature` | ~30 | ~500-2000 | Full detail, one feature |
| `UpdateFeatureStatus` | ~50 | ~30 | Confirmation text |
| `CreateFeature` | ~80 | ~30 | Confirmation text |
| `UpdateFeatureProgress` | ~50 | ~30 | Confirmation text |

**Typical agent session**: 1 `GetBoardSummary` + 1 `GetFeature` + 3-5 `UpdateFeatureProgress` + 1 `UpdateFeatureStatus` ≈ **~500-800 tokens total** for all Kanban interactions. This is <0.5% of context budget.

## 11. Testing Strategy

### 11.1 Unit Tests

- Mock `AutomakerClient` interface → test each tool handler in isolation
- Test input validation (missing projectPath, invalid status values)
- Test output formatting (compact text, filtered JSON)
- Test `AUTOMAKER_PROJECT_PATH` default behavior

### 11.2 Integration Tests

- Start Automaker server + MCP server
- Connect MCP client → call tools → verify REST API side effects
- Test stdio transport end-to-end
- Test error propagation (API down, auth failure, 404 feature)

### 11.3 Existing Test Compatibility

The existing test fixture in `apps/server/tests/fixtures/configs.ts` already expects:

```toml
[mcp_servers.automaker-tools]
command = "node"
args = ["/path/to/server.js"]
enabled_tools = ["UpdateFeatureStatus"]
```

Update this to match the Go binary:

```toml
[mcp_servers.automaker-tools]
command = "automaker-mcp"
enabled_tools = ["UpdateFeatureStatus", "GetBoardSummary", ...]
```

## 12. Migration / Rollout Plan

### Phase 1: Build & Test
1. Scaffold Go project in `tools/automaker-mcp/`
2. Implement HTTP client + 6 tool handlers
3. Unit tests with mocked API
4. Integration test with real Automaker server

### Phase 2: Integrate
1. Add Go build stage to Dockerfile
2. Auto-inject MCP config in `sdk-options.ts` for Claude provider
3. Update Codex config manager for new tool names
4. Update `libs/prompts/src/defaults.ts` to list all 6 tools

### Phase 3: Validate
1. Test with Claude agent in local dev mode
2. Test in Docker deployment
3. Test with Codex provider
4. Update documentation

## 13. Future Considerations

- **MCP Resources**: Expose features as MCP Resources (read-only) for clients that support resource subscriptions
- **Notifications**: Use MCP server-initiated notifications when feature status changes externally (from UI)
- **Streaming progress**: If the MCP spec adds streaming tool results, use it for long-running operations
- **Pipeline steps**: Expose custom pipeline step management as additional tools
- **Worktree tools**: If agents need to manage worktrees, add `CreateWorktree`, `MergeWorktree` tools
