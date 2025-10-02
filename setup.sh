#!/bin/bash

# Mzansi News Setup Script

echo "🚀 Setting up Mzansi News Blog Platform..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or higher."
    exit 1
fi

# Check if PostgreSQL is installed
if ! command -v psql &> /dev/null; then
    echo "❌ PostgreSQL is not installed. Please install PostgreSQL 12 or higher."
    exit 1
fi

echo "✅ Prerequisites check passed"

# Install Go dependencies
echo "📦 Installing Go dependencies..."
go mod tidy

# Create database
echo "🗄️  Setting up database..."
createdb mzansi_news 2>/dev/null || echo "Database mzansi_news already exists"

# Set up environment variables
echo "⚙️  Setting up environment variables..."
if [ ! -f .env ]; then
    cp env.example .env
    echo "📝 Created .env file. Please update the database connection details."
else
    echo "📝 .env file already exists"
fi

# Build the application
echo "🔨 Building application..."
go build -o bin/mzansi-news main.go

echo "✅ Setup complete!"
echo ""
echo "Next steps:"
echo "1. Update the .env file with your database credentials"
echo "2. Run: ./bin/mzansi-news"
echo "3. Visit: http://localhost:8080"
echo ""
echo "For development with hot reload:"
echo "1. Install air: go install github.com/cosmtrek/air@latest"
echo "2. Run: make dev"
