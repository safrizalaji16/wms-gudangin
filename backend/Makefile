# Load environment variables from .env (if present)
-include .env
export $(shell sed 's/=.*//' .env 2>/dev/null)

MIGRATIONS_DIR ?= ./migrations
STATICCHECK ?= go run honnef.co/go/tools/cmd/staticcheck@v0.7.0

# Postgres connection string for golang-migrate
DB_URL=postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable

.DEFAULT_GOAL := help
.PHONY: help run seed create-owner migratenew migrateup migratedown migrateversion migrateforce fmt fmt-check vet lint test test-integration build check

help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  %-18s %s\n", $$1, $$2}' $(firstword $(MAKEFILE_LIST))

run: ## Run the API
	go run .

seed: ## Add demo master data and one user per role (development and test only)
	go run ./cmd/seed

create-owner: ## Create the first OWNER of a new installation
	@read -p "Nama: " name; read -p "Email: " email; \
	go run ./cmd/create-owner -name "$$name" -email "$$email"

migratenew: ## Create a migration pair (asks for a name)
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $$name

migrateup: ## Run all up migrations
	migrate -database "$(DB_URL)" -path $(MIGRATIONS_DIR) up

migratedown: ## Roll back the last migration
	migrate -database "$(DB_URL)" -path $(MIGRATIONS_DIR) down 1

migrateversion: ## Show the current migration version
	migrate -database "$(DB_URL)" -path $(MIGRATIONS_DIR) version

migrateforce: ## Set the migration version without running anything (asks for it)
	@read -p "Enter version to force: " ver; \
	migrate -database "$(DB_URL)" -path $(MIGRATIONS_DIR) force $$ver

fmt: ## Format all Go files
	gofmt -w .

fmt-check: ## Fail when a file is not formatted
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }

vet: ## Run go vet
	go vet ./...

lint: ## Run staticcheck
	$(STATICCHECK) ./...

test: ## Run all tests; integration tests are skipped without WMS_TEST_DATABASE_URL
	go test ./...

test-integration: ## Run all tests against the server in WMS_TEST_DATABASE_URL
	@test -n "$(WMS_TEST_DATABASE_URL)" || { echo "WMS_TEST_DATABASE_URL is required"; exit 1; }
	go test -count=1 ./...

build: ## Build all commands into ./tmp
	go build -o ./tmp/ ./cmd/... && go build -o ./tmp/gudangin .

check: fmt-check vet lint test ## Run everything CI runs
