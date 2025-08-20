#!/bin/bash

# Build script for buildSignature Docker image
# This script builds the Go binaries locally and then creates a Docker image

set -e

echo "🚀 Building buildSignature Docker image..."
echo "============================================"

# Check if we're in the right directory
if [ ! -f "go.mod" ]; then
    echo "❌ go.mod not found! Make sure you're in the project root directory."
    exit 1
fi

# Clean previous builds
echo "🧹 Cleaning previous builds..."
rm -f buildSignature build-signature-dev

# Build the Go applications
echo "🔨 Building Go applications..."
echo "   Building production binary..."
if ! CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o buildSignature ./cmd/main.go; then
    echo "❌ Production build failed!"
    exit 1
fi

echo "   Building development binary..."
if ! CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o build-signature-dev ./cmd/main.go; then
    echo "❌ Development build failed!"
    exit 1
fi

echo "✅ Go builds successful!"

# Build Docker image with local Dockerfile if registry is unavailable
echo "🐳 Building Docker image..."
if docker build -t build-signature:latest .; then
    echo "✅ Docker image built successfully with main Dockerfile!"
elif docker build -f Dockerfile.local -t build-signature:latest .; then
    echo "✅ Docker image built successfully with local Dockerfile!"
else
    echo "❌ Docker build failed with both Dockerfiles!"
    exit 1
fi

# Clean up local binaries
echo "🧹 Cleaning up local binaries..."
rm -f buildSignature build-signature-dev

echo ""
echo "🎉 Build complete!"
echo "   Image: build-signature:latest"
echo ""
echo "📋 Usage:"
echo "   Development: docker run -e MODE=dev -p 8080:8080 build-signature:latest"
echo "   Production:  docker run -p 8080:8080 build-signature:latest"
echo "   Or use docker-compose:"
echo "   Development: docker-compose -f docker-compose.dev.yaml up"
echo "   Production:  docker-compose up"
