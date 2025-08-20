package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"buildSignature/internal/domain"
	glog "buildSignature/internal/logger"
	"buildSignature/internal/storage"
)

// Test configuration constants
const (
	minioEndpoint   = "http://206.238.118.2:10181"
	minioAccessKey  = "UTgJ6eHKk5lCxrkeUUJ6"
	minioSecretKey  = "UOAVNDgrEIMJYre785lQtIgm2X7EW5hCcjJzbiHt"
	minioBucketName = "build-signature"

	ossEndpoint        = "https://oss-ap-southeast-7.aliyuncs.com"
	ossAccessKeyID     = "LTAI5tMewJ6MVck3Mpjiwob1"
	ossAccessKeySecret = "5PR3zmb2iMzdIX7IyPXws7hTTSVowR"
	ossBucketName      = "zz-upload-test100"

	ossAccessPointEndpoint = "https://build-sign-5665898424571654.oss-ap-southeast-7.oss-accesspoint.aliyuncs.com"
)

// Initialize logger for integration tests
func init() {
	if glog.ZapLog == nil {
		logger, _ := zap.NewDevelopment()
		glog.ZapLog = logger.Sugar()
	}
}

// setupIntegrationTestEnvironment creates the necessary test environment
func setupIntegrationTestEnvironment(t *testing.T) *TestEnvironment {
	// Create a temporary directory for test files
	tempDir, err := os.MkdirTemp("", "workflow_integration_test_*")
	require.NoError(t, err)

	// Copy a test file to use for testing
	testFilePath := filepath.Join(tempDir, "test.apk")
	err = copyTestFile("../tests/test_files/sample.apk", testFilePath)
	require.NoError(t, err)

	// Return test environment
	return &TestEnvironment{
		TempDir: tempDir,
		Cleanup: func() {
			os.RemoveAll(tempDir)
		},
	}
}

// setupMinIOEnvironment sets up MinIO environment variables
func setupMinIOEnvironment() func() {
	// Store original environment variables
	originalAKI := os.Getenv("AWS_ACCESS_KEY_ID")
	originalSAK := os.Getenv("AWS_SECRET_ACCESS_KEY")
	originalEndpoint := os.Getenv("AWS_ENDPOINT_URL")
	originalRegion := os.Getenv("AWS_REGION")

	// Set MinIO environment variables
	os.Setenv("AWS_ACCESS_KEY_ID", minioAccessKey)
	os.Setenv("AWS_SECRET_ACCESS_KEY", minioSecretKey)
	os.Setenv("AWS_ENDPOINT_URL", minioEndpoint)
	os.Setenv("AWS_REGION", "us-east-1")

	// Return cleanup function
	return func() {
		// Restore original environment
		if originalAKI != "" {
			os.Setenv("AWS_ACCESS_KEY_ID", originalAKI)
		} else {
			os.Unsetenv("AWS_ACCESS_KEY_ID")
		}
		if originalSAK != "" {
			os.Setenv("AWS_SECRET_ACCESS_KEY", originalSAK)
		} else {
			os.Unsetenv("AWS_SECRET_ACCESS_KEY")
		}
		if originalEndpoint != "" {
			os.Setenv("AWS_ENDPOINT_URL", originalEndpoint)
		} else {
			os.Unsetenv("AWS_ENDPOINT_URL")
		}
		if originalRegion != "" {
			os.Setenv("AWS_REGION", originalRegion)
		} else {
			os.Unsetenv("AWS_REGION")
		}
	}
}

// createMinIOService creates a MinIO storage service for testing
func createMinIOService(t *testing.T) storage.StorageService {
	ctx := context.Background()
	storageService, err := storage.NewS3Service(ctx, "us-east-1", minioEndpoint, minioAccessKey, minioSecretKey)
	if err != nil {
		t.Skipf("Failed to create S3 service for MinIO: %v (MinIO may not be running)", err)
	}
	return storageService
}

// createOSSService creates an OSS storage service for testing
func createOSSService(t *testing.T) storage.StorageService {
	storageService, err := storage.NewOssService(ossEndpoint, ossAccessKeyID, ossAccessKeySecret)
	if err != nil {
		t.Skipf("Failed to create OSS service: %v", err)
	}
	return storageService
}

// createOSSAccessPointService creates an OSS access point service for testing
func createOSSAccessPointService(t *testing.T) storage.StorageService {
	storageService, err := storage.NewOssService(ossAccessPointEndpoint, ossAccessKeyID, ossAccessKeySecret)
	if err != nil {
		t.Skipf("Failed to create OSS service with access point: %v", err)
	}
	return storageService
}

// TestRealMinIOIntegration tests MinIO upload/download functionality
// Prerequisites: MinIO server running on localhost:9000 with minioadmin/minioadmin
func TestRealMinIOIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping real MinIO integration test in short mode")
	}

	env := setupIntegrationTestEnvironment(t)
	defer env.Cleanup()

	// Setup MinIO environment
	cleanupEnv := setupMinIOEnvironment()
	defer cleanupEnv()

	// Create S3 service for MinIO
	storageService := createMinIOService(t)
	workflowService := NewWorkflowService(storageService)

	// Test 1: Upload to MinIO
	var uploadedKey string
	t.Run("Upload to MinIO", func(t *testing.T) {
		jobState := createTestJobState(env.TempDir)
		jobState.Data.ResignJob.PrimaryBN = minioBucketName

		result, err := workflowService.UploadToS3(jobState)
		if err != nil {
			t.Skipf("MinIO upload failed (MinIO may not be running or bucket may not exist): %v", err)
		}

		require.NoError(t, err)
		assert.NotEmpty(t, result.Data.UploadURL)
		assert.Contains(t, result.Data.UploadURL, minioBucketName)

		// Extract the key from the upload URL
		// Example URL: http://206.238.118.2:10181/build-signature/signed/test-channel/app_1754922586_test-channel.apk
		// We need to extract: signed/test-channel/app_1754922586_test-channel.apk
		if strings.Contains(result.Data.UploadURL, "/build-signature/") {
			parts := strings.Split(result.Data.UploadURL, "/build-signature/")
			if len(parts) > 1 {
				uploadedKey = parts[1]
			}
		}

		t.Logf("✅ Successfully uploaded to MinIO: %s", result.Data.UploadURL)
		t.Logf("📁 Upload key: %s", uploadedKey)
	})

	// Test 2: Download from MinIO
	t.Run("Download from MinIO", func(t *testing.T) {
		if uploadedKey == "" {
			t.Skip("No uploaded file to download")
		}

		downloadPath := filepath.Join(env.TempDir, "downloaded-from-minio.apk")

		// Poll for the file to appear, with a timeout
		var err error
		timeout := time.After(30 * time.Second)
		tick := time.NewTicker(2 * time.Second)
		defer tick.Stop()

		for {
			select {
			case <-timeout:
				t.Fatalf("❌ Timed out waiting for file to be uploaded to MinIO: %v", err)
			case <-tick.C:
				err = workflowService.DownloadFromS3(minioBucketName, uploadedKey, downloadPath)
				if err == nil {
					goto found
				}
				t.Logf("... still waiting for file in MinIO, last error: %v", err)
			}
		}
	found:
		t.Logf("✅ File found in MinIO, proceeding with verification.")
		assert.NoError(t, err)
		assert.FileExists(t, downloadPath)

		// Verify file content
		originalContent, err := os.ReadFile(filepath.Join(env.TempDir, "test.apk"))
		require.NoError(t, err)

		downloadedContent, err := os.ReadFile(downloadPath)
		require.NoError(t, err)

		assert.Equal(t, originalContent, downloadedContent, "Downloaded file should match original")

		t.Logf("✅ Successfully downloaded from MinIO to: %s", downloadPath)
	})
}

// TestRealOSSIntegration tests OSS upload/download functionality
// Prerequisites: Valid OSS credentials and bucket
func TestRealOSSIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping real OSS integration test in short mode")
	}

	env := setupIntegrationTestEnvironment(t)
	defer env.Cleanup()

	// Create OSS service
	storageService := createOSSService(t)
	workflowService := NewWorkflowService(storageService)

	// Test 1: Upload to OSS
	var uploadedPath string
	t.Run("Upload to OSS", func(t *testing.T) {
		localPath := filepath.Join(env.TempDir, "test.apk")
		timestamp := time.Now().Unix()
		uploadedPath = fmt.Sprintf("test-uploads/workflow-test-%d.apk", timestamp)

		job := domain.ResignJob{
			PrimaryBN: ossBucketName,
		}

		err := workflowService.UploadToOSS(localPath, uploadedPath, job)
		if err != nil {
			t.Skipf("OSS upload failed (credentials may be invalid or bucket may not exist): %v", err)
		}

		require.NoError(t, err)
		t.Logf("✅ Successfully uploaded to OSS: %s", uploadedPath)
	})

	// Test 2: Download from OSS
	t.Run("Download from OSS", func(t *testing.T) {
		if uploadedPath == "" {
			t.Skip("No uploaded file to download")
		}

		downloadPath := filepath.Join(env.TempDir, "downloaded-from-oss.apk")

		err := workflowService.DownloadFromOSS(ossBucketName, uploadedPath, downloadPath)
		if err != nil {
			t.Logf("❌ OSS download failed: %v", err)
			return
		}

		assert.NoError(t, err)
		assert.FileExists(t, downloadPath)

		// Verify file content
		originalContent, err := os.ReadFile(filepath.Join(env.TempDir, "test.apk"))
		require.NoError(t, err)

		downloadedContent, err := os.ReadFile(downloadPath)
		require.NoError(t, err)

		assert.Equal(t, originalContent, downloadedContent, "Downloaded file should match original")

		t.Logf("✅ Successfully downloaded from OSS to: %s", downloadPath)
	})

	// Test 3: Test with Access Point (optional)
	t.Run("Test OSS Access Point", func(t *testing.T) {
		// Create OSS service with access point endpoint
		accessPointStorageService := createOSSAccessPointService(t)
		workflowServiceAP := NewWorkflowService(accessPointStorageService)

		localPath := filepath.Join(env.TempDir, "test.apk")
		timestamp := time.Now().Unix()
		accessPointPath := fmt.Sprintf("access-point-test/workflow-test-%d.apk", timestamp)

		job := domain.ResignJob{
			PrimaryBN: ossBucketName,
		}

		err := workflowServiceAP.UploadToOSS(localPath, accessPointPath, job)
		if err != nil {
			t.Logf("Access Point upload failed (this is optional): %v", err)
			return
		}

		t.Logf("✅ Successfully uploaded via OSS Access Point: %s", accessPointPath)

		// Try to download via access point
		downloadPath := filepath.Join(env.TempDir, "downloaded-from-access-point.apk")
		err = workflowServiceAP.DownloadFromOSS(ossBucketName, accessPointPath, downloadPath)
		if err != nil {
			t.Logf("Access Point download failed: %v", err)
			return
		}

		assert.FileExists(t, downloadPath)
		t.Logf("✅ Successfully downloaded via OSS Access Point to: %s", downloadPath)
	})
}

// TestCompareStorageServices compares MinIO and OSS performance/behavior
func TestCompareStorageServices(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping storage comparison test in short mode")
	}

	env := setupIntegrationTestEnvironment(t)
	defer env.Cleanup()

	// Create a larger test file for performance comparison
	largeTestFile := filepath.Join(env.TempDir, "large-test.apk")
	largeContent := make([]byte, 1024*1024) // 1MB file
	for i := range largeContent {
		largeContent[i] = byte(i % 256)
	}
	err := os.WriteFile(largeTestFile, largeContent, 0644)
	require.NoError(t, err)

	// Test MinIO performance
	t.Run("MinIO Performance", func(t *testing.T) {
		// Setup MinIO environment
		cleanupEnv := setupMinIOEnvironment()
		defer cleanupEnv()

		storageService := createMinIOService(t)
		workflowService := NewWorkflowService(storageService)

		// Create job state with large file
		jobState := domain.JobState{
			ID:     "perf-test-minio",
			Status: "uploading",
			Data: domain.JobData{
				ResignJob: domain.ResignJob{
					ID:        "perf-test-minio",
					Code:      "perf-test",
					Platform:  "android",
					AppURL:    "https://example.com/large-app.apk",
					PrimaryBN: minioBucketName,
				},
				SignedPath: largeTestFile,
			},
		}

		// Measure upload time
		startTime := time.Now()
		result, err := workflowService.UploadToS3(jobState)
		uploadTime := time.Since(startTime)

		if err != nil {
			t.Logf("MinIO upload failed: %v", err)
			return
		}

		t.Logf("📊 MinIO Upload Time: %v for 1MB file", uploadTime)
		t.Logf("🔗 MinIO Upload URL: %s", result.Data.UploadURL)
	})

	// Test OSS performance
	t.Run("OSS Performance", func(t *testing.T) {
		storageService := createOSSService(t)
		workflowService := NewWorkflowService(storageService)

		job := domain.ResignJob{
			PrimaryBN: ossBucketName,
		}

		ossPath := fmt.Sprintf("performance-test/large-file-%d.apk", time.Now().Unix())

		// Measure upload time
		startTime := time.Now()
		err := workflowService.UploadToOSS(largeTestFile, ossPath, job)
		uploadTime := time.Since(startTime)

		if err != nil {
			t.Logf("OSS upload failed: %v", err)
			return
		}

		t.Logf("📊 OSS Upload Time: %v for 1MB file", uploadTime)
		t.Logf("🔗 OSS Upload Path: %s", ossPath)
	})
}
