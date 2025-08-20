# MinIO Test Files for buildSignature Testing

This directory contains test utilities for the buildSignature Android Signing Service using MinIO cloud storage.

## Test Files

### Test Scripts
- **`test_android_api.sh`** - Comprehensive Android API testing script
- **`test_ios_simple.sh`** - Simple iOS testing script  
- **`test_resign_ipa_public.sh`** - iOS resign testing script
- **`test_files/`** - Directory containing test files (now hosted on MinIO)

### Configuration  
- **`go.mod`** - Go module file for test utilities
- **`README.md`** - This documentation file

## Using MinIO Test Files

The project uses MinIO cloud storage for test files, eliminating the need for local file servers:

**MinIO Server:** `http://206.238.118.2:10181/build-signature/android_ios_files`

### Quick Start
```bash
# Run Android tests with MinIO
cd tests
./test_android_api.sh -s

# Run iOS tests with MinIO  
./test_ios_simple.sh

# Run with custom MinIO URL
./test_android_api.sh -m http://custom-minio:9000/bucket
```

### Test Options

The test scripts support various options:

```bash
# Safe mode (recommended)
./test_android_api.sh -s

# Quick mode (essential tests only)
./test_android_api.sh -q

# Verbose output
./test_android_api.sh -v

# Custom MinIO URL
./test_android_api.sh -m http://custom-minio:9000/bucket
```

## MinIO Test Files

The MinIO server hosts all test files needed by the signing service:

### Available Test Files
- **`sample.apk`** - Real Android APK file for testing
- **`medium.apk`** - Test APK for medium-sized tests
- **`small.apk`** - Test APK for small-sized tests
- **`sample.keystore`** - Java keystore for Android signing
- **`medium.keystore`** - Test keystore with standard credentials
- **`small.keystore`** - Test keystore with standard credentials
- **`simple_test.keystore`** - Test keystore with standard credentials
- **`cert.p12`** - PKCS#12 certificate for iOS testing
- **`distribution.cer`** - iOS distribution certificate
- **`sample.ipa`** - iOS application file for testing

### Test Credentials
- **Keystore Password**: `password123`
- **Key Alias**: `upload`
- **Key Password**: `password123`

### MinIO URLs
All test files are accessible via:
`http://206.238.118.2:10181/build-signature/android_ios_files/{filename}`

Examples:
- `http://206.238.118.2:10181/build-signature/android_ios_files/sample.apk`
- `http://206.238.118.2:10181/build-signature/android_ios_files/medium.keystore`
- `http://206.238.118.2:10181/build-signature/android_ios_files/cert.p12`

## Usage Example

```bash
# Run Android tests with MinIO files
./test_android_api.sh -s

# Test specific endpoints
curl -X POST http://localhost:8080/api/resign/app/resignandbuild \
  -H "Content-Type: application/json" \
  -d '{
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.apk",
    "signUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.keystore",
    "signPassword": "password123"
  }'

# Access test files directly
curl -I http://206.238.118.2:10181/build-signature/android_ios_files/sample.apk
curl -I http://206.238.118.2:10181/build-signature/android_ios_files/medium.keystore
```

## Prerequisites

1. **Go Environment**: Go must be installed to run test scripts
2. **Network Access**: Tests require internet access to MinIO server
3. **API Server**: The buildSignature service must be running on localhost:8080

## Troubleshooting

### MinIO Connection Issues
If tests fail to access MinIO files:
```bash
# Test MinIO connectivity
curl -I http://206.238.118.2:10181/build-signature/android_ios_files/sample.apk

# Use custom MinIO URL if needed
./test_android_api.sh -m http://your-minio-server:9000/bucket
```

### Test Script Issues
- Ensure you're in the tests directory
- Check script permissions: `chmod +x test_android_api.sh`
- Verify API server is running: `curl http://localhost:8080/api/resign/health`

## Development Notes

This directory serves as a testing utility for the buildSignature Android Signing Service. The MinIO integration provides reliable cloud-based test files that can be used for development and testing of the main application.

### Integration with Main Service
The MinIO URLs can be used in API requests to the main service:
```json
{
  "code": "TEST001",
  "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.apk",
  "signUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.keystore",
  "signPassword": "password123",
  "alias": "upload",
  "aliasPassword": "password123"
}
```

### Benefits of MinIO Integration
- **No Local Setup**: No need to run local file servers
- **Reliable Access**: Cloud-based storage with high availability
- **Consistent URLs**: Same URLs work across all environments
- **Simplified Testing**: Just run test scripts directly

### Test Output Format
The test scripts use emoji indicators for easy reading:
- ✅ Success
- ❌ Error/Failure  
- 🧪 Test execution
- 🚀 Server operations
- 📁 File operations
