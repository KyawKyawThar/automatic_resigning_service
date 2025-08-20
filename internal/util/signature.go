package util

import (
	"bytes"
	"os/exec"
)

// VerifyAndroidSignature verifies the signature of an Android APK file.
func VerifyAndroidSignature(apkPath, sdkVersion, apksignerPath string) ([]byte, error) {
	cmd := exec.Command("java", "-jar", apksignerPath, "verify", "--min-sdk-version", sdkVersion, "--verbose", apkPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if err != nil {
		return out.Bytes(), err
	}
	return out.Bytes(), nil
}

// VerifyIosSignature verifies the signature of an iOS IPA file.
func VerifyIosSignature(ipaPath string) ([]byte, error) {
	cmd := exec.Command("codesign", "--verify", "-vvvv", ipaPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if err != nil {
		return out.Bytes(), err
	}
	return out.Bytes(), nil
}
