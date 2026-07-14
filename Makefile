SHELL := /bin/bash
.DEFAULT_GOAL := help

# Default configuration. All variables can be overridden via the command line.
# Example: make build APP_NAME=golist-api
APP_NAME ?= golist
CMD_PATH ?= ./cmd
BIN_DIR ?= ./bin
BIN_PATH ?= $(BIN_DIR)/$(APP_NAME)
MIGRATIONS_DIR ?= ./migrations

MODULE ?=
NAME ?=
PR ?=
BRANCH ?=
DB_URL ?=

COMMIT_MSG_FILE ?= $(HOME)/commit.md
DIFF_FILE ?= $(HOME)/diff

.PHONY: help setup db-setup mod-init tidy fmt vet lint test test-race build run \
	clean check migrate-up migrate-down migrate-version migrate-create \
	commit diff push pull gitlog pullmain gh-pr-create gh-pr-view gh-pr-checkout \
	dev stag prod

help: ## Show available targets and common variables
	@awk 'BEGIN {FS = ":.*##"; printf "\nTargets:\n"} /^[a-zA-Z0-9_.-]+:.*##/ { printf "  %-18s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@printf "\nCommon variables:\n"
	@printf "  %-18s %s\n" "APP_NAME" "Name of the generated binary (default: $(APP_NAME))"
	@printf "  %-18s %s\n" "CMD_PATH" "Main package used by build/run (default: $(CMD_PATH))"
	@printf "  %-18s %s\n" "BIN_DIR" "Output directory for the binary (default: $(BIN_DIR))"
	@printf "  %-18s %s\n" "DB_URL" "Connection URL used by migration targets"
	@printf "  %-18s %s\n" "MIGRATIONS_DIR" "Migrations directory (default: $(MIGRATIONS_DIR))"

# Bootstrap and dependencies
setup: tidy ## Prepare project dependencies

mod-init: ## Initialize go.mod (usage: make mod-init MODULE=github.com/you/repo)
	@if [ -z "$(MODULE)" ]; then \
		echo "Error: MODULE is required. Example: make mod-init MODULE=github.com/you/repo"; \
		exit 1; \
	fi
	@if [ -f go.mod ]; then \
		echo "go.mod already exists, skipping."; \
	else \
		go mod init $(MODULE); \
	fi

tidy: ## Run go mod tidy
	@if [ ! -f go.mod ]; then \
		echo "go.mod not found. Run: make mod-init MODULE=github.com/you/repo"; \
		exit 1; \
	fi
	@go mod tidy

# Quality
fmt: ## Format Go code
	@go fmt ./...

vet: ## Run go vet
	@go vet ./...

lint: ## Run golangci-lint, if installed
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "Error: golangci-lint not installed. Install: https://golangci-lint.run/usage/install/"; \
		exit 1; \
	fi

test: ## Run tests
	@go test ./...

test-race: ## Run tests with the race detector
	@go test -race ./...

check: fmt vet test ## Run formatting, vet, and tests

# Build and execution
build: ## Build the application binary
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_PATH) $(CMD_PATH)
	@echo "Built: $(BIN_PATH)"

run: ## Run the application locally
	@go run $(CMD_PATH)

clean: ## Remove build artifacts
	@rm -rf $(BIN_DIR)

dev: ## Run with .env.dev and the -debug flag
	go run $(CMD_PATH) -dev -debug

stag: ## Run with .env.stag
	go run $(CMD_PATH) -stag

prod: ## Run with .env.prod
	go run $(CMD_PATH) -prod

# Database and migrations
db-setup: migrate-up ## Apply the database schema using migrations only

migrate-up: ## Apply all pending migrations (requires migrate and DB_URL)
	@if [ -z "$(DB_URL)" ]; then \
		echo "Error: DB_URL is required. Example: make migrate-up DB_URL=postgres://..."; \
		exit 1; \
	fi
	@if [ ! -d "$(MIGRATIONS_DIR)" ]; then \
		echo "Error: migrations directory not found: $(MIGRATIONS_DIR)"; \
		exit 1; \
	fi
	@if [ -z "$$(find "$(MIGRATIONS_DIR)" -type f -name '*.sql' -print -quit)" ]; then \
		echo "Error: no migration files found in $(MIGRATIONS_DIR)."; \
		exit 1; \
	fi
	@if ! command -v migrate >/dev/null 2>&1; then \
		echo "Error: migrate CLI not found. See: https://github.com/golang-migrate/migrate"; \
		exit 1; \
	fi
	@echo "Applying database schema changes via migrations only..."
	@migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" up

migrate-down: ## Revert one migration step (requires migrate and DB_URL)
	@if [ -z "$(DB_URL)" ]; then \
		echo "Error: DB_URL is required. Example: make migrate-down DB_URL=postgres://..."; \
		exit 1; \
	fi
	@if ! command -v migrate >/dev/null 2>&1; then \
		echo "Error: migrate CLI not found. See: https://github.com/golang-migrate/migrate"; \
		exit 1; \
	fi
	@migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" down 1

migrate-version: ## Show the current migration version (requires migrate and DB_URL)
	@if [ -z "$(DB_URL)" ]; then \
		echo "Error: DB_URL is required. Example: make migrate-version DB_URL=postgres://..."; \
		exit 1; \
	fi
	@if ! command -v migrate >/dev/null 2>&1; then \
		echo "Error: migrate CLI not found. See: https://github.com/golang-migrate/migrate"; \
		exit 1; \
	fi
	@migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" version

migrate-create: ## Create migration files (usage: make migrate-create NAME=create_users_table)
	@if [ -z "$(NAME)" ]; then \
		echo "Error: NAME is required. Example: make migrate-create NAME=create_users_table"; \
		exit 1; \
	fi
	@if ! command -v migrate >/dev/null 2>&1; then \
		echo "Error: migrate CLI not found. See: https://github.com/golang-migrate/migrate"; \
		exit 1; \
	fi
	@migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(NAME)

# Git and workflow
commit: ## Commit using the file defined in COMMIT_MSG_FILE
	@if [ ! -f "$(COMMIT_MSG_FILE)" ]; then \
		echo "Error: commit message file not found: $(COMMIT_MSG_FILE)"; \
		exit 1; \
	fi
	@git add .
	@git commit -F "$(COMMIT_MSG_FILE)"

diff: ## Save the staged diff to DIFF_FILE and show its line count
	@git add .
	@git diff --cached > "$(DIFF_FILE)"
	@wc -l "$(DIFF_FILE)"

push: ## Push the current branch or BRANCH=branch-name
	@branch=$${BRANCH:-$${branch:-$$(git branch --show-current)}}; \
	if [ -z "$$branch" ]; then \
		echo "Branch not found"; \
		exit 1; \
	fi; \
	git push origin $$branch

pull: ## Pull the current branch or BRANCH=branch-name
	@branch=$${BRANCH:-$${branch:-$$(git branch --show-current)}}; \
	if [ -z "$$branch" ]; then \
		echo "Branch not found"; \
		exit 1; \
	fi; \
	git pull origin $$branch

gitlog: ## Show the Git history in one-line format
	@git log --oneline

pullmain: ## Update the local main branch from origin/main
	@git checkout main && git pull origin main

gh-pr-create: ## Create a PR from the current branch using gh
	@if ! command -v gh >/dev/null 2>&1; then \
		echo "Error: gh CLI not found. Install: https://cli.github.com/"; \
		exit 1; \
	fi
	@branch=$${BRANCH:-$${branch:-$$(git branch --show-current)}}; \
	if [ -z "$$branch" ]; then \
		echo "Branch not found"; \
		exit 1; \
	fi; \
	gh pr create --fill --base main --head $$branch

gh-pr-view: ## Open the current branch PR in the browser using gh
	@if ! command -v gh >/dev/null 2>&1; then \
		echo "Error: gh CLI not found. Install: https://cli.github.com/"; \
		exit 1; \
	fi
	@gh pr view --web

gh-pr-checkout: ## Check out a PR (usage: make gh-pr-checkout PR=123)
	@if ! command -v gh >/dev/null 2>&1; then \
		echo "Error: gh CLI not found. Install: https://cli.github.com/"; \
		exit 1; \
	fi
	@if [ -z "$(PR)" ]; then \
		echo "Error: PR is required. Example: make gh-pr-checkout PR=123"; \
		exit 1; \
	fi
	@gh pr checkout $(PR)