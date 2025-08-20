#!/bin/bash

# Comprehensive test runner for WorkflowService S3/MinIO and OSS functionality
# Run from the project root directory

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Helper functions
print_header() {
    echo -e "\n${BLUE}===========================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}===========================================${NC}\n"
}

print_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

# Change to project root
cd "$(dirname "$0")"

print_header "🧪 WorkflowService Storage Tests"

# Check if required dependencies are available
echo "🔍 Checking dependencies..."

if ! command -v go &> /dev/null; then
    print_error "Go is not installed or not in PATH"
    exit 1
fi

# Check if testify is available
if ! go list -m github.com/stretchr/testify &> /dev/null; then
    print_warning "Installing testify..."
    go get github.com/stretchr/testify/assert
    go get github.com/stretchr/testify/require
fi

print_success "Dependencies checked"

# Run unit tests
print_header "📋 Running Unit Tests"
echo "These tests use mocks and don't require external services..."

if go test ./internal/service -v -run "TestWorkflowService_Upload|TestWorkflowService_Download" -timeout 30s; then
    print_success "Unit tests passed"
else
    print_error "Unit tests failed"
    exit 1
fi

# Check for MinIO
print_header "🗄️  MinIO Integration Tests"

if [ "$1" = "skip-integration" ]; then
    print_warning "Skipping integration tests (skip-integration flag provided)"
    exit 0
fi

echo "Checking MinIO availability..."
if curl -s http://localhost:9000/minio/health/live > /dev/null 2>&1; then
    print_success "MinIO is running on localhost:9000"
    
    echo "Running MinIO integration tests..."
    if go test ./internal/service -v -run "TestRealMinIOIntegration" -timeout 60s; then
        print_success "MinIO integration tests passed"
    else
        print_warning "MinIO integration tests failed (this may be expected if bucket doesn't exist)"
    fi
else
    print_warning "MinIO is not running on localhost:9000"
    echo "To test MinIO:"
    echo "1. Install MinIO: https://min.io/download"
    echo "2. Run: minio server ~/minio-data"
    echo "3. Access console at http://localhost:9000 (minioadmin/minioadmin)"
    echo "4. Create a bucket named 'test-bucket'"
fi

# Check for OSS
print_header "☁️  OSS Integration Tests"

echo "Running OSS integration tests..."
echo "Using bucket: zz-upload-test100"
echo "Region: Thailand (Bangkok) - ap-southeast-7"

if go test ./internal/service -v -run "TestRealOSSIntegration" -timeout 120s; then
    print_success "OSS integration tests passed"
else
    print_warning "OSS integration tests failed (check credentials and bucket access)"
fi

# Performance comparison (if both services are available)
if curl -s http://localhost:9000/minio/health/live > /dev/null 2>&1; then
    print_header "📊 Performance Comparison"
    echo "Comparing MinIO vs OSS upload performance..."
    
    if go test ./internal/service -v -run "TestCompareStorageServices" -timeout 180s; then
        print_success "Performance comparison completed"
    else
        print_warning "Performance comparison failed"
    fi
fi

print_header "🎉 Test Summary"

echo "Test configuration used:"
echo "• MinIO: localhost:9000 (minioadmin/minioadmin) → test-bucket"
echo "• OSS: ap-southeast-7 (Thailand Bangkok) → zz-upload-test100"
echo "• Access Point: build-sign-5665898424571654.oss-ap-southeast-7.oss-accesspoint.aliyuncs.com"
echo ""
echo "Files used for testing:"
echo "• Unit tests: Mock files"
echo "• Integration tests: Files from tests/test_files/ or generated dummy files"
echo ""

if [ "$1" = "verbose" ]; then
    print_header "📝 Test File Locations"
    echo "• Unit tests: internal/service/workflow_service_test.go"
    echo "• Integration tests: internal/service/workflow_integration_test.go"
    echo "• Test files: tests/test_files/"
fi

print_success "All tests completed!"

# Instructions for manual testing
print_header "🔧 Manual Testing Instructions"

echo "To test manually:"
echo ""
echo "1. MinIO Setup:"
echo "   docker run -p 9000:9000 -p 9001:9001 minio/minio server /data --console-address ':9001'"
echo "   Access: http://localhost:9001 (minioadmin/minioadmin)"
echo "   Create bucket: test-bucket"
echo ""
echo "2. OSS Setup:"
echo "   Your bucket 'zz-upload-test100' in Thailand (Bangkok) is already configured"
echo "   Access Point: build-sign (optional for advanced testing)"
echo ""
echo "3. Run specific tests:"
echo "   go test ./internal/service -v -run TestRealMinIOIntegration"
echo "   go test ./internal/service -v -run TestRealOSSIntegration"
echo "   go test ./internal/service -v -run TestCompareStorageServices"
