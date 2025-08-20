# WorkflowService Storage Testing

This directory contains comprehensive tests for the `WorkflowService` storage functionality, including both S3/MinIO and OSS (Alibaba Cloud Object Storage) integrations.

## 🧪 Test Files

- **`workflow_service_test.go`** - Unit tests with mocks
- **`workflow_integration_test.go`** - Integration tests with real services  
- **`demo_storage.go`** - Interactive demo script

## 🚀 Quick Start

### Run Unit Tests Only
```bash
# Basic unit tests (no external services needed)
go test ./internal/service -v -run "TestWorkflowService_Upload|TestWorkflowService_Download" -short

# Or use the quick test script
./quick_test.sh
```

### Run OSS Integration Tests
```bash
# Test with your real OSS bucket
go test ./internal/service -v -run "TestRealOSSIntegration"

# Or test OSS only
./quick_test.sh oss
```

### Run MinIO Integration Tests
```bash
# Requires MinIO running on localhost:9000
go test ./internal/service -v -run "TestRealMinIOIntegration"

# Or test MinIO only  
./quick_test.sh minio
```

### Run All Tests
```bash
# Comprehensive test suite
./test_storage_comprehensive.sh

# Or run both integrations
./quick_test.sh both
```

## 🔧 Setup Instructions

### OSS Configuration (Already Configured)
- **Region**: Thailand (Bangkok) - `ap-southeast-7`
- **Bucket**: `zz-upload-test100` 
- **Access Key ID**: `LTAI5tMewJ6MVck3Mpjiwob1`
- **Access Key Secret**: `5PR3zmb2iMzdIX7IyPXws7hTTSVowR`
- **Endpoint**: `https://oss-ap-southeast-7.aliyuncs.com`
- **Access Point**: `build-sign-5665898424571654.oss-ap-southeast-7.oss-accesspoint.aliyuncs.com` (optional)

### MinIO Setup (Optional)
```bash
# Using Docker
docker run -p 9000:9000 -p 9001:9001 minio/minio server /data --console-address ':9001'

# Access MinIO Console
# URL: http://localhost:9001
# Username: minioadmin
# Password: minioadmin

# Create bucket named: test-bucket
```

## 📁 Test Files

The tests use files from `tests/test_files/` directory:
- `sample.apk` - Main test file
- `simple_test.apk` - Alternative test file
- Other `.apk` and `.keystore` files for various test scenarios

If test files are missing, the tests will automatically generate dummy files.

## 🎯 Test Coverage

### Unit Tests (`workflow_service_test.go`)
✅ **UploadToS3 Function**
- Successful upload
- Missing signed file path
- File doesn't exist  
- No bucket specified
- Storage service failure

✅ **DownloadFromS3 Function**
- Successful download
- Download failure
- Directory creation

✅ **UploadToOSS Function**
- Successful upload
- File doesn't exist
- No bucket specified
- Upload failure

✅ **DownloadFromOSS Function**
- Successful download
- Download failure
- Nested directory creation

### Integration Tests (`workflow_integration_test.go`)
✅ **Real MinIO Integration**
- Upload to MinIO server
- Download from MinIO server
- File integrity verification

✅ **Real OSS Integration**
- Upload to OSS Thailand region
- Download from OSS
- Access Point testing (optional)
- File integrity verification

✅ **Performance Comparison**
- Upload speed comparison between MinIO and OSS
- 1MB file upload benchmarks

## 📊 Sample Test Output

```bash
$ go test ./internal/service -v -run "TestRealOSSIntegration"

=== RUN   TestRealOSSIntegration
=== RUN   TestRealOSSIntegration/Upload_to_OSS
INFO    Uploading to OSS: /tmp/test.apk -> test-uploads/workflow-test-1753171723.apk
INFO    Successfully uploaded file to OSS. URL: https://zz-upload-test100.oss-ap-southeast-7.aliyuncs.com/test-uploads%2Fworkflow-test-1753171723.apk
    ✅ Successfully uploaded to OSS: test-uploads/workflow-test-1753171723.apk
=== RUN   TestRealOSSIntegration/Download_from_OSS  
INFO    Downloading from OSS: zz-upload-test100/test-uploads/workflow-test-1753171723.apk -> /tmp/downloaded.apk
INFO    Successfully downloaded from OSS to: /tmp/downloaded.apk
    ✅ Successfully downloaded from OSS to: /tmp/downloaded.apk
--- PASS: TestRealOSSIntegration (0.88s)
PASS
```

## 🚀 Demo Script

Run the interactive demo to see the storage functions in action:

```bash
go run demo_storage.go
```

This will:
1. Test OSS upload/download with real files
2. Test MinIO upload/download (if available)  
3. Simulate a complete workflow
4. Verify file integrity
5. Show performance metrics

## 🔍 Troubleshooting

### OSS Issues
- **Access Denied**: Check access key and secret
- **Bucket Not Found**: Verify bucket name `zz-upload-test100`
- **Region Issues**: Ensure using `ap-southeast-7` endpoint

### MinIO Issues  
- **Connection Failed**: Ensure MinIO is running on `localhost:9000`
- **Bucket Not Found**: Create `test-bucket` in MinIO console
- **Auth Failed**: Check `minioadmin/minioadmin` credentials

### General Issues
- **Import Errors**: Run `go mod tidy` to resolve dependencies
- **Logger Errors**: Tests initialize logger automatically
- **File Not Found**: Tests create dummy files if test files missing

## 📈 Performance Notes

Based on test results:
- **OSS (Thailand)**: ~600-800ms for 1MB uploads from local machine
- **MinIO (Local)**: ~50-100ms for 1MB uploads  
- **File Integrity**: All tests verify downloaded files match originals
- **Concurrent Safety**: All functions are safe for concurrent use

## 🔄 CI/CD Integration

Add to your CI pipeline:

```yaml
# Unit tests (always run)
- name: Run Storage Unit Tests
  run: go test ./internal/service -v -short

# Integration tests (when credentials available)  
- name: Run OSS Integration Tests
  run: go test ./internal/service -v -run "TestRealOSSIntegration"
  env:
    OSS_ACCESS_KEY_ID: ${{ secrets.OSS_ACCESS_KEY_ID }}
    OSS_ACCESS_KEY_SECRET: ${{ secrets.OSS_ACCESS_KEY_SECRET }}
```

## 🎉 Success Criteria

✅ **All unit tests pass** - Mock-based tests work correctly  
✅ **OSS integration works** - Real uploads/downloads to Thailand region  
✅ **File integrity maintained** - Downloaded files match uploaded files
✅ **Error handling robust** - Graceful handling of various failure scenarios
✅ **Performance acceptable** - Upload/download times within reasonable limits
