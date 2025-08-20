# BuildSignature - Automated Application Resigning Service

A high-performance Go-based microservice for automated mobile application resigning and repackaging. This service handles both Android APK and iOS IPA applications with comprehensive workflow automation using Kafka for reliable async processing.

## 🎯 Overview

This service implements a sophisticated, asynchronous application signing workflow that:

- **Automates** the complete mobile app resigning process
- **Supports** both Android APK and iOS IPA formats  
- **Provides** enterprise-grade reliability with Kafka messaging
- **Enables** white-labeling and enterprise distribution workflows
- **Delivers** production-ready performance and scalability

### Use Cases

- **Enterprise Distribution**: Re-sign apps with enterprise certificates
- **White-Label Solutions**: Customize and re-brand applications for clients
- **App Store Deployment**: Prepare apps for different distribution channels
- **Development Workflows**: Automated signing in CI/CD pipelines

## 🏗️ Architecture

### High-Level Design

```mermaid
graph TD
    subgraph "Client Layer"
        A[Mobile App Publishers]
        B[Enterprise Clients]  
        C[Development Teams]
    end

    subgraph "API Gateway"
        D[HTTP REST API]
        E[Request Validation]
        F[Authentication]
    end

    subgraph "Processing Engine"
        G[Kafka Message Broker]
        H[Workflow Orchestrator]
        I[Job State Management]
    end

    subgraph "Worker Services"
        J[Download Service]
        K[Decompile Service]
        L[Modify Service]
        M[Build Service]
        N[Sign Service]
        O[Verify Service]
        P[Upload Service]
    end

    subgraph "Storage & Tools"
        Q[S3/OSS Storage]
        R[APK Tools]
        S[iOS Tools]
        T[Code Signing Tools]
    end

    A --> D
    B --> D
    C --> D
    D --> E
    E --> F
    F --> G
    G --> H
    H --> I
    I --> J
    J --> K
    K --> L
    L --> M
    M --> N
    N --> O
    O --> P
    P --> Q
    R --> L
    S --> L
    T --> N
```

### Workflow Architecture

The service implements a **platform-aware, 8-step asynchronous workflow** where each step is handled by dedicated Kafka consumers:

#### Platform Routing

The `/resignandbuild` endpoint uses intelligent platform routing based on the `platform` parameter:

```mermaid
graph TD
    A[POST /resignandbuild] --> B{Check Platform}
    B -->|android| C[AndroidHandler.ResignAndBuild]
    B -->|ios| D[ResignHandler.ResignAndBuild]
    B -->|default/empty| C
    B -->|invalid| E[400 Error Response]
    
    C --> F[Android Workflow]
    D --> G[iOS Workflow]
    F --> H[FirmType Routing]
    G --> I[Resource Replacement]
```

#### Workflow Steps

1. **📥 Download** - Downloads APK/IPA and signature files from URLs
2. **📦 Decompile** - Decompiles APK using apktool or unzips IPA  
3. **✏️ Modify** - Updates app metadata, manifests, and resources
4. **🔨 Build** - Repackages the modified application
5. **🔐 Sign** - Applies new digital signature and certificates
6. **✅ Verify** - Validates signature integrity and app structure
7. **☁️ Upload** - Stores final app to cloud storage (S3/OSS)
8. **🎉 Complete** - Sends completion notifications and cleanup

### Conditional Routing & Hardening

The service supports **intelligent conditional routing** based on the `firmType` parameter. After the 'modify' step, the workflow automatically routes jobs to appropriate hardening processes:

#### Hardening Flow Types

| FirmType | Value | Routing Path | Description |
|----------|-------|--------------|-------------|
| **Standard** | 0, 1, 2 | `modify → build` | No hardening required |
| **APK Hardening** | 3 | `modify → harden-apk → build` | Standard APK protection |
| **Custom Hardening** | 4 | `modify → harden-custom → build` | Custom hardening scripts |
| **Legu Hardening** | 5 | `modify → harden-legu → build` | Legu protection service |
| **Wangyi Hardening** | 6 | `modify → harden-wyfirm → build` | Wangyi (网易) protection |

#### Hardening Workflow Example

```mermaid
graph LR
    A[Modify Step] --> B{Check FirmType}
    B -->|0,1,2| C[Build Step]
    B -->|3| D[Harden-APK]
    B -->|4| E[Harden-Custom]  
    B -->|5| F[Harden-Legu]
    B -->|6| G[Harden-Wangyi]
    D --> C
    E --> C
    F --> C
    G --> C
```

**Usage Example with Hardening:**
```json
{
    "firmType": 4,
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.apk",
    "signUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.keystore",
    // ... other fields
}
```

### Kafka Topics

| Topic | Purpose | Message Type |
|-------|---------|--------------|
| `resign-and-build` | Job initiation and coordination | `SigningJob` |
| `resign-results` | Final results and callbacks | `JobResult` |
| `resign-harden-apk` | APK hardening workflow | `JobState` |
| `resign-harden-custom` | Custom hardening workflow | `JobState` |
| `resign-harden-legu` | Legu hardening workflow | `JobState` |
| `resign-harden-wyfirm` | Wangyi hardening workflow | `JobState` |

## 🚀 API Endpoints

### Cross-Platform Application Resigning

#### POST `/api/resign/app/resignandbuild`

Submit an application for automated resigning and repackaging. Supports both Android APK and iOS IPA formats through platform-aware routing.

**Request Format:**
```json
{
    "platform": "android",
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
    "firmType": 3,
    "desUrl": "https://example.com/signed_app.apk"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `platform` | string | No | Target platform: `"android"` or `"ios"` (defaults to `"android"`) |
| `code` | string | No | Channel/build identifier |
| `appUrl` | string | **Yes** | URL to original application file (APK/IPA) |
| `signUrl` | string | **Yes** | URL to signing certificate (keystore/p12) |
| `signPassword` | string | No | Certificate password |
| `alias` | string | No | Key alias (Android) or certificate name (iOS) |
| `aliasPassword` | string | No | Key password |
| `packageName` | string | No | New package/bundle identifier |
| `versionCode` | string | No | App version code |
| `versionName` | string | No | App version name |
| `projectName` | string | No | Project identifier |
| `firmType` | int | No | Android hardening type (3-6, see hardening section) |
| `resourceUrl` | string | No | iOS resource bundle URL for white-labeling |
| `desUrl` | string | No | Callback URL for completion |

**Response:**
```json
{
    "code": http.StatusOK,
    "data": {
        "job_id": "302fe422-4c29-4010-b126-284fc2bec801",
        "message": "测试任务已提交，正在处理中",
        "status": "queued"
    }
}
```

#### Platform-Specific Examples

**Android Request with Hardening:**
```json
{
    "platform": "android",
    "appUrl": "https://example.com/app.apk",
    "signUrl": "https://example.com/keystore.jks",
    "signPassword": "password123",
    "alias": "mykey",
    "aliasPassword": "keypass123",
    "packageName": "com.example.app",
    "firmType": 4,
    "desUrl": "https://callback.example.com/android"
}
```

**iOS Request with Resource Replacement:**
```json
{
    "platform": "ios",
    "appUrl": "https://example.com/app.ipa",
    "signUrl": "https://example.com/cert.p12",
    "signPassword": "certpass123",
    "resourceUrl": "https://example.com/new-resources.zip",
    "packageName": "com.client.app",
    "versionCode": "1.2.0",
    "desUrl": "https://callback.example.com/ios"
}
```

**Cross-Platform curl Examples:**

```bash
# Android APK signing
curl -X POST http://localhost:8080/api/resign/app/resignandbuild \
  -H "Content-Type: application/json" \
  -d '{
    "platform": "android",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.apk",
    "signUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.keystore",
    "signPassword": "password123",
    "firmType": 3
  }'

# iOS IPA signing
curl -X POST http://localhost:8080/api/resign/app/resignandbuild \
  -H "Content-Type: application/json" \
  -d '{
    "platform": "ios",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
    "signUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/cert.p12",
    "signPassword": "password123",
    "resourceUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/resources.zip"
  }'
```

#### POST `/api/resign/replaceandresign/android`

Replace resources and resign an Android application.

**Request Format:**
```json
{
    "id": 1,
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/medium.apk",
    "resourceUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.apk",
    "signFile": "http://206.238.118.2:10181/build-signature/android_ios_files/medium.keystore",
    "signPassword": "password123",
    "alias": "upload",
    "aliasPassword": "password123",
    "packageName": "com.example.replaced",
    "versionCode": "2",
    "version": "2.0.0",
    "projectName": "ReplacedProject"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | number | No | Request identifier |
| `appUrl` | string | **Yes** | URL to original APK |
| `resourceUrl` | string | No | URL to replacement resources |
| `signFile` | string | **Yes** | URL to keystore file |
| `signPassword` | string | No | Keystore password |
| `alias` | string | No | Key alias |
| `aliasPassword` | string | No | Key password |
| `packageName` | string | No | New package name |
| `versionCode` | string | No | App version code |
| `version` | string | No | App version name |
| `projectName` | string | No | Project name |

### iOS Application Resigning

#### POST `/api/resign/replaceandresign/ios`

Replace resources and resign an iOS application.

**Request Format:**
```json
{
    "code": "IOS_FULL_TEST_001",
    "platform": "ios",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
    "signFile": "http://206.238.118.2:10181/build-signature/android_ios_files/cert.p12",
    "signPassword": "123456",
    "appKey": "testappkey",
    "version": "1.0.0",
    "projectName": "TestIOSFull",
    "disUrl": "http://206.238.118.2:10181/build-signature/example.com/signed_app.mobileprovision",
    "resourceUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/resources.zip"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `code` | string | No | Unique job identifier |
| `platform` | string | No | Platform identifier (should be "ios") |
| `appUrl` | string | **Yes** | URL to original IPA file |
| `signFile` | string | **Yes** | URL to p12 certificate file |
| `signPassword` | string | **Yes** | p12 certificate password |
| `appKey` | string | No | App key for iOS bundle identifier |
| `version` | string | No | App version name (e.g., "1.0.0") |
| `projectName` | string | No | Project name |
| `disUrl` | string | **Yes** | URL to provisioning profile (.mobileprovision file) - required for iOS signing |
| `resourceUrl` | string | **Yes** | URL to replacement resources ZIP file |

### System Health

#### GET `/api/resign/health`

Check service health and availability.

**Response:**
```json
{
    "code": http.StatusOK,
    "message": "service is healthy",
    "service": "channel-resign-service"
}
```

## � Docker Deployment

### Quick Start with Docker Compose

The service includes a complete Docker Compose setup for easy deployment:

```bash
# Build and start the service
docker compose up --build -d

# Check service status
docker compose ps

# View logs
docker compose logs -f

# Stop the service
docker compose down
```

### Docker Compose Configuration

The `docker-compose.yaml` includes:

- **Build Signature Service**: Main application service
- **Memory Limits**: 2GB container memory limit
- **Port Mapping**: 8080 (HTTP) and 9090 (gRPC)
- **Volume Mounts**: Persistent storage for logs and temporary files
- **Environment Variables**: Configured for containerized deployment

### Container Features

- **Multi-stage Build**: Optimized for minimal image size
- **Java Runtime**: OpenJDK 11 for APK processing tools
- **Memory Optimization**: Conservative Java heap settings for Docker
- **Concurrency Control**: Semaphore-based limiting for resource management
- **Auto-detection**: Environment-aware configuration (Docker vs local)

### Memory Management

The containerized deployment includes sophisticated memory management:

| Component | Memory Allocation | Concurrency Limit |
|-----------|-------------------|-------------------|
| **Decompile Operations** | 128MB heap | Max 2 concurrent |
| **Repack Operations** | 384MB heap | Max 2 concurrent |
| **Total Peak Usage** | ~1GB | Semaphore controlled |
| **Container Limit** | 2GB | Safe margin maintained |

### Production Deployment

For production use, customize the `docker-compose.yaml`:

```yaml
version: '3.8'
services:
  build-signature-service:
    build: .
    ports:
      - "8080:8080"
      - "9090:9090"
    environment:
      - GIN_MODE=release
    deploy:
      resources:
        limits:
          memory: 4G  # Increase for higher throughput
          cpus: '2.0'
        reservations:
          memory: 1G
          cpus: '0.5'
    restart: unless-stopped
    volumes:
      - app_logs:/app/logs
      - app_temp:/app/tmp
volumes:
  app_logs:
  app_temp:
```

## 💻 Development Setup

### Prerequisites

- **Go 1.21+** - Programming language runtime
- **Docker & Docker Compose** - For containerized deployment
- **Apache Kafka** (optional) - Message broker for async processing  
- **Java 8+** - Required for APK tools (included in Docker image)

### Local Development

1. **Clone the repository:**
```bash
git clone <repository-url>
cd buildSignature
```

2. **Install dependencies:**
```bash
go mod download
```

3. **Configure Apollo settings:**
   - Update `internal/config/yaml/dev.yaml` with your settings
   - Set Kafka broker addresses
   - Configure storage paths

4. **Start with Docker Compose (Recommended):**
```bash
# Build and start all services
docker compose up --build -d

# The service will be available at:
# - HTTP API: http://localhost:8080
# - gRPC API: http://localhost:9090
```

**Alternative: Local Development Mode**
```bash
# For local development without Docker
go build -o build-signature-dev cmd/main.go
./build-signature-dev -dev

# Or using the dev script
./run-dev.sh
```

The service will start on `http://localhost:8080` with automatic development path configuration.

### ZSign Setup for iOS Signing

**ZSign** is required for iOS app signing and must be built from source:

```bash
# Make the build script executable
chmod +x scripts/build_zsign.sh

# Build and install zsign to /app/zsign
./scripts/build_zsign.sh
```

**Requirements for ZSign build:**
- Git
- CMake 3.10+
- Make
- C++ compiler (GCC/Clang)

**Note:** The build script requires sudo access to install to `/app/zsign`. In production environments, consider building zsign in a Docker container.

### Auto-Path Detection

The service includes intelligent path detection for development:

- **Automatically detects** when running in development mode
- **Creates** `tmp/dev/app` and `tmp/dev/sign` directories
- **No manual** environment variable setup required
- **Seamlessly works** with Docker container paths in production

## 🧪 Testing

### Automated Test Suite

Run the comprehensive test suite:

```bash
cd tests
./test_android_api.sh                    # Android API tests
./test_android_api.sh -v                 # Verbose output
./test_android_api.sh -t 30              # 30-second timeout
```

**Test Coverage:**
- ✅ **Health Check** - Service availability 
- ✅ **ResignAndBuild** - Full Android workflow (6 test cases)
- ✅ **ReplaceAndResign** - Android replacement workflow (4 test cases)
- ✅ **Error Handling** - Invalid requests and edge cases
- ✅ **Payload Validation** - Required field validation

### MinIO Test Files

The project uses MinIO cloud storage for test files:

**MinIO Server:** `http://206.238.118.2:10181/build-signature/android_ios_files`

**Available Test Files:**

| File | Size | Description |
|------|------|-------------|
| `sample.apk` | 11.9 MB | Real Android APK (F-Droid) |
| `medium.apk` | 11.9 MB | Test APK for medium tests |
| `small.apk` | 11.9 MB | Test APK for small tests |
| `*.keystore` | - | Matching keystores for each APK |
| `cert.p12` | - | iOS certificate for testing |

**Test Credentials:**
- **Keystore Password**: `password123`
- **Key Alias**: `upload`  
- **Key Password**: `password123`

### Manual Testing Examples

**Basic Android Signing:**
```bash
curl -X POST http://localhost:8080/api/resign/app/resignandbuild \
  -H "Content-Type: application/json" \
  -d '{
    "code": "TEST001",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/medium.apk",
    "signUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/medium.keystore", 
    "signPassword": "password123",
    "alias": "upload",
    "aliasPassword": "password123",
    "packageName": "com.example.test",
    "versionCode": "1",
    "versionName": "1.0.0",
    "projectName": "TestProject"
  }'
```

**Android Replace and Resign:**
```bash
curl -X POST http://localhost:8080/api/resign/replaceandresign/android \
  -H "Content-Type: application/json" \
  -d '{
    "id": 1,
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/medium.apk",
    "resourceUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.apk",
    "signFile": "http://206.238.118.2:10181/build-signature/android_ios_files/medium.keystore",
    "signPassword": "password123",
    "alias": "upload",
    "aliasPassword": "password123",
    "packageName": "com.example.replaced",
    "versionCode": "2",
    "version": "2.0.0",
    "projectName": "UpdatedApp"
  }'
```

## 📊 Monitoring & Operations

### Job Tracking

Each job is tracked through its complete lifecycle:

```go
type SigningJob struct {
    ID          string    `json:"id"`
    Code        string    `json:"code"`
    Platform    string    `json:"platform"`
    AppURL      string    `json:"app_url"`
    SignURL     string    `json:"sign_url"`
    Status      string    `json:"status"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
    CompletedAt *time.Time `json:"completed_at"`
}
```

### Kafka Monitoring

Monitor processing through Kafka topics:

```bash
# Check topic messages
kafka-console-consumer --bootstrap-server localhost:9092 --topic resign-results

# Monitor job submissions  
kafka-console-consumer --bootstrap-server localhost:9092 --topic resign-and-build
```

### Logging

Structured logging with different levels:

- **INFO** - Normal operation events
- **WARN** - Non-critical issues  
- **ERROR** - Processing failures
- **DEBUG** - Detailed troubleshooting

Logs are written to `logs/channel-resign-service.log` with automatic rotation.

## 🔧 Configuration

### Apollo Configuration

The service uses Apollo for centralized configuration management:

**Application Settings** (`TEST2.application`):
```yaml
env: dev
httpPort: 8080
grpcPort: 9090
paths:
  appPath: /app/thrid/apppath      # Auto-detected in dev
  signPath: /app/thrid/downpath    # Auto-detected in dev
  apkToolPath: /app/thrid/apktool.jar
  projectPath: /app
  logPath: /app/thrid/log
```

**Kafka Settings** (`TEST2.Kafka`):
```yaml
kafkaAddr: 127.0.0.1:9092
```

**Storage Settings** (`TEST2.Storage`):
```yaml
s3:
  region: us-east-1
  bucket: app-signing-bucket
```

### Environment Variables

Optional override settings:

```bash
export DEV_APP_PATH=/custom/app/path     # Override app storage path
export DEV_SIGN_PATH=/custom/sign/path   # Override signing storage path
export GIN_MODE=release                  # Production mode
```

## 🚀 Production Deployment

### Docker Deployment

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o build-signature cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates openjdk8
WORKDIR /root/
COPY --from=builder /app/build-signature .
COPY --from=builder /app/thrid ./thrid
CMD ["./build-signature"]
```

### Kubernetes Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: build-signature
spec:
  replicas: 3
  selector:
    matchLabels:
      app: build-signature
  template:
    metadata:
      labels:
        app: build-signature
    spec:
      containers:
      - name: build-signature
        image: build-signature:latest
        ports:
        - containerPort: 8080
        - containerPort: 9090
        env:
        - name: GIN_MODE
          value: "release"
        resources:
          requests:
            memory: "512Mi"
            cpu: "250m"
          limits:
            memory: "1Gi" 
            cpu: "500m"
```

### Performance Considerations

- **Concurrent Processing**: Multiple Kafka consumers handle parallel jobs
- **Resource Management**: Automatic cleanup of temporary files  
- **Memory Optimization**: Streaming file processing to minimize memory usage
- **CPU Efficiency**: Native Go performance vs previous Java implementation

## 🔐 Security

### Request Validation

- **Required Field Validation**: Ensures all mandatory fields are present
- **URL Validation**: Validates file URLs for security
- **File Type Validation**: Confirms APK/IPA file formats
- **Size Limits**: Prevents oversized file processing

### Signing Security

- **Keystore Protection**: Secure handling of signing certificates
- **Temporary File Cleanup**: Automatic cleanup of sensitive files
- **Process Isolation**: Each job runs in isolated environment
- **Audit Logging**: Complete audit trail of all operations

## 📚 API Documentation

### Error Responses

All endpoints return standardized error responses:

```json
{
    "error": "Invalid request payload", 
    "details": "Key: 'ResignAndBuildRequest.AppURL' Error:Field validation for 'AppURL' failed on the 'required' tag"
}
```

### Status Codes

| Code | Description |
|------|-------------|
| 200 | Success - Job submitted |
| 400 | Bad Request - Invalid payload |
| 500 | Internal Server Error |

### Rate Limiting

Production deployments should implement rate limiting:

- **Per IP**: 100 requests per minute
- **Per API Key**: 1000 requests per minute  
- **Concurrent Jobs**: 50 active jobs per client

## 🤝 Contributing

### Development Workflow

1. **Fork** the repository
2. **Create** a feature branch
3. **Add tests** for new functionality  
4. **Ensure** all tests pass
5. **Submit** a pull request

### Code Standards

- **Go formatting**: Use `gofmt` for consistent formatting
- **Error handling**: Comprehensive error handling and logging
- **Documentation**: Update README.md for API changes
- **Testing**: Maintain test coverage above 80%

## 📝 Migration Notes

### From Java to Go

Key improvements in the Go implementation:

| Aspect | Java (Previous) | Go (Current) |
|--------|-----------------|--------------|
| **Startup Time** | 30-60 seconds | 2-3 seconds |
| **Memory Usage** | 512MB-1GB | 64MB-256MB |
| **Concurrency** | Thread pools | Goroutines |
| **Dependencies** | Heavy Spring framework | Minimal dependencies |
| **Deployment** | Complex WAR deployment | Single binary |
| **Performance** | Good | Excellent |

### Breaking Changes

- **Response Format**: Standardized JSON responses
- **Error Handling**: More detailed error messages
- **Async Processing**: All jobs are now fully asynchronous
- **Job Status**: Job status tracking removed (use Kafka monitoring)

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

### Getting Help

- **Documentation**: Check this README and inline code comments
- **Issues**: Create GitHub issues for bugs and feature requests
- **Testing**: Use the provided test suite for verification

### Troubleshooting

**Common Issues:**

1. **Docker Build Errors:**
   ```bash
   # Clear Docker cache and rebuild
   docker system prune -f
   docker compose up --build --no-cache
   ```

2. **"Connection refused" errors**: Ensure Kafka is running on `localhost:9092`
3. **"Path not found" errors**: Check that apktool.jar exists in `thrid/` directory  
4. **"Invalid signature" errors**: Verify keystore passwords and aliases
5. **"Memory issues"**: 
   ```bash
   # Check container memory usage
   docker stats
   
   # Increase Docker memory limits in docker-compose.yaml
   deploy:
     resources:
       limits:
         memory: 4G
   ```

6. **Container won't start:**
   ```bash
   # Check container logs
   docker compose logs build-signature-service
   
   # Check container status
   docker compose ps
   ```

**Debug Mode:**
```bash
# Enable verbose logging in Docker
docker compose logs -f build-signature-service

# For local development
export GIN_MODE=debug
./build-signature-dev -dev
```

**Performance Optimization:**
```bash
# Monitor Java memory usage in container
docker exec -it buildsignature-build-signature-service-1 \
  ps aux | grep java

# Check semaphore concurrency control
docker compose logs build-signature-service | grep "semaphore"
```
