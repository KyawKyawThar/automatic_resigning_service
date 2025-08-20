#!/bin/bash

# Simple iOS Signing Test Script
# Tests the iOS signing flow with just an IPA file (no certificates)
# Uses MinIO server for test files

echo "🧪 Testing iOS Signing Flow with IPA file only..."
echo "=================================================="

# MinIO configuration
MINIO_BASE_URL="http://206.238.118.2:10181/build-signature/android_ios_files"

echo "✅ Using MinIO server at: $MINIO_BASE_URL"

# Test 1: Basic iOS resign without certificates
echo ""
echo "📱 Test 1: Basic iOS resign (IPA only, no certificates)"
echo "--------------------------------------------------------"

curl -X POST http://localhost:8080/api/resign/app/resignandbuild \
  -H "Content-Type: application/json" \
  -d '{
    "code": "IOS_SIMPLE_TEST_001",
    "platform": "ios",
    "appUrl": "'$MINIO_BASE_URL'/sample.ipa",
    "projectName": "TestIOSSimple",
    "desUrl": "https://example.com/signed_app.ipa"
  }' | jq '.'

echo ""
echo "📱 Test 2: iOS replace and resign (IPA only, no certificates)"
echo "-------------------------------------------------------------"

curl -X POST http://localhost:8080/api/resign/replaceandresign/ios \
  -H "Content-Type: application/json" \
  -d '{
    "code": "IOS_REPLACE_TEST_001",
    "platform": "ios",
    "appUrl": "'$MINIO_BASE_URL'/sample.ipa",
    "appKey": "testappkey",
    "versionName": "1.0.0",
    "projectName": "TestIOSReplace",
    "desUrl": "https://example.com/signed_app.ipa"
  }' | jq '.'

echo ""
echo "📱 Test 3: iOS with certificates (if available)"
echo "------------------------------------------------"

curl -X POST http://localhost:8080/api/resign/replaceandresign/ios \
  -H "Content-Type: application/json" \
  -d '{
    "code": "IOS_FULL_TEST_001",
    "platform": "ios",
    "appUrl": "'$MINIO_BASE_URL'/sample.ipa",
    "signUrl": "'$MINIO_BASE_URL'/cert.p12",
    "signPassword": "password123",
    "appKey": "testappkey",
    "versionName": "1.0.0",
    "projectName": "TestIOSFull",
    "desUrl": "https://example.com/signed_app.ipa",
    "disUrl": "'$MINIO_BASE_URL'/distribution.cer"
  }' | jq '.'

echo ""
echo "=================================================="
echo "🏁 iOS Tests Completed!"

echo ""
echo "💡 Notes:"
echo "   - Tests use files from MinIO server: $MINIO_BASE_URL"
echo "   - The actual signing will fail with mock files"
echo "   - Check the logs to see the folder structure changes"
echo "   - Use a real IPA file for full testing" 