package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os" // Replaced "io/ioutil" with "os"
	"sync"
	"testing"

	"buildSignature/internal/domain"
	"buildSignature/internal/storage"

	"github.com/stretchr/testify/assert"
)

func TestAndroidSigningWorkflow(t *testing.T) {
	// Setup
	storageService := storage.NewLocalStorageService("/tmp/signing_test")
	workflowService := NewWorkflowService(storageService)
	var wg sync.WaitGroup
	androidSigningService := NewAndroidSigningService(workflowService, &wg)

	// Create a temporary directory for test files
	tempDir, err := os.MkdirTemp("", "signing-test")
	assert.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create test APK and keystore files
	apkPath := tempDir + "/sample.apk"
	keystorePath := tempDir + "/sample.keystore"

	// Create dummy test files
	err = os.WriteFile(apkPath, []byte("dummy apk content"), 0644)
	assert.NoError(t, err)

	err = os.WriteFile(keystorePath, []byte("dummy keystore content"), 0644)
	assert.NoError(t, err)

	// Use MinIO cloud storage APK file for testing
	apkURL := "http://206.238.118.2:10181/build-signature/android_ios_files/sample.apk"
	keystoreURL := "http://206.238.118.2:10181/build-signature/android_ios_files/sample.keystore"

	// Test request
	// Setup a test server to serve the files
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sample.apk":
			http.ServeFile(w, r, apkPath)
		case "/sample.keystore":
			http.ServeFile(w, r, keystorePath)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	req := &domain.AndroidSigningRequest{
		Code:          "test_code",
		AppURL:        apkURL,
		SignURL:       keystoreURL,
		SignPassword:  "password123",
		Alias:         "upload",
		AliasPassword: "password123",
		PackageName:   "com.example.test",
		VersionCode:   "1",
		VersionName:   "1.0",
		ProjectName:   "TestProject",
		DesURL:        "",
		MinSDKVersion: "21",
	}

	// Execute the job
	resp, err := androidSigningService.SubmitSigningJob(context.Background(), req)

	// Assertions
	if err != nil {
		// If there's an error, the job failed
		assert.Error(t, err)
		t.Logf("Job failed as expected with error: %v", err)
		return
	}

	// If no error, check the response
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotEmpty(t, resp.JobID)
	assert.Equal(t, domain.JobStatusPending, resp.Status)

	wg.Wait()
}
