package config

import "testing"

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("AUTOMAKER_URL", "")
	t.Setenv("AUTOMAKER_API_KEY", "")
	t.Setenv("AUTOMAKER_PROJECT_PATH", "")
	t.Setenv("AUTOMAKER_TRANSPORT", "")
	t.Setenv("AUTOMAKER_SSE_PORT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.AutomakerURL != "http://localhost:3008" {
		t.Fatalf("unexpected default URL: %q", cfg.AutomakerURL)
	}
	if cfg.APIKey != "411da89f-8acd-495a-85b6-a1c817dba723" {
		t.Fatalf("unexpected default API key: %q", cfg.APIKey)
	}
	if cfg.ProjectPath != "/projects" {
		t.Fatalf("unexpected default project path: %q", cfg.ProjectPath)
	}
	if cfg.Transport != "stdio" {
		t.Fatalf("unexpected default transport: %q", cfg.Transport)
	}
	if cfg.Port != 3009 {
		t.Fatalf("unexpected default port: %d", cfg.Port)
	}
}

func TestLoad_InvalidTransport(t *testing.T) {
	t.Setenv("AUTOMAKER_TRANSPORT", "ftp")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for invalid transport, got nil")
	}
}

func TestLoad_InvalidPort(t *testing.T) {
	t.Setenv("AUTOMAKER_SSE_PORT", "0")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for invalid port, got nil")
	}
}
