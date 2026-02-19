.PHONY: help build up down restart logs db-migrate db-seed clean install-backend install-frontend dev-backend dev-frontend test

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build all Docker containers
	docker-compose build

up: ## Start all services
	docker-compose up -d

down: ## Stop all services
	docker-compose down

restart: down up ## Restart all services

logs: ## View logs from all services
	docker-compose logs -f

logs-backend: ## View backend logs
	docker-compose logs -f backend

logs-frontend: ## View frontend logs
	docker-compose logs -f frontend

db-migrate: ## Run database migrations
	docker-compose exec backend sh -c 'cd /app/db/migrations && for f in *.sql; do psql -h postgres -U perizinan_user -d perizinan_db < $$f; done'

db-seed: ## Seed database with sample data
	@echo "Seeding database..."
	@echo "TODO: Implement seed scripts"

db-shell: ## Open PostgreSQL shell
	docker-compose exec postgres psql -U perizinan_user -d perizinan_db

clean: ## Remove all containers, volumes, and images
	docker-compose down -v
	docker system prune -f

install-backend: ## Install Go backend dependencies
	cd backend && go mod download && go mod tidy

install-frontend: ## Install frontend dependencies
	cd frontend && npm install

dev-backend: ## Run backend in development mode
	cd backend && go run cmd/api/main.go

dev-frontend: ## Run frontend in development mode
	cd frontend && npm run dev

test-backend: ## Run backend tests
	cd backend && go test ./...

test-frontend: ## Run frontend tests
	cd frontend && npm test

test: test-backend test-frontend ## Run all tests

setup: ## Set up development environment
	@echo "Setting up development environment..."
	@cp backend/.env.example backend/.env
	@cp frontend/.env.example frontend/.env
	@echo "Environment files created. Please edit them as needed."
	@make install-backend
	@make install-frontend
	@make build
	@make up
	@echo "Waiting for services to start..."
	@sleep 10
	@make db-migrate
	@echo "Setup complete! Frontend: http://localhost:3000, Backend: http://localhost:8080"
