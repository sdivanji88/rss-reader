.PHONY: all backend ai-service frontend install-core install build-frontend clean

# Run all services
all: backend ai-service frontend

# Go backend (port 8080)
backend:
	cd backend && go run ./cmd/server

# Python AI service (port 8000)
ai-service:
	cd ai-service && uv run uvicorn rss_ai.server:app --host 127.0.0.1 --port 8000 --reload

# React frontend (port 3000)
frontend:
	cd frontend && npm run dev

# Install the reader without Python or API keys
install-core:
	cd backend && go mod download
	cd frontend && npm ci

install: install-core
	cd ai-service && uv sync

# Build frontend for production
build-frontend:
	cd frontend && npm run build

# Clean build artifacts
clean:
	cd frontend && rm -rf dist node_modules
