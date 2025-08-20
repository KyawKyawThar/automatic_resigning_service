package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVerifyAndroidSignature(t *testing.T) {
	// This test requires a real signed APK and the apksigner tool.
	// For now, we'll just check that the function doesn't panic.
	// A more complete test would require setting up a test environment
	// with a dummy APK and the necessary tools.
	_, err := VerifyAndroidSignature("dummy.apk", "21", "dummy_apksigner.jar")
	assert.Error(t, err)
}

func TestVerifyIosSignature(t *testing.T) {
	// This test requires a real signed IPA and the codesign tool.
	// For now, we'll just check that the function doesn't panic.
	// A more complete test would require setting up a test environment
	// with a dummy IPA.
	_, err := VerifyIosSignature("dummy.ipa")
	assert.Error(t, err)
}
