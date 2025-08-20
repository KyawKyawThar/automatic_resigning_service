package handler

import (
	"archive/zip"
	"buildSignature/internal/domain"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	glog "buildSignature/internal/logger"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	// Set up the logger for tests
	tempDir := os.TempDir()
	logPath := filepath.Join(tempDir, "test.log")
	glog.InitLog("INFO", logPath, "console")
	os.Exit(m.Run())
}

// createValidZipFile creates a minimal valid ZIP file
func createValidZipFile(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	zipWriter := zip.NewWriter(file)
	defer zipWriter.Close()

	// Create a dummy file inside the ZIP
	writer, err := zipWriter.Create("dummy.txt")
	if err != nil {
		return err
	}
	_, err = io.WriteString(writer, "dummy content")
	return err
}

func TestReplaceAndResign(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	var wg sync.WaitGroup
	signingHandler := NewSigningHandler(&wg)
	router.POST("/api/resign/replaceandresign/android", signingHandler.ReplaceAndResign)

	// Create a temporary directory for test files
	// Ensure tmp directory exists or use system temp
	tmpBaseDir := "./tmp"
	if _, err := os.Stat(tmpBaseDir); os.IsNotExist(err) {
		err = os.MkdirAll(tmpBaseDir, 0755)
		assert.NoError(t, err)
	}

	tempDir, err := os.MkdirTemp(tmpBaseDir, "signing-test")
	assert.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create dummy files with proper formats
	apkPath := filepath.Join(tempDir, "sample.apk")
	keystorePath := filepath.Join(tempDir, "sample.keystore")
	resourcePath := filepath.Join(tempDir, "resources.zip")

	// Create valid ZIP files (APK is essentially a ZIP file)
	err = createValidZipFile(apkPath)
	assert.NoError(t, err)
	err = createValidZipFile(resourcePath)
	assert.NoError(t, err)
	// Keystore can be a dummy binary file
	os.WriteFile(keystorePath, []byte("dummy keystore content"), 0644)

	// Setup a test server to serve the files
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sample.apk":
			http.ServeFile(w, r, apkPath)
		case "/sample.keystore":
			http.ServeFile(w, r, keystorePath)
		case "/resources.zip":
			http.ServeFile(w, r, resourcePath)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	// --- Test Cases ---

	t.Run("Successful Request", func(t *testing.T) {
		reqBody := &domain.ReplaceAndResignRequest{
			AppURL:        ts.URL + "/sample.apk",
			SignFile:      ts.URL + "/sample.keystore",
			ResourceURL:   ts.URL + "/resources.zip",
			SignPassword:  "password",
			Alias:         "alias",
			AliasPassword: "password",
		}
		bodyBytes, _ := json.Marshal(reqBody)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/resign/replaceandresign/android", bytes.NewBuffer(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "Android replace and resign job submitted successfully")
	})

	t.Run("Invalid JSON", func(t *testing.T) {
		w := httptest.NewRecorder()
		// Send properly malformed JSON that will trigger the JSON parsing error
		req, _ := http.NewRequest("POST", "/api/resign/replaceandresign/android", bytes.NewBuffer([]byte("{invalid json}")))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Invalid request body")
	})

	t.Run("Missing Required Fields", func(t *testing.T) {
		reqBody := &domain.ReplaceAndResignRequest{
			SignFile:     ts.URL + "/sample.keystore",
			SignPassword: "password",
			Alias:        "alias",
		}
		bodyBytes, _ := json.Marshal(reqBody)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/resign/replaceandresign/android", bytes.NewBuffer(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Missing required fields for Android")
	})

	// t.Run("Failed Job Callback", func(t *testing.T) {
	// 	// Setup a callback server
	// 	callbackReceived := false
	// 	callbackServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// 		callbackReceived = true
	// 		w.WriteHeader(http.StatusOK)
	// 	}))
	// 	defer callbackServer.Close()

	// 	// Set the callback URL in the config
	// 	cfg := config.GetConfig()
	// 	cfg.Callback.TestResign = callbackServer.URL // Use TestResign instead of App.ResignCallbackURL
	// 	cfg.App.Env = "test"                         // Set environment to test so callbacks are actually sent
	// 	config.SetConfig(cfg)

	// 	// Create a request that will fail (e.g., invalid appUrl)
	// 	reqBody := &domain.ReplaceAndResignRequest{
	// 		AppURL:        "invalid-url",
	// 		SignFile:      ts.URL + "/sample.keystore",
	// 		SignPassword:  "password",
	// 		Alias:         "alias",
	// 		AliasPassword: "password",
	// 	}
	// 	bodyBytes, _ := json.Marshal(reqBody)

	// 	w := httptest.NewRecorder()
	// 	req, _ := http.NewRequest("POST", "/api/resign/replaceandresign/android", bytes.NewBuffer(bodyBytes))
	// 	req.Header.Set("Content-Type", "application/json")
	// 	router.ServeHTTP(w, req)

	// 	wg.Wait() // Wait for the async job to complete

	// 	// Give a small additional wait to ensure the callback is processed
	// 	time.Sleep(100 * time.Millisecond)

	// 	assert.Equal(t, http.StatusOK, w.Code)
	// 	assert.True(t, callbackReceived, "Callback should have been received")
	// })
}

func TestReplaceAndResignIOS(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	var wg sync.WaitGroup
	signingHandler := NewSigningHandler(&wg)
	router.POST("/api/resign/replaceandresign/ios", signingHandler.ReplaceAndResign)

	// Create a temporary directory for test files
	// Ensure tmp directory exists or use system temp
	tmpBaseDir := "./tmp"
	if _, err := os.Stat(tmpBaseDir); os.IsNotExist(err) {
		err = os.MkdirAll(tmpBaseDir, 0755)
		assert.NoError(t, err)
	}

	tempDir, err := os.MkdirTemp(tmpBaseDir, "signing-test-ios")
	assert.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create dummy files
	ipaPath := filepath.Join(tempDir, "sample.ipa")
	signPath := filepath.Join(tempDir, "sample.mobileprovision")
	resourcePath := filepath.Join(tempDir, "resources.zip")
	os.WriteFile(ipaPath, []byte("ipa"), 0644)
	os.WriteFile(signPath, []byte("sign"), 0644)
	os.WriteFile(resourcePath, []byte("zip"), 0644)

	// Setup a test server to serve the files
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sample.ipa":
			http.ServeFile(w, r, ipaPath)
		case "/sample.mobileprovision":
			http.ServeFile(w, r, signPath)
		case "/resources.zip":
			http.ServeFile(w, r, resourcePath)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	// --- Test Cases ---

	t.Run("Successful Request", func(t *testing.T) {
		reqBody := &domain.ReplaceAndResignRequest{
			AppURL:       ts.URL + "/sample.ipa",
			SignURL:      ts.URL + "/sample.mobileprovision",
			ResourceURL:  ts.URL + "/resources.zip",
			SignPassword: "password",
			AppKey:       "testappkey",
		}
		bodyBytes, _ := json.Marshal(reqBody)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/resign/replaceandresign/ios", bytes.NewBuffer(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "Replace and resign job submitted successfully")
	})

	t.Run("Invalid JSON", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/resign/replaceandresign/ios", bytes.NewBuffer([]byte("{invalid json}")))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Invalid request body")
	})

	t.Run("Missing Required Fields", func(t *testing.T) {
		reqBody := &domain.ReplaceAndResignRequest{
			SignURL:      ts.URL + "/sample.mobileprovision",
			SignPassword: "password",
		}
		bodyBytes, _ := json.Marshal(reqBody)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/resign/replaceandresign/ios", bytes.NewBuffer(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Missing required fields for iOS")
	})
}
