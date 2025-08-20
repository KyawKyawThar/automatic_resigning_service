# buildSignature API Documentation

## Overview

The buildSignature service provides Android app signing and repackaging capabilities via REST API endpoints.

## Base URL

```
http://localhost:8080
```

## Endpoints

### 1. New Primary Endpoint

#### POST /app/resignandbuild

Submit an Android app for signing and building with comprehensive configuration.

**Request Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
    "code": "TEST001",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.apk", 
    "signUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.keystore",
    "signPassword": "password123",
    "alias": "upload",
    "aliasPassword": "password123", 
    "packageName": "com.example.app",
    "versionCode": "1",
    "versionName": "1.0.0",
    "projectName": "TestProject",
    "desUrl": "https://example.com/signed_app.apk"
}
```

**Field Descriptions:**
- `code` (string, required): Unique job identifier/code
- `appUrl` (string, required): URL to download APK file
- `signUrl` (string, required): URL to download keystore file
- `signPassword` (string, required): Keystore password
- `alias` (string, required): Key alias in keystore
- `aliasPassword` (string, required): Key alias password
- `packageName` (string, required): Android package name
- `versionCode` (string, required): App version code
- `versionName` (string, required): App version name
- `projectName` (string, required): Project name
- `desUrl` (string, required): Destination URL for signed APK

**Response (202 Accepted):**
```json
{
    "job_id": "4b26bee4-b0d5-43f0-844d-9846c79c6a76",
    "status": "pending", 
    "message": "Android signing job submitted successfully"
}
```

**Response (400 Bad Request):**
```json
{
    "error": "Invalid request payload",
    "details": "Key: 'AndroidSigningRequest.AppURL' Error:Field validation for 'AppURL' failed on the 'required' tag"
}
```

### 2. Health Check Endpoints

#### GET /health

General service health check.

**Response:**
```json
{
    "status": "healthy",
    "service": "build-signature-go"
}
```

## Error Responses

### 400 Bad Request
- Invalid JSON payload
- Missing required fields
- Invalid field values

### 500 Internal Server Error
- Service unavailable
- Processing errors

## Testing Examples

### Test New Endpoint
```bash
curl -X POST "http://localhost:8080/app/resignandbuild" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "TEST001",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.apk", 
    "signUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.keystore",
    "signPassword": "password123",
    "alias": "upload",
    "aliasPassword": "password123", 
    "packageName": "com.example.app",
    "versionCode": "1",
    "versionName": "1.0.0",
    "projectName": "TestProject",
    "desUrl": "https://example.com/signed_app.apk"
  }'
```

### Test Health Check
```bash
curl http://localhost:8080/health
```

## Development

### Running the Service

```bash
# Development mode (without external dependencies)
go build -tags dev -o build-signature-dev ./cmd/
HTTP_PORT=8080 ./build-signature-dev --dev

# Production mode
go build -o build-signature ./cmd/
HTTP_PORT=8080 ./build-signature
```

### Testing

```bash
# Run comprehensive API tests
bash test-api.sh

# Test individual endpoint
go run test_client.go
```

## Test Files and Examples

### MinIO Test Files

The project uses MinIO cloud storage for test files:

**MinIO Server:** `http://206.238.118.2:10181/build-signature/android_ios_files`

### Available Test Files

| File | Size | Description |
|------|------|-------------|
| `sample.apk` | 11.9 MB | Real Android APK (F-Droid 1.21.1) |
| `medium.apk` | 11.9 MB | Test APK for medium-sized tests |
| `small.apk` | 11.9 MB | Test APK for small-sized tests |
| `simple_test.apk` | 11.9 MB | Simple test APK for quick tests |
| `sample.keystore` | 1.5 KB | Original keystore for sample.apk |
| `medium.keystore` | 2.7 KB | Test keystore (standard credentials) |
| `small.keystore` | 2.7 KB | Test keystore (standard credentials) |
| `simple_test.keystore` | 2.7 KB | Test keystore (standard credentials) |

### Working Test Examples

**Test 1: Sample APK with Sample Keystore**
```bash
curl -X POST "http://localhost:8080/app/resignandbuild" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "TEST001",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.apk",
    "signUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.keystore",
    "signPassword": "password123", 
    "alias": "upload",
    "aliasPassword": "password123",
    "packageName": "com.example.app",
    "versionCode": "1",
    "versionName": "1.0.0",
    "projectName": "SampleTestProject",
    "desUrl": "https://example.com/sample_signed.apk"
  }'
```

**Test 2: Medium APK with Medium Keystore**
```bash
curl -X POST "http://localhost:8080/app/resignandbuild" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "TEST002",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/medium.apk",
    "signUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/medium.keystore",
    "signPassword": "password123",
    "alias": "upload", 
    "aliasPassword": "password123",
    "packageName": "com.example.medium",
    "versionCode": "2",
    "versionName": "2.0.0",
    "projectName": "MediumTestProject", 
    "desUrl": "https://example.com/medium_signed.apk"
  }'
```

**Test 3: Small APK with Small Keystore**
```bash
curl -X POST "http://localhost:8080/app/resignandbuild" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "TEST003",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/small.apk",
    "signUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/small.keystore", 
    "signPassword": "password123",
    "alias": "upload",
    "aliasPassword": "password123",
    "packageName": "com.example.small",
    "versionCode": "1", 
    "versionName": "1.0.0",
    "projectName": "SmallTestProject",
    "desUrl": "https://example.com/small_signed.apk"
  }'
```

**Test 4: Simple Test APK with Simple Test Keystore**
```bash
curl -X POST "http://localhost:8080/app/resignandbuild" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "TEST004",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/simple_test.apk",
    "signUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/simple_test.keystore",
    "signPassword": "password123",
    "alias": "upload",
    "aliasPassword": "password123", 
    "packageName": "com.example.simpletest",
    "versionCode": "1",
    "versionName": "1.0.0",
    "projectName": "SimpleTestProject",
    "desUrl": "https://example.com/simple_test_signed.apk"
  }'
```

### Standard Test Credentials

All test keystore files use consistent credentials:
- **Keystore Password**: `password123`
- **Key Alias**: `upload`
- **Key Alias Password**: `password123`

### Expected Success Response

All test examples should return:
```json
{
    "job_id": "uuid-generated-id",
    "status": "pending",
    "message": "Android signing job submitted successfully"
}
```

The signing process includes:
1. **Download**: APK and keystore files from URLs
2. **Decompile**: APK using apktool 2.9.3
3. **Repack**: APK using apktool 2.9.3  
4. **Sign**: APK using apksigner with provided keystore
5. **Upload**: Signed APK to destination URL (mocked in dev mode)

## Notes

- The service runs in dev mode without requiring external dependencies (DB, Redis, Kafka)
- Apollo configuration failures are ignored in dev mode with fallback configuration
- Async job processing is simulated with goroutines in dev mode
- File downloads and uploads are mocked in dev mode
- Shell scripts for signing workflow are available in the `scripts/` directory
