package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"dimetron.com/automaker/pkg/automaker/client"
	"dimetron.com/automaker/pkg/automaker/config"
	"dimetron.com/automaker/pkg/automaker/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	apiClient := client.New(cfg.AutomakerURL, cfg.APIKey)
	server := buildServer(apiClient, cfg.ProjectPath)

	if err := runTransport(context.Background(), server, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

func buildServer(c *client.AutomakerClient, defaultProject string) *mcp.Server {
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "automaker-tools",
			Version: "1.0.0",
		},
		nil,
	)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "GetBoardSummary",
		Description: "Get a compact overview of the Kanban board with feature counts per status and a brief feature listing.",
	}, tools.NewGetBoardSummaryHandler(c, defaultProject))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "ListFeatures",
		Description: "List features with optional filtering by status or category. Returns compact JSON summaries.",
	}, tools.NewListFeaturesHandler(c, defaultProject))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "GetFeature",
		Description: "Get full details for a specific feature including description, spec, plan, and tasks.",
	}, tools.NewGetFeatureHandler(c, defaultProject))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "UpdateFeatureStatus",
		Description: "Update feature status on the Kanban board as implementation progresses.",
	}, tools.NewUpdateFeatureStatusHandler(c, defaultProject))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "CreateFeature",
		Description: "Create a new feature on the Kanban board for discovered sub-tasks or follow-up work.",
	}, tools.NewCreateFeatureHandler(c, defaultProject))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "UpdateFeatureProgress",
		Description: "Update task-level progress within a feature plan including current task status and counters.",
	}, tools.NewUpdateFeatureProgressHandler(c, defaultProject))

	return server
}

func runTransport(ctx context.Context, server *mcp.Server, cfg config.Config) error {
	switch cfg.Transport {
	case "stdio":
		return server.Run(ctx, &mcp.StdioTransport{})
	case "http", "sse":
		jsonResponse := cfg.Transport == "http"
		handler := mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server {
			return server
		}, &mcp.StreamableHTTPOptions{
			JSONResponse: jsonResponse,
		})
		addr := fmt.Sprintf(":%d", cfg.Port)
		log.Printf("automaker-tools MCP listening on %s (%s)", addr, cfg.Transport)
		return http.ListenAndServe(addr, handler)
	default:
		return fmt.Errorf("unsupported transport: %s", cfg.Transport)
	}
}
