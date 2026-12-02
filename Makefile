GO ?= go
APP_BIN ?= bin/store

.DEFAULT_GOAL := help
.PHONY: help run build test integration fmt vet generate river-migrate deps-up up down logs clean cache-info clean-go-cache clean-all

help: ## Show available commands
	@awk 'BEGIN { FS = ":.*## " } /^[a-zA-Z0-9_-]+:.*## / { printf "%-18s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

run: ## Run the API locally (requires PostgreSQL)
	$(GO) run ./cmd

build: ## Build the API binary
	mkdir -p $(dir $(APP_BIN))
	$(GO) build -o $(APP_BIN) ./cmd

test: ## Run unit and package tests with coverage
	$(GO) test -p 1 ./... -cover

integration: ## Run the full suite against a disposable database (set TEST_DB_URL)
	@test -n "$(TEST_DB_URL)" || (echo "Set TEST_DB_URL to a disposable PostgreSQL database" >&2; exit 2)
	TEST_DB_URL="$(TEST_DB_URL)" $(GO) test -p 1 -count=1 ./...

fmt: ## Format all Go source files
	gofmt -w $$(find cmd internal pkg -type f -name '*.go')

vet: ## Run go vet across all packages
	$(GO) vet ./...

generate: ## Regenerate GraphQL bindings from the schema
	$(GO) tool gqlgen generate

river-migrate: ## Apply River job-queue migrations via the river CLI (requires DB_URL)
	@test -n "$(DB_URL)" || (echo "Set DB_URL to the PostgreSQL connection string" >&2; exit 2)
	$(GO) run github.com/riverqueue/river/cmd/river@v0.51.2 migrate-up --database-url "$(DB_URL)"

deps-up: ## Start PostgreSQL and Mailpit for local development
	docker compose up -d db mailpit

up: ## Build and start the full Compose stack
	docker compose up --build -d

down: ## Stop the Compose stack (keeps database data)
	docker compose down

logs: ## Follow logs from the Compose stack
	docker compose logs -f

clean: ## Remove generated build and coverage artifacts
	rm -rf bin coverage coverage.out

cache-info: ## Show the active Go cache locations
	@printf 'Build cache:  %s\n' "$$($(GO) env GOCACHE)"
	@printf 'Module cache: %s\n' "$$($(GO) env GOMODCACHE)"
	@printf 'GOPATH:       %s\n' "$$($(GO) env GOPATH)"

clean-go-cache: ## Clear Go build, test, fuzz, and downloaded module caches
	$(GO) clean -cache -testcache -fuzzcache -modcache

clean-all: clean clean-go-cache ## Remove project artifacts and all Go caches
