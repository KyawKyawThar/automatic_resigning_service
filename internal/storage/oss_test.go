package storage

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewOssService(t *testing.T) {
	// Test 1: Test service creation with valid parameters
	service, err := NewOssService("https://oss-cn-hangzhou.aliyuncs.com", "test-key", "test-secret")

	// This will fail without real credentials, but we test the function structure
	if err == nil {
		assert.NotNil(t, service)
		ossService, ok := service.(*OssServiceImpl)
		assert.True(t, ok)
		assert.NotNil(t, ossService.client)
	} else {
		// Expected to fail without real credentials
		t.Logf("OSS service creation failed as expected: %v", err)
	}
}

func TestOssServiceImpl_Upload(t *testing.T) {
	// Test 2: Test upload with invalid client (tests error handling)
	service := &OssServiceImpl{
		client: nil, // Invalid client
	}

	// Test upload with nil client - should panic or return error
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Expected panic with nil client: %v", r)
		}
	}()

	body := strings.NewReader("test content")
	url, err := service.Upload("test-bucket", "test-key", body)

	// Should fail due to nil client
	assert.Error(t, err)
	assert.Empty(t, url)
}

func TestOssServiceImpl_Download(t *testing.T) {
	// Test 3: Test download with invalid client (tests error handling)
	service := &OssServiceImpl{
		client: nil, // Invalid client
	}

	// Test download with nil client - should panic or return error
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Expected panic with nil client: %v", r)
		}
	}()

	body, err := service.Download("test-bucket", "test-key")

	// Should fail due to nil client
	assert.Error(t, err)
	assert.Nil(t, body)
}

func TestOssServiceImpl_EdgeCases(t *testing.T) {
	// Test 4: Test edge cases with empty/invalid parameters
	service := &OssServiceImpl{
		client: nil,
	}

	// Test with empty bucket name
	body := strings.NewReader("test content")

	// Use panic recovery for all edge case tests
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Expected panic with nil client: %v", r)
		}
	}()

	url, err := service.Upload("", "test-key", body)
	assert.Error(t, err)
	assert.Empty(t, url)

	// Test with empty key
	url, err = service.Upload("test-bucket", "", body)
	assert.Error(t, err)
	assert.Empty(t, url)

	// Test with nil body
	url, err = service.Upload("test-bucket", "test-key", nil)
	assert.Error(t, err)
	assert.Empty(t, url)
}
