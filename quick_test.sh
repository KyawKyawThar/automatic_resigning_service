#!/bin/bash

# Quick test runner - just the essential tests
# Usage: ./quick_test.sh [minio|oss|both]

set -e

cd "$(dirname "$0")"

echo "🧪 Quick Storage Tests"

# Run unit tests first
echo "📋 Running unit tests..."
go test ./internal/service -v -run "TestWorkflowService_Upload|TestWorkflowService_Download" -short

case "${1:-both}" in
    "minio")
        echo "🗄️  Testing MinIO only..."
        go test ./internal/service -v -run "TestRealMinIOIntegration"
        ;;
    "oss")
        echo "☁️  Testing OSS only..."
        go test ./internal/service -v -run "TestRealOSSIntegration"
        ;;
    "both"|*)
        echo "🔄 Testing both MinIO and OSS..."
        go test ./internal/service -v -run "TestRealMinIOIntegration|TestRealOSSIntegration"
        ;;
esac

echo "✅ Quick tests completed!"
