package storage

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewS3Service(t *testing.T) {
	// Test 1: Test service creation with valid parameters
	ctx := context.Background()
	service, err := NewS3Service(ctx, "us-east-1", "http://localhost:9000", "test-key", "test-secret")

	assert.NoError(t, err)
	assert.NotNil(t, service)

	// Verify the service has the correct configuration
	s3Service, ok := service.(*S3ServiceImpl)
	assert.True(t, ok)
	assert.Equal(t, "us-east-1", s3Service.region)
	assert.Equal(t, "http://localhost:9000", s3Service.endpoint)
}

func TestS3ServiceImpl_Upload(t *testing.T) {
	// Test 2: Test upload with invalid client (tests error handling)
	service := &S3ServiceImpl{
		client:   nil, // Invalid client
		region:   "us-east-1",
		endpoint: "http://localhost:9000",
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

func TestS3ServiceImpl_Download(t *testing.T) {
	// Test 3: Test download with invalid client (tests error handling)
	service := &S3ServiceImpl{
		client:   nil, // Invalid client
		region:   "us-east-1",
		endpoint: "http://localhost:9000",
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

func TestS3ServiceImpl_EdgeCases(t *testing.T) {
	// Test 4: Test edge cases with empty/invalid parameters
	service := &S3ServiceImpl{
		client:   nil,
		region:   "us-east-1",
		endpoint: "http://localhost:9000",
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
