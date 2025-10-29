.PHONY: help run build test clean sqlc-generate

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: ## Run the application with local profile
	go run cmd/main.go --profile.active=local

build: ## Build the application
	go build -o bin/app cmd/main.go

test: ## Run tests
	go test -v ./...

clean: ## Clean build artifacts
	rm -rf bin/

sqlc-generate: ## Generate code from SQL using sqlc
	sqlc generate

sqlc-verify: ## Verify sqlc configuration
	sqlc verify

sqlc-clean: ## Clean generated sqlc code
	rm -rf ./internal/model/db/generated

# Database migrations (if you want to add migration support later)
migrate-up: ## Run database migrations up
	@echo "Add your migration tool here (e.g., golang-migrate, goose, etc.)"

migrate-down: ## Run database migrations down
	@echo "Add your migration tool here (e.g., golang-migrate, goose, etc.)"
