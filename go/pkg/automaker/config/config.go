package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	AutomakerURL string
	APIKey       string
	ProjectPath  string
	Transport    string
	Port         int
}

func Load() (Config, error) {
	cfg := Config{
		AutomakerURL: strings.TrimSpace(getEnv("AUTOMAKER_URL", "http://localhost:3008")),
		APIKey: strings.TrimSpace(getEnv(
			"AUTOMAKER_API_KEY",
			"411da89f-8acd-495a-85b6-a1c817dba723",
		)),
		ProjectPath: strings.TrimSpace(getEnv("AUTOMAKER_PROJECT_PATH", "/projects")),
		Transport:   strings.ToLower(strings.TrimSpace(getEnv("AUTOMAKER_TRANSPORT", "stdio"))),
		Port:        3009,
	}

	if cfg.AutomakerURL == "" {
		return Config{}, fmt.Errorf("AUTOMAKER_URL cannot be empty")
	}

	portRaw := strings.TrimSpace(getEnv("AUTOMAKER_SSE_PORT", "3009"))
	port, err := strconv.Atoi(portRaw)
	if err != nil || port <= 0 {
		return Config{}, fmt.Errorf("invalid AUTOMAKER_SSE_PORT: %q", portRaw)
	}
	cfg.Port = port

	switch cfg.Transport {
	case "stdio", "sse", "http":
	default:
		return Config{}, fmt.Errorf("invalid AUTOMAKER_TRANSPORT %q (expected stdio|sse|http)", cfg.Transport)
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}
