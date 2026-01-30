.PHONY: run build test docker-up docker-down tidy help

# Variables
APP_NAME=saas-api
MAIN_PATH=cmd/api/main.go

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

run: ## Run the application localy
	go run $(MAIN_PATH)

build: ## Build the application
	go build -o $(APP_NAME) $(MAIN_PATH)

test: ## Run unit tests
	go test ./... -v

test-e2e: ## Run end-to-end test script
	./scripts/test_api.sh

test-advanced: ## Run advanced E2E tests (RBAC, Pagination, Rate Limit)
	chmod +x scripts/test_api_advanced.sh
	./scripts/test_api_advanced.sh

docker-up: ## Start infrastructure (Postgres, Redis)
	docker compose up -d

docker-down: ## Stop infrastructure
	docker compose down

db-reset: docker-down docker-up ## Reset database and infrastructure (wipes data)

db-clear: ## Clear all data from Postgres and Redis without stopping containers
	docker exec -it saas-api-production-ready-postgres-1 psql -U postgres -d saas_api -c "TRUNCATE TABLE users RESTART IDENTITY CASCADE;"
	docker exec -it saas-api-production-ready-redis-1 redis-cli FLUSHALL

tidy: ## Clean and update dependencies
	go mod tidy
