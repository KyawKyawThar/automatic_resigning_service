#!/bin/bash

# Set PATH to ensure basic commands are available
export PATH="/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin:$PATH"

# Configuration constants
readonly SCRIPT_NAME="buildSignature"
readonly DEV_BINARY="build-signature-dev"
readonly DEFAULT_PORT=8080
readonly DEFAULT_LOG_LEVEL="info"
readonly LOG_DIR="logs"
readonly TEMP_DIR="/tmp/signing"

# Colors for better output
readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly BLUE='\033[0;34m'
readonly NC='\033[0m' # No Color

# Utility functions
log_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

log_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

log_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

log_error() {
    echo -e "${RED}❌ $1${NC}"
}

log_header() {
    echo -e "${BLUE}🚀 $1${NC}"
    echo "================================================"
}

# Kill existing processes
kill_existing_servers() {
    log_info "Killing existing servers..."
    pkill -f "${SCRIPT_NAME}-dev" 2>/dev/null || true
    pkill -f "${SCRIPT_NAME}" 2>/dev/null || true
    sleep 2

    # Check if any processes are still running
    if pgrep -f "${SCRIPT_NAME}" > /dev/null; then
        log_warning "Some processes still running, force killing..."
        pkill -9 -f "${SCRIPT_NAME}" 2>/dev/null || true
        sleep 1
    fi
    
    log_success "All existing servers killed"
}

# Setup directories and permissions
setup_environment() {
    log_info "Setting up directories..."
    mkdir -p "${LOG_DIR}"
    mkdir -p "${TEMP_DIR}"

    log_info "Setting script permissions..."
    if [ -d "scripts" ]; then
        chmod +x scripts/*.sh
    else
        log_warning "scripts directory not found"
    fi
}

# Build application
build_application() {
    echo ""
    log_info "Building application..."

    # Check if we're in a Docker environment with pre-built binaries
    if [ -f "./${DEV_BINARY}" ] && [ ! -x "$(command -v go)" ]; then
        log_info "Docker environment detected with pre-built binary"
        log_success "Using existing ${DEV_BINARY} binary"
        return 0
    fi

    if [ ! -f "go.mod" ]; then
        log_error "go.mod not found! Make sure you're in the project root directory."
        return 1
    fi

    if ! go build -o "${DEV_BINARY}" ./cmd/; then
        log_error "Build failed!"
        return 1
    fi

    log_success "Build successful!"
    return 0
}

# Display configuration
show_configuration() {
    echo ""
    log_info "Configuration:"
    echo "   📡 HTTP Port: ${HTTP_PORT}"
    echo "   📋 Log Level: ${LOG_LEVEL}"
    echo "   📂 Log Directory: ./${LOG_DIR}"
}

# Display endpoints
show_endpoints() {
    echo ""
    log_info "Starting server on port ${HTTP_PORT}..."
    echo "📋 API endpoints available at:"
    echo "   🔍 Health Check: http://localhost:${HTTP_PORT}/health"
    echo "   📱 Android Signing: http://localhost:${HTTP_PORT}/app/resignandbuild"
    echo ""
    echo "💡 Press Ctrl+C to stop the server"
    echo ""
}

# Main execution
main() {
    log_header "Starting buildSignature in development mode"

    # Set environment variables for development
    export HTTP_PORT=${HTTP_PORT:-${DEFAULT_PORT}}
    export LOG_LEVEL=${LOG_LEVEL:-${DEFAULT_LOG_LEVEL}}

    kill_existing_servers
    setup_environment

    if ! build_application; then
        exit 1
    fi

    show_configuration
    show_endpoints

    # Start the application in dev mode
    if [ ! -f "./${DEV_BINARY}" ]; then
        log_error "Binary not found: ./${DEV_BINARY}"
        exit 1
    fi

    log_header "Starting application in DEVELOPMENT mode..."
    "./${DEV_BINARY}" --dev
}

# Run main function
main "$@"
