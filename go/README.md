# automaker-tools (Go MCP server)

This directory contains the Go implementation of the `automaker-tools` MCP server described in `automaker-mcp-server.md`.

## Tools

- `GetBoardSummary`
- `ListFeatures`
- `GetFeature`
- `UpdateFeatureStatus`
- `CreateFeature`
- `UpdateFeatureProgress`

## Environment variables

- `AUTOMAKER_URL` (default: `http://localhost:3008`)
- `AUTOMAKER_API_KEY` (optional)
- `AUTOMAKER_PROJECT_PATH` (optional, used as default `projectPath`)
- `AUTOMAKER_TRANSPORT` (`stdio`, `sse`, or `http`; default `stdio`)
- `AUTOMAKER_SSE_PORT` (default: `3009`, used for `sse`/`http`)

## Run

```bash
cd go
go run ./cmd/automaker-mcp
```

## Build

```bash
cd go
go build -o automaker-mcp ./cmd/automaker-mcp
```

## Make targets

```bash
cd go
make test
make test/e2e
make build
```

## E2E test (real local dev server)

The Go package includes an opt-in E2E test for `CreateFeature` that calls a real Automaker dev server.

Required environment variables:

- `AUTOMAKER_PROJECT_PATH` (target project)
- `AUTOMAKER_API_KEY` (auth)

Optional:

- `AUTOMAKER_URL` (defaults to `http://localhost:3008`)

Run:

```bash
cd go
RUN_AUTOMAKER_E2E=1 go test -tags=e2e ./...
```
