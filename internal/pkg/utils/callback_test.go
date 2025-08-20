package utils

import (
	"os"
	"testing"

	"buildSignature/internal/config"
	"buildSignature/internal/domain"
)

func TestGetCallbackURL(t *testing.T) {
	// Set up test environment
	originalAppMode := os.Getenv("APP_MODE")
	defer os.Setenv("APP_MODE", originalAppMode)

	// Create a test config
	testConfig := &config.Config{
		Callback: config.CallbackConf{
			ProdResign:      "http://prod.example.com/resign",
			PreResign:       "http://pre.example.com/resign",
			TestResign:      "http://test.example.com/resign",
			SkgProdResign:   "http://skg.example.com/resign",
			ProdResource:    "http://prod.example.com/resource",
			PreResource:     "http://pre.example.com/resource",
			TestResource:    "http://test.example.com/resource",
			SkgProdResource: "http://skg.example.com/resource",
		},
		App: config.Application{
			Env: "dev",
		},
	}

	// Set the config for testing
	config.SetConfig(testConfig)

	tests := []struct {
		name       string
		profile    string
		unique     string
		expected   string
		isResource bool
	}{
		{
			name:       "Production profile - resign",
			profile:    "prod",
			unique:     "",
			expected:   "http://prod.example.com/resign",
			isResource: false,
		},
		{
			name:       "Pre-production profile - resign",
			profile:    "pre",
			unique:     "",
			expected:   "http://pre.example.com/resign",
			isResource: false,
		},
		{
			name:       "Test profile - resign",
			profile:    "test",
			unique:     "",
			expected:   "http://test.example.com/resign",
			isResource: false,
		},
		{
			name:       "SKG unique - resign",
			profile:    "prod",
			unique:     "skg",
			expected:   "http://skg.example.com/resign",
			isResource: false,
		},
		{
			name:       "Production profile - resource",
			profile:    "prod",
			unique:     "",
			expected:   "http://prod.example.com/resource",
			isResource: true,
		},
		{
			name:       "SKG unique - resource",
			profile:    "prod",
			unique:     "skg",
			expected:   "http://skg.example.com/resource",
			isResource: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetCallbackURL(tt.profile, tt.unique, tt.isResource)
			if result != tt.expected {
				t.Errorf("GetCallbackURL(%s, %s, %t) = %s, want %s", tt.profile, tt.unique, tt.isResource, result, tt.expected)
			}
		})
	}
}

func TestSendCallback(t *testing.T) {
	// Set up test environment
	originalAppMode := os.Getenv("APP_MODE")
	defer os.Setenv("APP_MODE", originalAppMode)
	os.Setenv("APP_MODE", "dev") // Set to dev mode to avoid real HTTP calls

	// Create a test config
	testConfig := &config.Config{
		App: config.Application{
			Env: "dev",
		},
	}
	config.SetConfig(testConfig)

	callback := &domain.CallBackVo{
		ResignTaskID:   "test-123",
		Status:         true,
		Message:        "Test message",
		PathOfDownload: "/test/path",
	}

	// Test with empty URL (should return error)
	err := SendCallback(callback, "")
	if err == nil {
		t.Error("Expected error for empty callback URL, got nil")
	}

	// Test with valid URL in dev mode (should not return error, just log)
	err = SendCallback(callback, "http://example.com/callback")
	if err != nil {
		t.Errorf("Expected no error for valid URL in dev mode, got %v", err)
	}

	// Test with invalid URL format (should not return error in dev mode, just log)
	err = SendCallback(callback, "invalid-url")
	if err != nil {
		t.Errorf("Expected no error for invalid URL in dev mode, got %v", err)
	}
}
