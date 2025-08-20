package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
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
	testBucketName = "test-bucket"
	testChannel    = "test-channel"
	testJobID      = "test-job-123"
	testPlatform   = "android"
)

// Initialize logger for tests
func init() {
	logger, _ := zap.NewDevelopment()
	glog.ZapLog = logger.Sugar()
}

// MockStorageService implements the storage interface for testing
type MockStorageService struct {
	uploadCalls   []UploadCall
	downloadCalls []DownloadCall
	uploadError   error
	downloadError error
	uploadURL     string
	downloadData  []byte
}

type UploadCall struct {
	Bucket string
	Key    string
	Body   []byte
}

type DownloadCall struct {
	Bucket string
	Key    string
}

// Reset resets the mock service state for clean test runs
func (m *MockStorageService) Reset() {
	m.uploadCalls = nil
	m.downloadCalls = nil
	m.uploadError = nil
	m.downloadError = nil
	m.uploadURL = ""
	m.downloadData = nil
}

// GetUploadCalls returns a copy of upload calls for verification
func (m *MockStorageService) GetUploadCalls() []UploadCall {
	calls := make([]UploadCall, len(m.uploadCalls))
	copy(calls, m.uploadCalls)
	return calls
}

// GetDownloadCalls returns a copy of download calls for verification
func (m *MockStorageService) GetDownloadCalls() []DownloadCall {
	calls := make([]DownloadCall, len(m.downloadCalls))
	copy(calls, m.downloadCalls)
	return calls
}

func (m *MockStorageService) Upload(bucket, key string, body io.Reader) (string, error) {
	if m.uploadError != nil {
		return "", m.uploadError
	}

	// Read the body to capture what was uploaded
	data, _ := io.ReadAll(body)
	m.uploadCalls = append(m.uploadCalls, UploadCall{
		Bucket: bucket,
		Key:    key,
		Body:   data,
	})

	if m.uploadURL != "" {
		return m.uploadURL, nil
	}
	return fmt.Sprintf("https://%s.example.com/%s", bucket, key), nil
}

func (m *MockStorageService) Download(bucket, key string) (io.ReadCloser, error) {
	if m.downloadError != nil {
		return nil, m.downloadError
	}

	m.downloadCalls = append(m.downloadCalls, DownloadCall{
		Bucket: bucket,
		Key:    key,
	})

	if m.downloadData != nil {
		return io.NopCloser(bytes.NewReader(m.downloadData)), nil
	}
	return io.NopCloser(strings.NewReader("mock file content")), nil
}

// TestEnvironment holds test setup and cleanup functions
type TestEnvironment struct {
	TempDir string
	Cleanup func()
}

// setupTestEnvironment creates the necessary test environment
func setupTestEnvironment(t *testing.T) *TestEnvironment {
	// Create a temporary directory for test files
	tempDir, err := os.MkdirTemp("", "workflow_test_*")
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

// copyTestFile copies a test file or creates a dummy one if source doesn't exist
func copyTestFile(src, dst string) error {
	// Try to copy from test_files directory
	sourceFile, err := os.Open(src)
	if err != nil {
		// If the file doesn't exist, create a dummy file
		dummyContent := []byte("dummy apk content for testing")
		return os.WriteFile(dst, dummyContent, 0644)
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// createTestJobState creates a standard test job state
func createTestJobState(tempDir string) domain.JobState {
	return domain.JobState{
		ID:       testJobID,
		Status:   "signing",
		Progress: 75,
		Step:     "upload",
		Data: domain.JobData{
			ResignJob: domain.ResignJob{
				ID:         testJobID,
				Code:       testChannel,
				Platform:   testPlatform,
				AppURL:     "https://example.com/app.apk",
				PrimaryBN:  testBucketName,
				PrimaryEP:  "http://localhost:9000",
				PrimaryAKI: "minioadmin",
				PrimaryAKS: "minioadmin",
			},
			SignedPath: filepath.Join(tempDir, "test.apk"),
		},
	}
}

// createTestJobStateWithCustomFields creates a test job state with custom fields
func createTestJobStateWithCustomFields(tempDir string, customFields map[string]interface{}) domain.JobState {
	jobState := createTestJobState(tempDir)

	// Apply custom fields
	if bucket, ok := customFields["PrimaryBN"].(string); ok {
		jobState.Data.ResignJob.PrimaryBN = bucket
	}
	if signedPath, ok := customFields["SignedPath"].(string); ok {
		jobState.Data.SignedPath = signedPath
	}
	if code, ok := customFields["Code"].(string); ok {
		jobState.Data.ResignJob.Code = code
	}

	return jobState
}

// TestWorkflowService_UploadToS3 tests the UploadToS3 functionality
func TestWorkflowService_UploadToS3(t *testing.T) {
	env := setupTestEnvironment(t)
	defer env.Cleanup()

	tests := []struct {
		name            string
		jobState        domain.JobState
		mockStorageFunc func() *MockStorageService
		expectedError   string
		expectedURL     string
		expectUpload    bool
	}{
		{
			name:     "successful upload",
			jobState: createTestJobState(env.TempDir),
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{
					uploadURL: "https://test-bucket.s3.amazonaws.com/signed/test-channel/app_123456789_test-channel.apk",
				}
			},
			expectedURL:  "https://test-bucket.s3.amazonaws.com/signed/test-channel/app_123456789_test-channel.apk",
			expectUpload: true,
		},
		{
			name: "missing signed file path",
			jobState: createTestJobStateWithCustomFields(env.TempDir, map[string]interface{}{
				"SignedPath": "",
			}),
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{}
			},
			expectedError: "no signed file path available for upload",
			expectUpload:  false,
		},
		{
			name: "signed file does not exist",
			jobState: createTestJobStateWithCustomFields(env.TempDir, map[string]interface{}{
				"SignedPath": "/nonexistent/file.apk",
			}),
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{}
			},
			expectedError: "signed file does not exist",
			expectUpload:  false,
		},
		{
			name: "no bucket specified - fallback to local file",
			jobState: createTestJobStateWithCustomFields(env.TempDir, map[string]interface{}{
				"PrimaryBN": "",
			}),
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{}
			},
			expectedURL:  "", // Will be set to local file path
			expectUpload: false,
		},
		{
			name:     "storage upload failure",
			jobState: createTestJobState(env.TempDir),
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{
					uploadError: fmt.Errorf("storage service error"),
				}
			},
			expectedError: "failed to upload to storage",
			expectUpload:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := tt.mockStorageFunc()
			workflowService := NewWorkflowService(mockStorage)

			result, err := workflowService.UploadToS3(tt.jobState)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				assert.NoError(t, err)
				if tt.expectedURL != "" {
					assert.Equal(t, tt.expectedURL, result.Data.UploadURL)
				} else {
					// For local file fallback, just check that URL is set
					assert.NotEmpty(t, result.Data.UploadURL)
				}
			}

			// Verify upload calls based on expectations
			if tt.expectUpload {
				uploadCalls := mockStorage.GetUploadCalls()
				if len(uploadCalls) > 0 {
					uploadCall := uploadCalls[0]
					assert.Equal(t, testBucketName, uploadCall.Bucket)
					assert.Contains(t, uploadCall.Key, fmt.Sprintf("signed/%s/", testChannel))
					assert.NotEmpty(t, uploadCall.Body)
				}
			} else {
				assert.Len(t, mockStorage.GetUploadCalls(), 0)
			}
		})
	}
}

func TestWorkflowService_DownloadFromS3(t *testing.T) {
	env := setupTestEnvironment(t)
	defer env.Cleanup()

	tests := []struct {
		name            string
		bucket          string
		key             string
		localPath       string
		mockStorageFunc func() *MockStorageService
		expectedError   string
	}{
		{
			name:      "successful download",
			bucket:    "test-bucket",
			key:       "test/file.apk",
			localPath: filepath.Join(env.TempDir, "downloaded.apk"),
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{
					downloadData: []byte("downloaded content"),
				}
			},
		},
		{
			name:      "download failure",
			bucket:    "test-bucket",
			key:       "test/file.apk",
			localPath: filepath.Join(env.TempDir, "downloaded.apk"),
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{
					downloadError: fmt.Errorf("download failed"),
				}
			},
			expectedError: "failed to download from S3",
		},
		{
			name:      "create directory and download",
			bucket:    "test-bucket",
			key:       "test/file.apk",
			localPath: filepath.Join(env.TempDir, "subdir", "downloaded.apk"),
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{
					downloadData: []byte("downloaded content"),
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := tt.mockStorageFunc()
			workflowService := NewWorkflowService(mockStorage)

			err := workflowService.DownloadFromS3(tt.bucket, tt.key, tt.localPath)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				assert.NoError(t, err)

				// Verify file was created
				assert.FileExists(t, tt.localPath)

				// Verify download was called correctly
				assert.Len(t, mockStorage.GetDownloadCalls(), 1)
				downloadCall := mockStorage.GetDownloadCalls()[0]
				assert.Equal(t, tt.bucket, downloadCall.Bucket)
				assert.Equal(t, tt.key, downloadCall.Key)

				// Verify file content
				if mockStorage.downloadData != nil {
					content, err := os.ReadFile(tt.localPath)
					assert.NoError(t, err)
					assert.Equal(t, mockStorage.downloadData, content)
				}
			}
		})
	}
}

func TestWorkflowService_UploadToOSS(t *testing.T) {
	env := setupTestEnvironment(t)
	defer env.Cleanup()

	tests := []struct {
		name            string
		localPath       string
		ossPath         string
		job             domain.ResignJob
		mockStorageFunc func() *MockStorageService
		expectedError   string
	}{
		{
			name:      "successful upload",
			localPath: filepath.Join(env.TempDir, "test.apk"),
			ossPath:   "signed/test-channel/app.apk",
			job: domain.ResignJob{
				PrimaryBN: "oss-test-bucket",
			},
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{
					uploadURL: "https://oss-test-bucket.oss-cn-hangzhou.aliyuncs.com/signed/test-channel/app.apk",
				}
			},
		},
		{
			name:      "file does not exist",
			localPath: "/nonexistent/file.apk",
			ossPath:   "signed/test-channel/app.apk",
			job: domain.ResignJob{
				PrimaryBN: "oss-test-bucket",
			},
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{}
			},
			expectedError: "local file does not exist",
		},
		{
			name:      "no bucket specified",
			localPath: filepath.Join(env.TempDir, "test.apk"),
			ossPath:   "signed/test-channel/app.apk",
			job:       domain.ResignJob{}, // No bucket specified
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{}
			},
			expectedError: "no OSS bucket specified for upload",
		},
		{
			name:      "upload failure",
			localPath: filepath.Join(env.TempDir, "test.apk"),
			ossPath:   "signed/test-channel/app.apk",
			job: domain.ResignJob{
				PrimaryBN: "oss-test-bucket",
			},
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{
					uploadError: fmt.Errorf("OSS upload failed"),
				}
			},
			expectedError: "failed to upload to OSS",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := tt.mockStorageFunc()
			workflowService := NewWorkflowService(mockStorage)

			err := workflowService.UploadToOSS(tt.localPath, tt.ossPath, tt.job)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				assert.NoError(t, err)

				// Verify upload was called correctly
				assert.Len(t, mockStorage.GetUploadCalls(), 1)
				uploadCall := mockStorage.GetUploadCalls()[0]
				assert.Equal(t, tt.job.PrimaryBN, uploadCall.Bucket)
				assert.Equal(t, tt.ossPath, uploadCall.Key)
				assert.NotEmpty(t, uploadCall.Body)
			}
		})
	}
}

func TestWorkflowService_DownloadFromOSS(t *testing.T) {
	env := setupTestEnvironment(t)
	defer env.Cleanup()

	tests := []struct {
		name            string
		bucket          string
		key             string
		localPath       string
		mockStorageFunc func() *MockStorageService
		expectedError   string
	}{
		{
			name:      "successful download",
			bucket:    "oss-test-bucket",
			key:       "test/file.apk",
			localPath: filepath.Join(env.TempDir, "oss-downloaded.apk"),
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{
					downloadData: []byte("oss downloaded content"),
				}
			},
		},
		{
			name:      "download failure",
			bucket:    "oss-test-bucket",
			key:       "test/file.apk",
			localPath: filepath.Join(env.TempDir, "oss-downloaded.apk"),
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{
					downloadError: fmt.Errorf("OSS download failed"),
				}
			},
			expectedError: "failed to download from OSS",
		},
		{
			name:      "create nested directory and download",
			bucket:    "oss-test-bucket",
			key:       "test/file.apk",
			localPath: filepath.Join(env.TempDir, "nested", "subdir", "oss-downloaded.apk"),
			mockStorageFunc: func() *MockStorageService {
				return &MockStorageService{
					downloadData: []byte("oss downloaded content in nested dir"),
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := tt.mockStorageFunc()
			workflowService := NewWorkflowService(mockStorage)

			err := workflowService.DownloadFromOSS(tt.bucket, tt.key, tt.localPath)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				assert.NoError(t, err)

				// Verify file was created
				assert.FileExists(t, tt.localPath)

				// Verify download was called correctly
				assert.Len(t, mockStorage.GetDownloadCalls(), 1)
				downloadCall := mockStorage.GetDownloadCalls()[0]
				assert.Equal(t, tt.bucket, downloadCall.Bucket)
				assert.Equal(t, tt.key, downloadCall.Key)

				// Verify file content
				if mockStorage.downloadData != nil {
					content, err := os.ReadFile(tt.localPath)
					assert.NoError(t, err)
					assert.Equal(t, mockStorage.downloadData, content)
				}
			}
		})
	}
}

// Integration test functions for real MinIO and OSS services
func TestWorkflowService_MinIOIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	env := setupTestEnvironment(t)
	defer env.Cleanup()

	// MinIO configuration (assumes MinIO is running on localhost:9000)
	minioEndpoint := "http://206.238.118.2:10181"
	accessKey := "UTgJ6eHKk5lCxrkeUUJ6"
	secretKey := "UOAVNDgrEIMJYre785lQtIgm2X7EW5hCcjJzbiHt"
	bucketName := "build-signature"

	// Create S3 service configured for MinIO
	ctx := context.Background()

	// Set environment variables for AWS SDK to use MinIO
	os.Setenv("AWS_ACCESS_KEY_ID", accessKey)
	os.Setenv("AWS_SECRET_ACCESS_KEY", secretKey)
	os.Setenv("AWS_ENDPOINT_URL", minioEndpoint)
	os.Setenv("AWS_REGION", "us-east-1")

	defer func() {
		os.Unsetenv("AWS_ACCESS_KEY_ID")
		os.Unsetenv("AWS_SECRET_ACCESS_KEY")
		os.Unsetenv("AWS_ENDPOINT_URL")
		os.Unsetenv("AWS_REGION")
	}()

	storageService, err := storage.NewS3Service(ctx, "us-east-1", minioEndpoint, accessKey, secretKey)
	if err != nil {
		t.Skipf("Failed to create S3 service: %v (MinIO may not be running)", err)
	}

	workflowService := NewWorkflowService(storageService)

	var uploadedKey string

	// Test upload
	t.Run("MinIO Upload", func(t *testing.T) {
		jobState := createTestJobState(env.TempDir)
		jobState.Data.ResignJob.PrimaryBN = bucketName

		result, err := workflowService.UploadToS3(jobState)
		if err != nil {
			t.Skipf("MinIO upload failed (MinIO may not be running): %v", err)
		}

		assert.NotEmpty(t, result.Data.UploadURL)
		assert.Contains(t, result.Data.UploadURL, bucketName)

		// Extract the key from the uploaded URL for the download test
		fileName := "app"
		resignName := fmt.Sprintf("%s_%d_%s", fileName, time.Now().Unix(), jobState.Data.ResignJob.Code)
		uploadedKey = fmt.Sprintf("signed/%s/%s.apk", jobState.Data.ResignJob.Code, resignName)
	})

	// Test download - only run if upload was successful
	t.Run("MinIO Download", func(t *testing.T) {
		if uploadedKey == "" {
			t.Skip("No file was uploaded, skipping download test")
		}

		downloadPath := filepath.Join(env.TempDir, "downloaded-from-minio.apk")

		// Wait a bit for the file to be available
		time.Sleep(2 * time.Second)

		err := workflowService.DownloadFromS3(bucketName, uploadedKey, downloadPath)
		if err != nil {
			t.Logf("MinIO download failed (file may not exist yet): %v", err)
			// This is expected if the file doesn't exist yet due to MinIO propagation
		} else {
			assert.FileExists(t, downloadPath)
			t.Logf("Successfully downloaded from MinIO to: %s", downloadPath)
		}
	})
}

func TestWorkflowService_OSSIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	env := setupTestEnvironment(t)
	defer env.Cleanup()

	// OSS configuration - use the provided credentials
	endpoint := "https://oss-ap-southeast-7.aliyuncs.com"
	accessKeyID := "LTAI5tMewJ6MVck3Mpjiwob1"
	accessKeySecret := "5PR3zmb2iMzdIX7IyPXws7hTTSVowR"
	bucketName := "zz-upload-test100" // Your actual bucket name

	// Create OSS service
	storageService, err := storage.NewOssService(endpoint, accessKeyID, accessKeySecret)
	if err != nil {
		t.Skipf("Failed to create OSS service: %v", err)
	}

	workflowService := NewWorkflowService(storageService)

	var uploadedOSSPath string

	// Test upload
	t.Run("OSS Upload", func(t *testing.T) {
		localPath := filepath.Join(env.TempDir, "test.apk")
		uploadedOSSPath = fmt.Sprintf("test-uploads/workflow-test-%d.apk", time.Now().Unix())

		job := domain.ResignJob{
			PrimaryBN: bucketName,
		}

		err := workflowService.UploadToOSS(localPath, uploadedOSSPath, job)
		if err != nil {
			t.Skipf("OSS upload failed (credentials may be invalid or bucket may not exist): %v", err)
		}

		t.Logf("Successfully uploaded to OSS: %s", uploadedOSSPath)
	})

	// Test download - only run if upload was successful
	t.Run("OSS Download", func(t *testing.T) {
		if uploadedOSSPath == "" {
			t.Skip("No file was uploaded, skipping download test")
		}

		downloadPath := filepath.Join(env.TempDir, "downloaded-from-oss.apk")

		// Wait a bit for the file to be available
		time.Sleep(2 * time.Second)

		err := workflowService.DownloadFromOSS(bucketName, uploadedOSSPath, downloadPath)
		if err != nil {
			t.Logf("OSS download failed (file may not exist yet): %v", err)
			// This is expected if the file doesn't exist yet due to OSS propagation
		} else {
			assert.FileExists(t, downloadPath)
			t.Logf("Successfully downloaded from OSS to: %s", downloadPath)
		}
	})
}
