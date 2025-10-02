# Makefile for Mzansi News

.PHONY: build run test clean deps dev

# Build the application
build:
	go build -o bin/mzansi-news main.go

# Run the application
run:
	go run main.go

# Run tests
test:
	go test ./...

# Run tests with coverage
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out

# Install dependencies
deps:
	go mod download
	go mod tidy

# Development mode with hot reload (requires air)
dev:
	air

# Database setup
db-setup:
	createdb mzansi_news || echo "Database already exists"

# Run migrations (handled automatically by the app)
migrate:
	go run main.go

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Install development tools
install-tools:
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Docker build
docker-build:
	docker build -t mzansi-news .

# Docker run
docker-run:
	docker run -p 8080:8080 -e DATABASE_URL="postgres://user:password@host:5432/mzansi_news?sslmode=disable" mzansi-news

# Help
help:
	@echo "Available commands:"
	@echo "  build         - Build the application"
	@echo "  run           - Run the application"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage"
	@echo "  clean         - Clean build artifacts"
	@echo "  deps          - Install dependencies"
	@echo "  dev           - Run in development mode with hot reload"
	@echo "  db-setup      - Set up the database"
	@echo "  fmt           - Format code"
	@echo "  lint          - Lint code"
	@echo "  install-tools - Install development tools"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run Docker container"
