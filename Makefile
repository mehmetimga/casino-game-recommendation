.PHONY: help up down logs build clean test index-games

# Default target
help:
	@echo "Available commands:"
	@echo "  make up          - Start all services with Docker Compose"
	@echo "  make down        - Stop all services"
	@echo "  make logs        - View logs from all services"
	@echo "  make build       - Build all Docker images"
	@echo "  make clean       - Clean up containers and volumes"
	@echo "  make test        - Run all tests"
	@echo "  make index-games - Index games into Qdrant"
	@echo "  make dev-backend - Run backend in development mode"
	@echo "  make dev-frontend - Run frontend in development mode"

# Docker commands
up:
	docker-compose up -d
	@echo "Waiting for services to be healthy..."
	@sleep 10
	@echo "Services are running:"
	@echo "  Backend API: http://localhost:8080"
	@echo "  Frontend Web: http://localhost:3000"
	@echo "  Qdrant Dashboard: http://localhost:6333/dashboard"

down:
	docker-compose down

logs:
	docker-compose logs -f

build:
	docker-compose build

clean:
	docker-compose down -v
	rm -rf postgres_data qdrant_data

# Development commands
dev-backend:
	cd backend && go run cmd/main.go

dev-frontend:
	cd frontend && flutter run -d chrome

# ETL commands
index-games:
	cd etl && \
	python3 -m venv venv && \
	. venv/bin/activate && \
	pip install -r requirements.txt && \
	python index_games.py

# Test commands
test: test-backend test-frontend

test-backend:
	cd backend && go test ./...

test-frontend:
	cd frontend && flutter test

# Database commands
db-shell:
	docker exec -it casino-postgres psql -U casino_user -d casino_db

redis-cli:
	docker exec -it casino-redis redis-cli

# Quick setup
setup: up
	@echo "Waiting for services to start..."
	@sleep 15
	make index-games
	@echo "Setup complete! Visit http://localhost:3000"
