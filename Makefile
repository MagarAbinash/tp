# Simple Makefile for a Go project
-include .env
export

# Build the application
all: build test

build:
	@echo "Building..."
	@go build -gcflags='all=-N -l' -o main cmd/api/main.go

# Run the application
run:
	@go run cmd/api/main.go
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

# Generate Swagger documentation
swagger:
	@echo "Generating Swagger documentation..."
	@if command -v swag > /dev/null; then \
		swag init -g cmd/api/main.go -o docs; \
		echo "Swagger docs generated in docs/"; \
	else \
		read -p "Go's 'swag' is not installed. Do you want to install it? [Y/n] " choice; \
		if [ "$$choice" != "n" ] && [ "$$choice" != "N" ]; then \
			go install github.com/swaggo/swag/cmd/swag@latest; \
			swag init -g cmd/api/main.go -o docs; \
			echo "Swagger docs generated in docs/"; \
		else \
			echo "You chose not to install swag. Exiting..."; \
			exit 1; \
		fi; \
	fi

.PHONY: all build run test clean watch swagger docker-run docker-down itest docker-restart-dev docker-down-dev


# === Project Variables (UNCHANGED) ===
migrationPath := "internal/database/migrations"

# =====================
# == Docker Commands
# =====================
define compose_cmd
docker compose --env-file .env -p $(SERVER_NAME) -f $(COMPOSE)
endef

define compose_redis_cmd
docker compose --env-file .env -p $(REDIS_NAME) -f $(REDIS_COMPOSE)
endef

# === Helper: Remove unused images (data-safe) ===
network-create:
	@# NOTE: Host Mode does not strictly use this, but keeping it for legacy cleanup
	@docker network inspect $(NETWORK_NAME) >/dev/null 2>&1 || \
	(echo "🌐 Creating shared network '$(NETWORK_NAME)'..." && docker network create $(NETWORK_NAME))

network-down:
	@echo "🛑 Removing shared network '$(NETWORK_NAME)'..."
	@docker network rm $(NETWORK_NAME) 2>/dev/null || echo "⚠️ Network '$(NETWORK_NAME)' does not exist or is in use."

docker-image-clean:
	@echo "🧼 Removing unused Docker images..."
	docker image prune -a -f

docker-build:
	@echo "🔨 Building Docker image..."
	$(compose_cmd) build --no-cache

docker-up-redis:
	@echo "🚀 Starting redis containers..."
	$(compose_redis_cmd) up -d

docker-up:
	@echo "🚀 Starting containers..."
	$(compose_cmd) up -d

docker-down:
	@echo "🛑 Stopping containers (data safe)..."
	$(compose_cmd) down --remove-orphans

docker-redis-down:
	@echo "🛑 Stopping redis containers (data safe)..."
	$(compose_redis_cmd) down --remove-orphans

docker-reset:
	@echo "🧹 Cleaning containers & volumes..."
	$(compose_cmd) down -v --remove-orphans
	$(compose_redis_cmd) down -v --remove-orphans

docker-stop:
	@echo "🧊 Stopping containers..."
	$(compose_cmd) stop
	$(compose_redis_cmd) stop

docker-restart: network-create
	@echo "🔁 Restarting: prune images, rebuild, preserve data..."
	$(compose_cmd) down --remove-orphans
	@if [ -n "$$($(compose_redis_cmd) ps -q)" ]; then \
		echo "✅ Redis is already running. Skipping Redis restart."; \
	else \
		echo "🚀 Redis not running. Starting..."; \
		$(compose_redis_cmd) down --remove-orphans; \
		$(compose_redis_cmd) up -d; \
	fi
	$(MAKE) docker-image-clean
	$(compose_cmd) build --no-cache
	$(compose_cmd) up -d --force-recreate

docker-restart-logs: network-create
	@echo "🔁 Restarting with logs: prune images, rebuild, preserve data..."
	$(compose_cmd) down --remove-orphans
	@if [ -n "$$($(compose_redis_cmd) ps -q)" ]; then \
		echo "✅ Redis is already running. Skipping Redis restart."; \
	else \
		echo "🚀 Redis not running. Starting..."; \
		$(compose_redis_cmd) down --remove-orphans; \
		$(compose_redis_cmd) up -d; \
	fi
	$(MAKE) docker-image-clean
	$(compose_cmd) build --no-cache
	$(compose_cmd) up -d --force-recreate
	@echo "📋 Tailing logs for development..."
	$(compose_cmd) logs -f

docker-logs:
	$(compose_cmd) logs -f

# === NEW COMMANDS FOR DEV ===

docker-restart-dev:
	@echo "🔥 [DEV] Restarting Service (Host Mode)..."
	# 1. Take down the app
	$(compose_cmd) down --remove-orphans
	# 2. Check Redis (Ensure it is running on Host)
	@if [ -n "$$($(compose_redis_cmd) ps -q)" ]; then \
		echo "✅ Redis is running."; \
	else \
		echo "🚀 Redis not running. Starting..."; \
		$(compose_redis_cmd) up -d; \
	fi
	# 3. Clean images to save space
	$(MAKE) docker-image-clean
	# 4. Build and Start App in Host Mode
	$(compose_cmd) build --no-cache
	$(compose_cmd) up -d --force-recreate
	@echo "✅ App running on Port $(PORT)"
	@echo "📋 Tailing logs..."
	$(compose_cmd) logs -f

docker-down-dev:
	@echo "🛑 [DEV] Stopping Everything..."
	$(compose_cmd) down --remove-orphans
	$(compose_redis_cmd) down --remove-orphans
	@echo "✅ All services stopped."

# ===============================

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