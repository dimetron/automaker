APP_NAME := automaker-mcp
AUTOMAKER_API_KEY ?= 411da89f-8acd-495a-85b6-a1c817dba723

.PHONY: all build test test/e2e tidy fmt run clean

all: test build

build:
	go build -o $(APP_NAME) ./cmd/automaker-mcp

test:
	go test ./...

test/e2e:
	AUTOMAKER_API_KEY=$(AUTOMAKER_API_KEY) RUN_AUTOMAKER_E2E=1 go test -tags=e2e ./...

tidy:
	go mod tidy

fmt:
	gofmt -w ./cmd ./pkg

run:
	go run ./cmd/automaker-mcp

clean:
	rm -f $(APP_NAME)
