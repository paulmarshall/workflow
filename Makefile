# Default tools (override as needed, e.g. `make test TEST="pytest -q"`)
FMT      ?= gofmt -w .
TIDY     ?= go mod tidy
GO_LINT     ?= golangci-lint run
TEST     ?= go test ./...
BUILD    ?= go build ./...
CLEAN    ?= go clean

.DEFAULT_GOAL := help

.PHONY: help all tidy fmt lint test build check clean ci

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "\033[36m%-12s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

all: check build ## Run checks then build

check: tidy fmt lint test ## Run all quality checks

ci: tidy lint test ## CI-friendly checks

tidy: ## Tidy dependencies
	$(TIDY)

fmt: ## Format source code
	$(FMT)

lint: ## Run linter
	$(GO_LINT)

test: ## Run tests
	$(TEST)

build: ## Build project
	$(BUILD)

clean: ## Clean build artifacts
	$(CLEAN)