SHELL := /bin/bash

APP_NAME ?= golist
CMD_PATH ?= ./cmd/golist
BIN_DIR ?= ./bin
BIN_PATH ?= $(BIN_DIR)/$(APP_NAME)
MODULE ?=
DB_URL ?=
MIGRATIONS_DIR ?= ./migrations
BRANCH ?=
COMMIT_MSG_FILE ?= $(HOME)/commit.md
DIFF_FILE ?= $(HOME)/diff

.PHONY: help setup mod-init tidy fmt vet lint test test-race build run clean check db-setup migrate-up migrate-down migrate-version migrate-create commit diff push pull gitlog pullmain gh-pr-create gh-pr-view gh-pr-checkout

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*##"; printf "\nTargets:\n"} /^[a-zA-Z0-9_.-]+:.*##/ { printf "  %-18s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

setup: tidy ## Setup project dependencies

db-setup: migrate-up ## Setup database schema using migrations only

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

fmt: ## Format Go code
	@go fmt ./...

vet: ## Run go vet
	@go vet ./...

lint: ## Run golangci-lint (if installed)
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Install: https://golangci-lint.run/usage/install/"; \
		exit 1; \
	fi

test: ## Run unit tests
	@go test ./...

test-race: ## Run tests with race detector
	@go test -race ./...

build: ## Build application binary
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_PATH) $(CMD_PATH)
	@echo "Built: $(BIN_PATH)"

run: ## Run application
	@go run $(CMD_PATH)

clean: ## Remove build artifacts
	@rm -rf $(BIN_DIR)

check: fmt vet test ## Run basic checks

migrate-up: ## Apply all up migrations (requires migrate CLI and DB_URL)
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

migrate-down: ## Revert one migration step (requires migrate CLI and DB_URL)
	@if [ -z "$(DB_URL)" ]; then \
		echo "Error: DB_URL is required. Example: make migrate-down DB_URL=postgres://..."; \
		exit 1; \
	fi
	@if ! command -v migrate >/dev/null 2>&1; then \
		echo "Error: migrate CLI not found. See: https://github.com/golang-migrate/migrate"; \
		exit 1; \
	fi
	@migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" down 1

migrate-version: ## Show current migration version (requires migrate CLI and DB_URL)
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

# =========================
# Git
# =========================
commit: ## Commit using predefined message file
	@if [ ! -f "$(COMMIT_MSG_FILE)" ]; then \
		echo "Error: commit message file not found: $(COMMIT_MSG_FILE)"; \
		exit 1; \
	fi
	@git add .
	@git commit -F "$(COMMIT_MSG_FILE)"

diff: ## Show staged diff and line count
	@git add .
	@git diff --cached > "$(DIFF_FILE)"
	@wc -l "$(DIFF_FILE)"

push: ## Push current branch or specified branch (make push branch=xxx)
	@branch=$${BRANCH:-$${branch:-$$(git branch --show-current)}}; \
	if [ -z "$$branch" ]; then \
		echo "Branch not found"; \
		exit 1; \
	fi; \
	git push origin $$branch

pull: ## Pull current branch or specified branch (make pull branch=xxx)
	@branch=$${BRANCH:-$${branch:-$$(git branch --show-current)}}; \
	if [ -z "$$branch" ]; then \
		echo "Branch not found"; \
		exit 1; \
	fi; \
	git pull origin $$branch

gitlog: ## Show git log in one line format
	git log --oneline

pullmain: ## Pull latest changes from main branch
	@git checkout main && git pull origin main

gh-pr-create: ## Create a GitHub PR from current branch (requires gh CLI)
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

gh-pr-view: ## View PR for current branch in browser (requires gh CLI)
	@if ! command -v gh >/dev/null 2>&1; then \
		echo "Error: gh CLI not found. Install: https://cli.github.com/"; \
		exit 1; \
	fi
	@gh pr view --web

gh-pr-checkout: ## Checkout PR by number (usage: make gh-pr-checkout PR=123)
	@if ! command -v gh >/dev/null 2>&1; then \
		echo "Error: gh CLI not found. Install: https://cli.github.com/"; \
		exit 1; \
	fi
	@if [ -z "$(PR)" ]; then \
		echo "Error: PR is required. Example: make gh-pr-checkout PR=123"; \
		exit 1; \
	fi
	@gh pr checkout $(PR)