# Multi-stage Dockerfile for buildSignature
# Supports both development and production environments

# Stage 1: Build the zsign utility
FROM debian:bullseye-slim AS zsign_builder

# Install dependencies for building zsign
RUN apt-get update && apt-get install -y --no-install-recommends \
    g++ \
    libssl-dev \
    openssl \
    && rm -rf /var/lib/apt/lists/*

# Copy zsign source and build it
COPY ./ioszsign /app/ioszsign
WORKDIR /app/ioszsign
RUN g++ *.cpp common/*.cpp -lcrypto -O3 -static-libstdc++ -o zsign

# Stage 2: Build the Go application
FROM golang:1.23-bullseye AS builder

WORKDIR /app

# Copy Go modules and download dependencies
COPY go.mod go.sum ./
COPY go.work go.work.sum ./
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Build the Go application for production
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o buildSignature ./cmd/main.go

# Build the development version
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o build-signature-dev ./cmd/main.go

# Stage 3: Create the final image
FROM debian:bullseye-slim

# Install necessary tools and Java runtime
RUN apt-get update && apt-get install -y --no-install-recommends \
    unzip \
    zip \
    curl \
    openssl \
    ca-certificates \
    openjdk-11-jre \
    bash \
    && rm -rf /var/lib/apt/lists/*

# Set working directory for the application
WORKDIR /app

# Copy the built applications from builder stage
COPY --from=builder /app/buildSignature /app/build-signature
COPY --from=builder /app/build-signature-dev /app/build-signature-dev

# Copy zsign binary from zsign builder
COPY --from=zsign_builder /app/ioszsign/zsign /app/ioszsign/

# Copy the zsign binary from the zsign_builder stage
COPY --from=zsign_builder /app/ioszsign/zsign /app/zsign

# Create necessary directories
RUN mkdir -p logs tmp/dev internal/config

# Copy go.mod for project root detection
COPY go.mod go.sum go.work go.work.sum ./

# Copy all necessary directories
COPY internal/config/ /app/internal/config/
COPY thrid/ /app/thrid/
COPY scripts/ /app/scripts/
COPY run-dev.sh /app/

# Create necessary directories with proper permissions
RUN mkdir -p /app/thrid/log /app/thrid/apppath /app/thrid/downpath && \
    mkdir -p /app/tmp/dev /app/logs && \
    chmod -R 755 /app/tmp /app/logs /app/thrid /app/scripts /app/ioszsign && \
    chmod +x /app/run-dev.sh /app/build-signature /app/build-signature-dev /app/scripts/*.sh

# Set environment variables
ENV HTTP_PORT=8080
ENV LOG_LEVEL=info
ENV GIN_MODE=release

# Expose the application ports
EXPOSE 8080 9090

# Default to production mode, but can be overridden for development
# For development: docker run -e MODE=dev image_name
# For production: docker run image_name (default)
CMD if [ "$MODE" = "dev" ]; then \
        echo "🚀 Starting in development mode..." && \
        ./run-dev.sh; \
    else \
        echo "🚀 Starting in production mode..." && \
        ./build-signature; \
    fi
