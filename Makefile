# Simple Makefile for a Go project

# Build the application
all: build test

build:
	@echo "Building..."
	
	
	@go build -o main cmd/api/main.go

# Run the application
run:
	@go run cmd/api/main.go
# Create DB container
docker-run:
	@if docker compose up --build 2>/dev/null; then \
		: ; \
	else \
		echo "Falling back to Docker Compose V1"; \
		docker-compose up --build; \
	fi

# Shutdown DB container
docker-down:
	@if docker compose down 2>/dev/null; then \
		: ; \
	else \
		echo "Falling back to Docker Compose V1"; \
		docker-compose down; \
	fi

# Test the application
test:
	@echo "Testing..."
	@go test ./... -v
# Integrations Tests for the application
itest:
	@echo "Running integration tests..."
	@go test ./internal/database -v

# Clean the binary
clean:
	@echo "Cleaning..."
	@rm -f main

# Live Reload
watch:
	@if command -v air > /dev/null; then \
            air; \
            echo "Watching...";\
        else \
            read -p "Go's 'air' is not installed on your machine. Do you want to install it? [Y/n] " choice; \
            if [ "$$choice" != "n" ] && [ "$$choice" != "N" ]; then \
                go install github.com/air-verse/air@latest; \
                air; \
                echo "Watching...";\
            else \
                echo "You chose not to install air. Exiting..."; \
                exit 1; \
            fi; \
        fi

.PHONY: all build run test clean watch docker-run docker-down itest


# === Project Variables (UNCHANGED) ===
migrationPath := "internal/database/migrations"

# === LOCAL variable (UNCHANGED) ===
dsn := "danphe_price:Danphe_Pr!c3@tcp(localhost:3306)/pricing_db?parseTime=true"
LOCAL_COMPOSE := docker-compose.yml
LOCAL_NAME := pricing
LOCAL_ENV_FILE = .env

# =====================
# == Docker Commands
# =====================
define compose_cmd
docker compose --env-file $(LOCAL_ENV_FILE) -p $(LOCAL_NAME) -f $(LOCAL_COMPOSE)
endef

# === Helper: Remove unused images (data-safe) ===
docker-image-clean:
	@echo "🧼 Removing unused Docker images..."
	docker image prune -a -f

docker-build:
	@echo "🔨 Building Docker image for local..."
	$(compose_cmd) build --no-cache

docker-up:
	@echo "🚀 Starting local containers..."
	$(compose_cmd) up -d

docker-down:
	@echo "🛑 Stopping local containers (data safe)..."
	$(compose_cmd) down --remove-orphans

docker-reset:
	@echo "🧹 Cleaning containers & volumes..."
	$(compose_cmd) down -v --remove-orphans

docker-stop:
	@echo "🧊 Stopping local containers..."
	$(compose_cmd) stop

docker-restart:
	@echo "🔁 Restarting local: prune images, rebuild, preserve data..."
	$(compose_cmd) down --remove-orphans
	$(MAKE) docker-image-clean
	$(compose_cmd) build --no-cache
	$(compose_cmd) up -d --force-recreate
	$(compose_cmd) logs -f

docker-logs:
	$(compose_cmd) logs -f

# === Goose commands ===
define goose_cmd
GOOSE_DRIVER=mysql GOOSE_DBSTRING="$(dsn)" goose -dir=$(migrationPath)
endef

goose-create:
	$(goose_cmd) create $(name) sql

goose-up:
	$(goose_cmd) up

goose-down:
	$(goose_cmd) down

goose-reset:
	$(goose_cmd) reset

goose-redo:
	$(goose_cmd) redo

goose-status:
	$(goose_cmd) status

goose-fix:
	$(goose_cmd) fix


# ===  Seeder Commands ===
seed-data:
	@echo "Seeding database..."
	@go run internal/database/seeder/seed_data.go
