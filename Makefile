.PHONY: all backend ai-service frontend dev clean

# Run all services
all: backend ai-service frontend

# Go backend (port 8080)
backend:
	cd backend && go run ./cmd/server

# Python AI service (port 8000)
ai-service:
	cd ai-service && uv run uvicorn rss_ai.server:app --host 0.0.0.0 --port 8000 --reload

# React frontend (port 3000)
frontend:
	cd frontend && npm run dev

# Install all dependencies
install:
	cd backend && go mod tidy
	cd ai-service && uv sync
	cd frontend && npm install

# Build frontend for production
build-frontend:
	cd frontend && npm run build

# Clean build artifacts
clean:
	cd frontend && rm -rf dist node_modules
	rm -f backend/rss-reader.db
