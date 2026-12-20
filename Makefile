APP_NAME     := smurl
CMD_PATH     := ./cmd/api
BIN_DIR      := bin
BIN          := $(BIN_DIR)/$(APP_NAME)
MIGRATIONS   := $(sort $(wildcard internal/migrations/*.sql))

DB_USER      ?= smurl
DB_NAME      ?= smurl
DATABASE_URL ?= postgres://smurl:smurl_dev@localhost:5432/smurl?sslmode=disable

.DEFAULT_GOAL := help
.PHONY: help run build test cover fmt vet tidy clean \
        docker-up docker-down docker-build docker-logs docker-ps \
        db-up db-shell migrate migrate-local

help: ## Show this help message
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

## ---- Local development ----

run: ## Run the API locally (reads .env from the project root)
	go run $(CMD_PATH)

build: ## Compile the binary into ./bin
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -o $(BIN) $(CMD_PATH)

test: ## Run all tests
	go test -race ./...

cover: ## Run tests and write a coverage report to coverage.html
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

fmt: ## Format all Go source files
	go fmt ./...

vet: ## Run go vet
	go vet ./...

tidy: ## Sync go.mod and go.sum with the source code
	go mod tidy

clean: ## Remove build artifacts and coverage files
	rm -rf $(BIN_DIR) coverage.out coverage.html

## ---- Docker Compose ----

docker-up: ## Build and start the API and PostgreSQL in the background
	docker compose up --build -d

docker-down: ## Stop and remove the containers (keeps the database volume)
	docker compose down

docker-build: ## Build the API image without starting containers
	docker compose build

docker-logs: ## Follow the API logs
	docker compose logs -f app

docker-ps: ## Show container status
	docker compose ps

## ---- Database ----

db-up: ## Start only the PostgreSQL container and wait until it is healthy
	docker compose up -d --wait postgres

db-shell: ## Open a psql shell inside the PostgreSQL container
	docker compose exec postgres psql -U $(DB_USER) -d $(DB_NAME)

migrate: ## Apply all SQL migrations to the Compose database
	@for f in $(MIGRATIONS); do \
		echo "Applying $$f"; \
		docker compose exec -T postgres psql -U $(DB_USER) -d $(DB_NAME) -v ON_ERROR_STOP=1 -q < $$f || exit 1; \
	done
	@echo "Migrations applied."

migrate-local: ## Apply all SQL migrations using psql on the host (set DATABASE_URL to override)
	@command -v psql >/dev/null || { echo "psql not found on PATH"; exit 1; }
	@for f in $(MIGRATIONS); do \
		echo "Applying $$f"; \
		psql "$(DATABASE_URL)" -v ON_ERROR_STOP=1 -q -f $$f || exit 1; \
	done
	@echo "Migrations applied."
