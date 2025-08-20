# Docker Setup Guide

This project supports both development and production Docker environments.

## Fixed Issues

- **Docker Registry Issue**: Changed from `ubuntu:20.04` to `alpine:3.18` to avoid Docker Hub registry unavailability
- **Multi-environment Support**: Added support for both development and production modes
- **zsign Integration**: Properly builds and includes the zsign utility
- **Development Script Integration**: Uses `run-dev.sh` for development mode

## Quick Start

### Development Mode
```bash
# Using docker-compose (recommended)
make docker_dev
# or
docker-compose -f docker-compose.dev.yaml up --build

# Using direct docker run
docker build -t build-signature:latest .
docker run -e MODE=dev -p 8080:8080 -p 9090:9090 build-signature:latest
```

### Production Mode
```bash
# Using docker-compose (recommended)
make docker_prod
# or
docker-compose up --build

# Using direct docker run
docker build -t build-signature:latest .
docker run -p 8080:8080 -p 9090:9090 build-signature:latest
```

## Available Make Commands

```bash
# Local development
make run_app           # Run Go app locally in dev mode
make run_dev_script    # Run using run-dev.sh script

# Docker development
make docker_build      # Build Docker image
make docker_dev        # Start development environment
make docker_prod       # Start production environment
make docker_stop_dev   # Stop development containers
make docker_stop_prod  # Stop production containers
make docker_clean      # Clean up all containers and volumes

# Testing
make go_test_verbose   # Run tests with verbose output
make go_test_clean     # Clean test cache and run tests
```

## Environment Variables

### Development Mode
- `MODE=dev`
- `GIN_MODE=debug`
- `LOG_LEVEL=debug`
- `HTTP_PORT=8080`
- `GRPC_PORT=9090`

### Production Mode
- `MODE=production`
- `GIN_MODE=release`
- `LOG_LEVEL=info`
- `HTTP_PORT=8080`
- `GRPC_PORT=9090`

## Docker Compose Files

- `docker-compose.yaml` - Production configuration
- `docker-compose.dev.yaml` - Development configuration

## Volume Mounts

Both configurations mount:
- `./logs:/app/logs` - Application logs
- `./tmp:/app/tmp` - Temporary files
- `./thrid:/app/thrid` - Third-party tools and configurations

Development additionally mounts:
- `./internal/config:/app/internal/config` - Configuration files for hot reload

## Ports

- `8080` - HTTP API port
- `9090` - gRPC port (if applicable)

## Troubleshooting

### Docker Registry Issues
If you encounter "Service Unavailable" errors with Docker Hub:
1. The Dockerfile now uses Alpine Linux instead of Ubuntu
2. Try building with `--no-cache` flag: `docker build --no-cache -t build-signature:latest .`
3. Check your internet connection and Docker daemon status

### Build Issues
1. Ensure all required files are present:
   - `go.mod`, `go.sum`
   - `internal/config/` directory
   - `ioszsign/` directory
   - `scripts/` directory
   - `run-dev.sh` script

2. Check file permissions:
   ```bash
   chmod +x run-dev.sh scripts/*.sh
   ```

### Development vs Production
- **Development**: Uses `run-dev.sh`, builds with debug symbols, verbose logging
- **Production**: Uses optimized binary, minimal logging, release mode
