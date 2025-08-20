package service

import (
	"buildSignature/internal/domain"
	glog "buildSignature/internal/logger"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Test configuration constants
const (
	testAppBundleName = "TestApp.app"
	testAppBinaryName = "TestApp"
	testBundleID      = "com.original.app"
	testVersion       = "1.0.0"
	testBuildVersion  = "1"
	testDisplayName   = "OriginalApp"
)

// IOSTestEnvironment holds test setup and cleanup functions
type IOSTestEnvironment struct {
	UnzippedDir string
	DevSignPath string
	Cleanup     func()
	JobID       string
}

// setupIOSTestEnvironment creates the necessary directory structure and files for iOS signing tests
func setupIOSTestEnvironment(t *testing.T, jobID string) *IOSTestEnvironment {
	// Create temp directory
	tempDir := t.TempDir()

	// Create the expected dev paths structure
	devAppPath := filepath.Join(tempDir, "tmp", "dev", "app")
	devSignPath := filepath.Join(tempDir, "tmp", "dev", "sign")

	// Create directories
	require.NoError(t, os.MkdirAll(devAppPath, 0755))
	require.NoError(t, os.MkdirAll(devSignPath, 0755))

	// Set environment variables for dev paths
	originalDevAppPath := os.Getenv("DEV_APP_PATH")
	originalDevSignPath := os.Getenv("DEV_SIGN_PATH")

	os.Setenv("DEV_APP_PATH", devAppPath)
	os.Setenv("DEV_SIGN_PATH", devSignPath)

	// Create job-specific directory structure that matches what the workflow expects
	jobDir := filepath.Join(devAppPath, jobID)
	unzippedDir := filepath.Join(jobDir, "unzipped")
	payloadDir := filepath.Join(unzippedDir, "Payload")
	appBundlePath := filepath.Join(payloadDir, testAppBundleName)
	require.NoError(t, os.MkdirAll(appBundlePath, 0755))

	// Create test app binary
	appBinary := filepath.Join(appBundlePath, testAppBinaryName)
	require.NoError(t, os.WriteFile(appBinary, []byte("test app binary"), 0755))

	// Create test Info.plist
	infoPlistPath := filepath.Join(appBundlePath, "Info.plist")
	infoPlistContent := createTestInfoPlist()
	require.NoError(t, os.WriteFile(infoPlistPath, []byte(infoPlistContent), 0644))

	// Create cleanup function
	cleanup := func() {
		// Restore original environment variables
		if originalDevAppPath != "" {
			os.Setenv("DEV_APP_PATH", originalDevAppPath)
		} else {
			os.Unsetenv("DEV_APP_PATH")
		}
		if originalDevSignPath != "" {
			os.Setenv("DEV_SIGN_PATH", originalDevSignPath)
		} else {
			os.Unsetenv("DEV_SIGN_PATH")
		}
	}

	return &IOSTestEnvironment{
		UnzippedDir: unzippedDir,
		DevSignPath: devSignPath,
		Cleanup:     cleanup,
		JobID:       jobID,
	}
}

// createTestInfoPlist creates a standard test Info.plist content
func createTestInfoPlist() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleIdentifier</key>
	<string>` + testBundleID + `</string>
	<key>CFBundleShortVersionString</key>
	<string>` + testVersion + `</string>
	<key>CFBundleVersion</key>
	<string>` + testBuildVersion + `</string>
	<key>CFBundleDisplayName</key>
	<string>` + testDisplayName + `</string>
</dict>
</plist>`
}

// createIOSTestJobState creates a standard test job state for iOS signing
func createIOSTestJobState(env *IOSTestEnvironment, customFields map[string]interface{}) domain.JobState {
	jobState := domain.JobState{
		ID:        env.JobID,
		Status:    "processing",
		Progress:  0,
		Step:      "modify",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Data: domain.JobData{
			ResignJob: domain.ResignJob{
				ID:          env.JobID,
				Code:        "test_channel",
				AppKey:      "com.test.app",
				VersionName: "2.0.0",
				ProjectName: "TestApp",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			},
			DecompilePath: env.UnzippedDir,
		},
	}

	// Apply custom fields
	if resourceURL, ok := customFields["ResourceURL"].(string); ok {
		jobState.Data.ResignJob.ResourceURL = resourceURL
	}

	return jobState
}

// createMockHTTPServer creates a mock HTTP server for testing resource downloads
func createMockHTTPServer(content string) (*httptest.Server, string) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/octet-stream")
		fmt.Fprint(w, content)
	}))
	return ts, ts.URL
}

// TestIOSSigningWorkflow_ErrorHandling tests error handling scenarios
func TestIOSSigningWorkflow_ErrorHandling(t *testing.T) {
	// Setup
	mockStorage := MockStorageService{}
	workflowService := NewWorkflowService(&mockStorage)

	t.Run("InvalidJobData", func(t *testing.T) {
		// Setup test environment with proper directory structure
		env := setupIOSTestEnvironment(t, "invalid-job")
		defer env.Cleanup()

		// Remove the Payload directory to make it invalid
		payloadDir := filepath.Join(env.UnzippedDir, "Payload")
		os.RemoveAll(payloadDir)

		jobState := createIOSTestJobState(env, nil)

		// Test ModifyApp with invalid job
		_, err := workflowService.ModifyApp(jobState)
		// Should fail because the directory structure is not properly set up
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to find app bundle")
	})

	t.Run("NonExistentDirectory", func(t *testing.T) {
		jobState := domain.JobState{
			ID:        "test-job",
			Status:    "processing",
			Progress:  0,
			Step:      "modify",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Data: domain.JobData{
				ResignJob: domain.ResignJob{
					ID:        "test-job",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				},
				DecompilePath: "/non/existent/directory",
			},
		}

		// Test with non-existent directory
		_, err := workflowService.ModifyApp(jobState)
		assert.Error(t, err)
	})

	t.Run("InvalidResourceURL", func(t *testing.T) {
		// Setup test environment with proper directory structure
		env := setupIOSTestEnvironment(t, "test-job")
		defer env.Cleanup()

		// Remove the Payload directory to make it invalid
		payloadDir := filepath.Join(env.UnzippedDir, "Payload")
		os.RemoveAll(payloadDir)

		jobState := createIOSTestJobState(env, map[string]interface{}{
			"ResourceURL": "file:///non/existent/resource.zip",
		})

		_, err := workflowService.ModifyApp(jobState)
		assert.Error(t, err)
		// The error should be about failing to find app bundle, not downloading resource file
		// because modifyIOSMetadata runs before replaceIOSResources
		assert.Contains(t, err.Error(), "failed to find app bundle")
	})

	t.Run("SkipIfResourceDownloadFailure", func(t *testing.T) {
		// Capture log output to verify the warning
		var logBuf bytes.Buffer
		originalLogger := glog.ZapLog
		encoder := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
		core := zapcore.NewCore(encoder, zapcore.AddSync(&logBuf), zapcore.WarnLevel)
		glog.ZapLog = zap.New(core).Sugar()
		defer func() { glog.ZapLog = originalLogger }()

		// Setup test environment with proper directory structure that allows modifyIOSMetadata to succeed
		env := setupIOSTestEnvironment(t, "test-job-resource")
		defer env.Cleanup()

		jobState := createIOSTestJobState(env, map[string]interface{}{
			"ResourceURL": "file:///non/existent/resource.zip",
		})

		// The current implementation gracefully handles resource download failures
		// by skipping resource replacement instead of failing the entire process
		result, err := workflowService.ModifyApp(jobState)
		assert.NoError(t, err)                    // Should not error, but skip resource replacement
		assert.Equal(t, "success", result.Status) // Should complete successfully

		// Verify that the expected warning was logged
		logs := logBuf.String()
		assert.True(t, strings.Contains(logs, "Resource URL validation failed, skipping resource replacement"), "Expected warning for resource validation failure was not logged")
		assert.True(t, strings.Contains(logs, "no such file or directory"), "Expected 'no such file or directory' in log")
	})
}

// TestIOSSigningWorkflow_SuccessScenarios tests successful iOS signing scenarios
func TestIOSSigningWorkflow_SuccessScenarios(t *testing.T) {
	// Setup
	mockStorage := &MockStorageService{}
	workflowService := NewWorkflowService(mockStorage)

	t.Run("BasicModifyAppSuccess", func(t *testing.T) {
		// Setup test environment with proper directory structure
		env := setupIOSTestEnvironment(t, "basic-success-job")
		defer env.Cleanup()

		jobState := createIOSTestJobState(env, nil)

		// Test successful ModifyApp
		result, err := workflowService.ModifyApp(jobState)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "success", result.Status)
	})

	t.Run("ModifyAppWithResourceReplacement", func(t *testing.T) {
		// Setup test environment with proper directory structure
		env := setupIOSTestEnvironment(t, "resource-success-job")
		defer env.Cleanup()

		// Create a test resource file
		resourceContent := "test resource content"

		// Use a mock HTTP server instead of a local file:// URL to simulate resource downloading.
		// This ensures the test covers the HTTP download logic without depending on the filesystem.
		ts, resourceURL := createMockHTTPServer(resourceContent)
		defer ts.Close()

		jobState := createIOSTestJobState(env, map[string]interface{}{
			"ResourceURL": resourceURL + "/test_resource.txt",
		})

		// Test successful ModifyApp with resource replacement
		result, err := workflowService.ModifyApp(jobState)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "success", result.Status)

		// Verify resource was copied to app bundle
		// The resource file should be copied to the app bundle directory
		// Based on the replaceIOSResources function, it copies the file directly to appBundlePath
		appBundlePath := filepath.Join(env.UnzippedDir, "Payload", testAppBundleName)
		copiedResourcePath := filepath.Join(appBundlePath, "test_resource.txt")
		assert.FileExists(t, copiedResourcePath)

		// Verify resource content
		copiedContent, err := os.ReadFile(copiedResourcePath)
		require.NoError(t, err)
		assert.Equal(t, resourceContent, string(copiedContent))
	})
}
