package utils

import (
	"encoding/xml"
	"fmt"
	"os"
	"strings"
)

// PlistDict represents a plist dictionary
type PlistDict struct {
	XMLName xml.Name      `xml:"dict"`
	Keys    []string      `xml:"key"`
	Values  []interface{} `xml:",any"`
}

// PlistString represents a plist string
type PlistString struct {
	XMLName xml.Name `xml:"string"`
	Value   string   `xml:",chardata"`
}

// PlistArray represents a plist array
type PlistArray struct {
	XMLName xml.Name      `xml:"array"`
	Items   []interface{} `xml:",any"`
}

// Plist represents the root plist structure
type Plist struct {
	XMLName xml.Name  `xml:"plist"`
	Version string    `xml:"version,attr"`
	Dict    PlistDict `xml:"dict"`
}

// FindAppBundlePath finds the .app bundle path in the Payload directory
func FindAppBundlePath(payloadPath string) (string, error) {
	entries, err := os.ReadDir(payloadPath)
	if err != nil {
		return "", fmt.Errorf("failed to read payload directory: %v", err)
	}

	for _, entry := range entries {
		if entry.IsDir() && strings.HasSuffix(entry.Name(), ".app") {
			return entry.Name(), nil
		}
	}

	return "", fmt.Errorf("no .app bundle found in payload directory")
}

// ModifyMetaDataPlist modifies the MetaData.plist file to add iCode
func ModifyMetaDataPlist(plistPath, iCode string) error {
	// Check if file exists
	if _, err := os.Stat(plistPath); os.IsNotExist(err) {
		// Create new MetaData.plist file
		plistContent := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>iCode</key>
	<string>%s</string>
</dict>
</plist>`, iCode)
		
		err = os.WriteFile(plistPath, []byte(plistContent), 0644)
		if err != nil {
			return fmt.Errorf("failed to create plist file: %v", err)
		}
		return nil
	}

	// Read existing plist file
	data, err := os.ReadFile(plistPath)
	if err != nil {
		return fmt.Errorf("failed to read plist file: %v", err)
	}

	// Parse plist (simplified - in production you'd use a proper plist parser)
	// For now, we'll do a simple string replacement
	content := string(data)

	// Check if iCode already exists
	if strings.Contains(content, "<key>iCode</key>") {
		// Replace existing iCode value
		content = strings.ReplaceAll(content,
			"<key>iCode</key>\n\t<string>.*</string>",
			fmt.Sprintf("<key>iCode</key>\n\t<string>%s</string>", iCode))
	} else {
		// Add iCode before closing dict
		insertPoint := strings.LastIndex(content, "</dict>")
		if insertPoint == -1 {
			return fmt.Errorf("invalid plist format: no closing dict found")
		}

		newEntry := fmt.Sprintf("\n\t<key>iCode</key>\n\t<string>%s</string>", iCode)
		content = content[:insertPoint] + newEntry + content[insertPoint:]
	}

	// Write back to file
	err = os.WriteFile(plistPath, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("failed to write plist file: %v", err)
	}

	return nil
}

// ModifyInfoPlist modifies the Info.plist file with app metadata
func ModifyInfoPlist(plistPath, appKey, version, buildVersion, projectName string) error {
	// Read existing plist file
	data, err := os.ReadFile(plistPath)
	if err != nil {
		return fmt.Errorf("failed to read plist file: %v", err)
	}

	content := string(data)

	// Replace CFBundleIdentifier
	content = replacePlistValue(content, "CFBundleIdentifier", appKey)

	// Replace CFBundleDisplayName
	content = replacePlistValue(content, "CFBundleDisplayName", projectName)

	// Replace CFBundleShortVersionString
	content = replacePlistValue(content, "CFBundleShortVersionString", version)

	// Replace CFBundleVersion
	content = replacePlistValue(content, "CFBundleVersion", buildVersion)

	// Add or modify URL schemes
	content = addURLSchemes(content, appKey)

	// Validate XML structure by checking for proper closing tags after modifications
	if !strings.Contains(content, "</plist>") || !strings.Contains(content, "</dict>") {
		return fmt.Errorf("failed to parse Info.plist: invalid XML structure")
	}

	// Write back to file
	err = os.WriteFile(plistPath, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("failed to write plist file: %v", err)
	}

	return nil
}

// replacePlistValue replaces a value in plist content
func replacePlistValue(content, key, value string) string {
	// Simple replacement - in production you'd use regex
	oldPattern := fmt.Sprintf("<key>%s</key>\n\t<string>", key)
	if strings.Contains(content, oldPattern) {
		start := strings.Index(content, oldPattern)
		if start != -1 {
			valueStart := start + len(oldPattern)
			end := strings.Index(content[valueStart:], "</string>")
			if end != -1 {
				newContent := content[:valueStart] + value + content[valueStart+end:]
				return newContent
			}
		}
	}

	// If key doesn't exist, add it before closing dict
	// But only if the XML structure is valid (has closing dict tag)
	insertPoint := strings.LastIndex(content, "</dict>")
	if insertPoint != -1 {
		newEntry := fmt.Sprintf("\n\t<key>%s</key>\n\t<string>%s</string>", key, value)
		return content[:insertPoint] + newEntry + content[insertPoint:]
	}

	// If no closing dict tag found, don't modify the content
	// This will cause the validation to fail later
	return content
}

// addURLSchemes adds URL schemes to the plist
func addURLSchemes(content, appKey string) string {
	urlSchemeEntry := fmt.Sprintf(`
	<key>CFBundleURLTypes</key>
	<array>
		<dict>
			<key>CFBundleTypeRole</key>
			<string>Editor</string>
			<key>CFBundleURLName</key>
			<string>houtu</string>
			<key>CFBundleURLSchemes</key>
			<array>
				<string>%s</string>
			</array>
		</dict>
	</array>`, appKey)

	// Check if CFBundleURLTypes already exists
	if strings.Contains(content, "<key>CFBundleURLTypes</key>") {
		// Replace existing URL schemes
		// This is simplified - in production you'd parse and modify properly
		return content
	}

	// Add URL schemes before closing dict
	// But only if the XML structure is valid (has closing dict tag)
	insertPoint := strings.LastIndex(content, "</dict>")
	if insertPoint != -1 {
		return content[:insertPoint] + urlSchemeEntry + content[insertPoint:]
	}

	// If no closing dict tag found, don't modify the content
	// This will cause the validation to fail later
	return content
}

// GetIPAPackageType returns the package type for iOS
func GetIPAPackageType() string {
	return ".ipa"
}

// GetIPAZipExtension returns the zip extension for iOS
func GetIPAZipExtension() string {
	return ".zip"
}
