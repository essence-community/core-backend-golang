# ungate Makefile

APP_NAME=ungate
DOCKER_IMAGE=ungate
GO_VERSION=1.26.10
BIN_DIR=bin
PLUGIN_DIR=$(BIN_DIR)/plugin
CONFIG?=example/application.yaml

ifeq (${FILE_ENV}, development)
    FILE_ENV=.env.development
else ifeq (${FILE_ENV}, test)
    FILE_ENV=.env.test
else ifeq (${FILE_ENV}, production)
    FILE_ENV=.env.production
else ifeq (${FILE_ENV}, local)
    FILE_ENV=.env.local
else
    FILE_ENV=.env
endif

MODULES=share ungate $(wildcard plugins/*)

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

.PHONY: pack-js
pack-js: ## Download latest parser libraries and pack them for embed
	sh scripts/pack_js.sh

.PHONY: install
install: pack-js ## Install Go dependencies
	@for dir in $(MODULES); do \
		echo "  >  $$dir"; \
		go mod download -C $$dir; \
	done
	@if git rev-parse --git-dir >/dev/null 2>&1; then \
		hooks=$$(git rev-parse --git-path hooks); \
		mkdir -p "$$hooks"; \
		chmod +x scripts/pre-commit; \
		ln -sfn "$(CURDIR)/scripts/pre-commit" "$$hooks/pre-commit"; \
		echo "  >  pre-commit -> $$hooks/pre-commit"; \
	fi

.PHONY: run
run: build ## Run the application locally
	$(BIN_DIR)/$(APP_NAME) -c $(CONFIG)

.PHONY: build
build: pack-js ## Build ungate and plugin binaries
	@mkdir -p $(PLUGIN_DIR)
	go build -C ungate -o ../$(BIN_DIR)/$(APP_NAME) .
	@set -e; for dir in plugins/*/; do \
		name=$$(basename $$dir); \
		echo "  >  $$name"; \
		go build -C $$dir -buildmode=plugin -o ../../$(PLUGIN_DIR)/$$name.so .; \
	done

.PHONY: build_debug
build_debug: pack-js ## Build ungate and plugins with debug flags for VS Code/dlv
	@mkdir -p $(PLUGIN_DIR)
	go build -C ungate -gcflags='all=-N -l' -o ../$(BIN_DIR)/$(APP_NAME) .
	@set -e; for dir in plugins/*/; do \
		name=$$(basename $$dir); \
		echo "  >  $$name"; \
		go build -C $$dir -buildmode=plugin -gcflags='all=-N -l' -o ../../$(PLUGIN_DIR)/$$name.so .; \
	done

.PHONY: compile
compile: build ## Build ungate and plugin binaries

.PHONY: clean
clean: ## Clean build artifacts
	rm -rf $(BIN_DIR) coverage.out coverage.html

.PHONY: test
test: pack-js ## Run tests
	@for dir in $(MODULES); do \
		echo "  >  $$dir"; \
		go test -C $$dir ./...; \
	done

.PHONY: test-coverage
test-coverage: pack-js ## Run tests with coverage
	@for dir in $(MODULES); do \
		echo "  >  $$dir"; \
		go test -C $$dir -cover ./...; \
	done

.PHONY: test-coverage-html
test-coverage-html: pack-js ## Run tests with HTML coverage report
	@mkdir -p $(BIN_DIR)
	go test -C share -coverprofile=../coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

.PHONY: fmt
fmt: ## Format Go code
	@for dir in $(MODULES); do \
		go fmt -C $$dir ./...; \
	done

.PHONY: lint
lint: ## Run golangci-lint
	@which golangci-lint > /dev/null || curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin
	@for dir in $(MODULES); do \
		echo "  >  $$dir"; \
		(cd $$dir && golangci-lint run); \
	done

.PHONY: vet
vet: ## Run go vet
	@for dir in $(MODULES); do \
		echo "  >  $$dir"; \
		go vet -C $$dir ./...; \
	done

.PHONY: docker-build
docker-build: ## Build Docker image
	docker build -t $(DOCKER_IMAGE) .

.PHONY: docker-run
docker-run: docker-build ## Run Docker container
	docker run --rm -p 8080:8080 --env-file $(FILE_ENV) $(DOCKER_IMAGE)

.PHONY: docker-clean
docker-clean: ## Remove Docker image
	docker rmi $(DOCKER_IMAGE) || true

.PHONY: prod-build
prod-build: ## Build production Docker image
	docker build -t $(DOCKER_IMAGE):latest -t $(DOCKER_IMAGE):$$(git rev-parse --short HEAD) .

.PHONY: pre-commit
pre-commit: fmt vet lint test ## Run pre-commit checks
	@echo "Pre-commit checks passed!"

.PHONY: check-env
check-env: ## Check if .env file exists
	@if [ ! -f $(FILE_ENV) ]; then \
		echo "$(FILE_ENV) file not found"; \
		exit 1; \
	else \
		echo "$(FILE_ENV) file found"; \
	fi

.PHONY: full-check
full-check: fmt vet lint test docker-build ## Run all checks before commit
