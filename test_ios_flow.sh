#!/bin/bash

echo "🚀 Starting buildSignature service..."
echo "================================================================"

# Check if service is already running
if curl -s http://localhost:8080/api/resign/health > /dev/null 2>&1; then
    echo "✅ Service is already running on port 8080"
else
    echo "🔄 Starting service with run-dev.sh..."
    # Start the service in background
    ./run-dev.sh &
    SERVICE_PID=$!
    
    echo "⏳ Waiting for service to start..."
    # Wait for service to be ready
    for i in {1..30}; do
        if curl -s http://localhost:8080/api/resign/health > /dev/null 2>&1; then
            echo "✅ Service started successfully!"
            break
        fi
        echo "⏳ Waiting... ($i/30)"
        sleep 2
    done
    
    if ! curl -s http://localhost:8080/api/resign/health > /dev/null 2>&1; then
        echo "❌ Failed to start service. Please check logs."
        exit 1
    fi
fi

echo ""
echo "🧪 Testing buildSignature APIs with REAL URLs from Documentation"
echo "================================================================"
echo ""

# Test 1: /resignandbuild API (using test endpoint without signature verification)
echo "📱 Testing /resignandbuild API (test endpoint)..."
echo "Endpoint: POST http://localhost:8080/api/resign/app/test/resignandbuild"
echo ""

RESIGN_RESPONSE=$(curl -s -X POST http://localhost:8080/api/resign/app/test/resignandbuild \
  -H "Content-Type: application/json" \
  -d '{
    "code": "IOS_BASIC_001",
    "platform": "ios",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
    "signURL": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.p12",
    "signPassword": "password123",
    "projectName": "TestIOSBasic",
    "packageName": "ios package",
    "versionName": "1.2.3",
    "desUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/example.mobileprovision"
  }')

echo "Response:"
echo "$RESIGN_RESPONSE" | jq '.' 2>/dev/null || echo "$RESIGN_RESPONSE"
echo ""

# Test 2: /replaceandresign/ios API
echo "🔄 Testing /replaceandresign/ios API..."
echo "Endpoint: POST http://localhost:8080/api/resign/replaceandresign/ios"
echo ""

REPLACE_RESPONSE=$(curl -s -X POST http://localhost:8080/api/resign/replaceandresign/ios \
  -H "Content-Type: application/json" \
  -d '{
    "code": "IOS_FULL_TEST_001",
    "platform": "ios",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
    "signFile": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.p12",
    "signPassword": "password123",
    "appKey": "testappkey",
    "versionName": "1.0.0",
    "projectName": "TestIOSFull",
    "desUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/example.mobileprovision",
    "resourceUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/resources.zip",
    "disUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/example.mobileprovision"
  }')

echo "Response:"
echo "$REPLACE_RESPONSE" | jq '.' 2>/dev/null || echo "$REPLACE_RESPONSE"
echo ""

# Test 3: Health Check
echo "🏥 Testing Health Check..."
echo "Endpoint: GET http://localhost:8080/api/resign/health"
echo ""

HEALTH_RESPONSE=$(curl -s http://localhost:8080/api/resign/health)
echo "Response:"
echo "$HEALTH_RESPONSE" | jq '.' 2>/dev/null || echo "$HEALTH_RESPONSE"
echo ""

echo "✅ Testing completed!"
echo ""
echo "📋 Summary:"
echo "- /resignandbuild (test): iOS resign and build API (NO signature verification)"
echo "- /replaceandresign/ios: iOS replace and resign API"
echo "- Health check: Service status"
echo ""
echo "📖 To view detailed logs:"
echo "tail -f logs/channel-resign-service.log"
echo ""
echo "📚 Using payloads from iOS_SIGNING_FLOW_DOCUMENTATION.md"
echo ""
echo "🔍 Note: All payloads now align with the documentation:"
echo "   - Added missing fields: versionName, packageName"
echo "   - Fixed URLs to use sample.p12 and correct mobileprovision files"
echo "   - Added resourceUrl for replaceandresign API"
echo "   - Both desUrl and disUrl point to .mobileprovision files as required"

# If we started the service, offer to stop it
if [ ! -z "$SERVICE_PID" ]; then
    echo ""
    echo "🤔 Do you want to stop the service? (y/n)"
    read -r response
    if [[ "$response" =~ ^[Yy]$ ]]; then
        echo "🛑 Stopping service..."
        kill $SERVICE_PID
        echo "✅ Service stopped"
    else
        echo "✅ Service continues running on port 8080"
    fi
fi
