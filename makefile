.PHONY: all build test test-unit test-integration lint lint-fix ensure-lint vet fmt check clean help

# Default target.
all: check build

# ---------------------------------------------------------------------------
# Build
# ---------------------------------------------------------------------------

build: ## Verify all packages compile
	go build ./...

# ---------------------------------------------------------------------------
# Test
# ---------------------------------------------------------------------------

test: test-unit ## Run unit tests (alias)

test-unit: ## Run unit tests with race detector
	go test ./... -race -count=1

test-unit-v: ## Run unit tests with verbose output
	go test ./... -race -count=1 -v

test-integration: ## Run integration tests (requires IB Gateway)
	@if [ ! -d test/integration ]; then echo "test/integration does not exist yet"; exit 1; fi
	@echo "Requires IB Gateway/TWS running on $${IBGO_HOST:-127.0.0.1}:$${IBGO_PORT:-4002}"
	go test ./test/integration/... -tags=integration -race -count=1 -v

test-integration-short: ## Run integration tests with short timeout
	@if [ ! -d test/integration ]; then echo "test/integration does not exist yet"; exit 1; fi
	go test ./test/integration/... -tags=integration -race -count=1 -v -timeout=60s

test-cover: ## Run unit tests with coverage report
	go test ./... -race -count=1 -coverprofile=coverage.out -covermode=atomic
	go tool cover -func=coverage.out
	@echo ""
	@echo "HTML report: go tool cover -html=coverage.out"

test-cover-html: test-cover ## Open coverage report in browser
	go tool cover -html=coverage.out

# ---------------------------------------------------------------------------
# Code quality
# ---------------------------------------------------------------------------

GOLANGCI_LINT_VERSION = v2.10.1

lint: ensure-lint ## Run golangci-lint (Uber + Google Go style guides)
	golangci-lint run ./...

lint-fix: ensure-lint ## Run golangci-lint with auto-fix
	golangci-lint run --fix ./...

ensure-lint: ## Install golangci-lint if missing or wrong version
	@if ! command -v golangci-lint >/dev/null 2>&1 || ! golangci-lint version 2>/dev/null | grep -q '$(GOLANGCI_LINT_VERSION)'; then \
		echo "Installing golangci-lint $(GOLANGCI_LINT_VERSION)..."; \
		curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $$(go env GOPATH)/bin $(GOLANGCI_LINT_VERSION); \
	fi

vet: ## Run go vet
	go vet ./...

fmt: ## Run gofmt (check only)
	@test -z "$$(gofmt -l .)" || (echo "Files need formatting:"; gofmt -l .; exit 1)

fmt-fix: ## Run gofmt (apply fixes)
	gofmt -w .

check: lint ## Run all static checks (golangci-lint includes vet + fmt)

# ---------------------------------------------------------------------------
# Examples
# ---------------------------------------------------------------------------

run-stream: ## Run the streaming market data example
	go run ./examples/stream

run-historical: ## Run the historical data example
	go run ./examples/historical

run-orders: ## Run the order placement example
	go run ./examples/orders

run-contracts: ## Run the contract lookup example
	go run ./examples/contracts

run-positions: ## Run the positions example
	go run ./examples/positions

run-account: ## Run the account updates example
	go run ./examples/account

run-cancel-all: ## Run the cancel-all-orders example
	go run ./examples/cancel-all

# ---------------------------------------------------------------------------
# Maintenance
# ---------------------------------------------------------------------------

clean: ## Remove build artifacts
	rm -f coverage.out
	go clean -cache -testcache

tidy: ## Run go mod tidy
	go mod tidy

deps: ## Download dependencies
	go mod download

# ---------------------------------------------------------------------------
# Help
# ---------------------------------------------------------------------------

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-24s\033[0m %s\n", $$1, $$2}'