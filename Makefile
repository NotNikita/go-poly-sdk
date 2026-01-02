.DEFAULT_GOAL := help

# Project variables
PROJECT_NAME := go-poly-sdk
PKG := github.com/NotNikita/$(PROJECT_NAME)
PKG_LIST := $(shell go list $(PKG)/... | grep -v /vendor/)
GO_FILES := $(shell find . -name '*.go' | grep -v /vendor/ | grep -v _test.go)

# Build variables
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS := -X '$(PKG)/pkg/version.Version=$(VERSION)' \
           -X '$(PKG)/pkg/version.Commit=$(COMMIT)' \
           -X '$(PKG)/pkg/version.BuildTime=$(BUILD_TIME)'

# Tools
GOLANGCI_LINT := $(shell command -v golangci-lint 2>/dev/null)
MOCKGEN := $(shell command -v mockgen 2>/dev/null)
GOVULNCHECK := $(shell command -v govulncheck 2>/dev/null)

# Colors for output
COLOR_RESET := \033[0m
COLOR_BOLD := \033[1m
COLOR_GREEN := \033[32m
COLOR_YELLOW := \033[33m
COLOR_BLUE := \033[34m

.PHONY: help
help: ## Display this help message
	@echo "$(COLOR_BOLD)$(PROJECT_NAME) - Makefile targets:$(COLOR_RESET)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(COLOR_BLUE)%-20s$(COLOR_RESET) %s\n", $$1, $$2}'

##@ Development

.PHONY: deps
deps: ## Download dependencies
	@echo "$(COLOR_GREEN)Downloading dependencies...$(COLOR_RESET)"
	@go mod download
	@go mod tidy

.PHONY: deps-update
deps-update: ## Update dependencies
	@echo "$(COLOR_GREEN)Updating dependencies...$(COLOR_RESET)"
	@go get -u ./...
	@go mod tidy

.PHONY: tools
tools: ## Install development tools
	@echo "$(COLOR_GREEN)Installing development tools...$(COLOR_RESET)"
ifndef GOLANGCI_LINT
	@echo "Installing golangci-lint..."
	@curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(shell go env GOPATH)/bin v1.61.0
endif
ifndef MOCKGEN
	@echo "Installing mockgen..."
	@go install go.uber.org/mock/mockgen@latest
endif
ifndef GOVULNCHECK
	@echo "Installing govulncheck..."
	@go install golang.org/x/vuln/cmd/govulncheck@latest
endif
	@echo "$(COLOR_GREEN)All tools installed!$(COLOR_RESET)"

.PHONY: generate
generate: ## Run go generate
	@echo "$(COLOR_GREEN)Running go generate...$(COLOR_RESET)"
	@go generate ./...

##@ Building

.PHONY: build
build: ## Build the project
	@echo "$(COLOR_GREEN)Building project...$(COLOR_RESET)"
	@go build -v -ldflags "$(LDFLAGS)" ./...

.PHONY: build-examples
build-examples: ## Build all examples
	@echo "$(COLOR_GREEN)Building examples...$(COLOR_RESET)"
	@for dir in examples/*/; do \
		echo "Building $$dir..."; \
		go build -v -ldflags "$(LDFLAGS)" -o /dev/null "$$dir" || exit 1; \
	done

##@ Testing

.PHONY: test
test: ## Run unit tests
	@echo "$(COLOR_GREEN)Running tests...$(COLOR_RESET)"
	@go test -v -race -timeout 5m ./...

.PHONY: test-short
test-short: ## Run short tests
	@echo "$(COLOR_GREEN)Running short tests...$(COLOR_RESET)"
	@go test -v -short -timeout 2m ./...

.PHONY: test-coverage
test-coverage: ## Run tests with coverage
	@echo "$(COLOR_GREEN)Running tests with coverage...$(COLOR_RESET)"
	@go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(COLOR_GREEN)Coverage report: coverage.html$(COLOR_RESET)"

.PHONY: test-integration
test-integration: ## Run integration tests
	@echo "$(COLOR_GREEN)Running integration tests...$(COLOR_RESET)"
	@go test -race -timeout 10m -tags=integration ./...

.PHONY: test-integration-v
test-integration-v: ## Run integration tests (verbose)
	@echo "$(COLOR_GREEN)Running integration tests (verbose)...$(COLOR_RESET)"
	@go test -v -race -timeout 10m -tags=integration ./...

.PHONY: test-e2e
test-e2e: ## Run E2E tests
	@echo "$(COLOR_GREEN)Running E2E tests...$(COLOR_RESET)"
	@go test -v -timeout 15m -tags=e2e ./...

##@ Code Quality

.PHONY: lint
lint: ## Run linter
	@echo "$(COLOR_GREEN)Running linter...$(COLOR_RESET)"
ifndef GOLANGCI_LINT
	@echo "$(COLOR_YELLOW)golangci-lint not installed. Run 'make tools' first.$(COLOR_RESET)"
	@exit 1
endif
	@golangci-lint run --timeout=5m ./...

.PHONY: lint-fix
lint-fix: ## Run linter with auto-fix
	@echo "$(COLOR_GREEN)Running linter with auto-fix...$(COLOR_RESET)"
ifndef GOLANGCI_LINT
	@echo "$(COLOR_YELLOW)golangci-lint not installed. Run 'make tools' first.$(COLOR_RESET)"
	@exit 1
endif
	@golangci-lint run --fix --timeout=5m ./...

.PHONY: fmt
fmt: ## Format code
	@echo "$(COLOR_GREEN)Formatting code...$(COLOR_RESET)"
	@go fmt ./...
	@gofmt -s -w .

.PHONY: vet
vet: ## Run go vet
	@echo "$(COLOR_GREEN)Running go vet...$(COLOR_RESET)"
	@go vet ./...

.PHONY: check
check: fmt vet lint ## Run all code quality checks
	@echo "$(COLOR_GREEN)All checks passed!$(COLOR_RESET)"

##@ Security

.PHONY: sec
sec: ## Run security checks
	@echo "$(COLOR_GREEN)Running security checks...$(COLOR_RESET)"
ifndef GOVULNCHECK
	@echo "$(COLOR_YELLOW)govulncheck not installed. Run 'make tools' first.$(COLOR_RESET)"
	@exit 1
endif
	@govulncheck ./...

##@ Benchmarking

.PHONY: bench
bench: ## Run benchmarks
	@echo "$(COLOR_GREEN)Running benchmarks...$(COLOR_RESET)"
	@go test -bench=. -benchmem -run=^$$ ./...

.PHONY: bench-compare
bench-compare: ## Run benchmarks and save for comparison
	@echo "$(COLOR_GREEN)Running benchmarks...$(COLOR_RESET)"
	@go test -bench=. -benchmem -run=^$$ ./... | tee bench.txt

##@ Documentation

.PHONY: doc
doc: ## Start documentation server
	@echo "$(COLOR_GREEN)Starting documentation server at http://localhost:6060$(COLOR_RESET)"
	@godoc -http=:6060

.PHONY: doc-install
doc-install: ## Install godoc
	@echo "$(COLOR_GREEN)Installing godoc...$(COLOR_RESET)"
	@go install golang.org/x/tools/cmd/godoc@latest

##@ Cleanup

.PHONY: clean
clean: ## Clean build artifacts
	@echo "$(COLOR_GREEN)Cleaning build artifacts...$(COLOR_RESET)"
	@rm -f coverage.out coverage.html bench.txt
	@go clean -cache -testcache -modcache

.PHONY: clean-deps
clean-deps: ## Clean and re-download dependencies
	@echo "$(COLOR_GREEN)Cleaning and re-downloading dependencies...$(COLOR_RESET)"
	@rm -rf vendor/
	@go clean -modcache
	@go mod download
	@go mod tidy

##@ CI/CD

.PHONY: ci
ci: deps check test build ## Run CI pipeline locally
	@echo "$(COLOR_GREEN)CI pipeline completed successfully!$(COLOR_RESET)"

.PHONY: pre-commit
pre-commit: fmt lint test-short ## Run pre-commit checks
	@echo "$(COLOR_GREEN)Pre-commit checks passed!$(COLOR_RESET)"

##@ Info

.PHONY: info
info: ## Display project information
	@echo "$(COLOR_BOLD)Project Information:$(COLOR_RESET)"
	@echo "  Name:         $(PROJECT_NAME)"
	@echo "  Version:      $(VERSION)"
	@echo "  Commit:       $(COMMIT)"
	@echo "  Build Time:   $(BUILD_TIME)"
	@echo "  Go Version:   $(shell go version)"
	@echo "  Module:       $(PKG)"

.PHONY: list-packages
list-packages: ## List all packages
	@echo "$(COLOR_BOLD)Packages:$(COLOR_RESET)"
	@go list ./... | grep -v /vendor/

