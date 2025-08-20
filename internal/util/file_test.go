package util

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"howett.net/plist"
)

func TestModifyMetaDataPlist(t *testing.T) {
	// Create a temporary plist file
	dir := "./test"
	err := os.MkdirAll(dir, 0755)
	assert.NoError(t, err)

	tmpFile, err := os.CreateTemp(dir, "test.plist")
	assert.NoError(t, err)
	defer os.Remove(tmpFile.Name())

	// Write initial plist content
	initial := map[string]interface{}{
		"TestKey": "TestValue",
	}
	data, err := plist.MarshalIndent(initial, plist.XMLFormat, "\t")
	assert.NoError(t, err)
	_, err = tmpFile.Write(data)
	assert.NoError(t, err)
	tmpFile.Close()

	// Call the function
	iCode := "test-icode"
	err = ModifyMetaDataPlist(tmpFile.Name(), iCode)
	assert.NoError(t, err)

	// Read back and check
	updatedData, err := os.ReadFile(tmpFile.Name())
	assert.NoError(t, err)
	var result map[string]interface{}
	_, err = plist.Unmarshal(updatedData, &result)
	assert.NoError(t, err)
	assert.Equal(t, iCode, result["iCode"])
	assert.Equal(t, "TestValue", result["TestKey"])
}

func TestModifyInfoPlist(t *testing.T) {
	// Ensure test directory exists
	dir := "./test"
	err := os.MkdirAll(dir, 0755)
	assert.NoError(t, err)

	// Create a temporary plist file
	tmpFile, err := os.CreateTemp(dir, "info.plist")
	assert.NoError(t, err)
	defer os.Remove(tmpFile.Name())

	// Write initial plist content
	initial := map[string]interface{}{
		"CFBundleDisplayName":        "OldName",
		"CFBundleShortVersionString": "1.0",
		"CFBundleVersion":            "1",
	}
	data, err := plist.MarshalIndent(initial, plist.XMLFormat, "\t")
	assert.NoError(t, err)
	_, err = tmpFile.Write(data)
	assert.NoError(t, err)
	tmpFile.Close()

	// Call the function
	appKey := "testAppKey"
	version := "2.0"
	buildVersion := "42"
	projectName := "TestProject"
	err = ModifyInfoPlist(tmpFile.Name(), appKey, version, buildVersion, projectName)
	assert.NoError(t, err)

	// Read back and check
	updatedData, err := os.ReadFile(tmpFile.Name())
	assert.NoError(t, err)
	var result map[string]interface{}
	_, err = plist.Unmarshal(updatedData, &result)
	assert.NoError(t, err)
	assert.Equal(t, projectName, result["CFBundleDisplayName"])
	assert.Equal(t, version, result["CFBundleShortVersionString"])
	assert.Equal(t, buildVersion, result["CFBundleVersion"])

	// Check CFBundleURLTypes
	urlTypes, ok := result["CFBundleURLTypes"].([]interface{})
	assert.True(t, ok)
	assert.NotEmpty(t, urlTypes)
	dic, ok := urlTypes[0].(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, "Editor", dic["CFBundleTypeRole"])
	assert.Equal(t, "houtu", dic["CFBundleURLName"])
	schemes, ok := dic["CFBundleURLSchemes"].([]interface{})
	assert.True(t, ok)
	assert.Contains(t, schemes, appKey)
}
