package util

import (
	"fmt"
	"howett.net/plist"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// FindProjectRoot finds the project root directory by searching upwards for go.mod
func FindProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found in any parent directory")
		}
		dir = parent
	}
}

func GetStringFileNameByUrl(url string) string {
	parts := strings.Split(url, "/")
	return parts[len(parts)-1]
}

func GetStringFileNames(fileName string) string {
	return strings.ReplaceAll(fileName, "_", "")
}

func GetStringFileFirstNameByUrl(fileName string) string {
	parts := strings.Split(fileName, ".")
	return parts[0]
}

func GetMillisecond() string {
	return fmt.Sprintf("%d", time.Now().UnixNano()/int64(time.Millisecond))
}

func GetUniqueFileName(url string) string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("%d_%d", time.Now().UnixNano(), r.Intn(10000))
}

func FindAppBundlePath(payloadPath string) (string, error) {
	files, err := os.ReadDir(payloadPath)
	if err != nil {
		return "", err
	}
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".app") {
			return file.Name(), nil
		}
	}
	return "", fmt.Errorf(".app bundle not found in Payload")
}

func ModifyMetaDataPlist(filePath, iCode string) error {
	// Read the plist file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	// Parse the plist into a map
	var rootDict map[string]interface{}
	_, err = plist.Unmarshal(data, &rootDict)
	if err != nil {
		return err
	}

	// Set or update the iCode key
	rootDict["iCode"] = iCode

	// Marshal back to plist XML
	out, err := plist.MarshalIndent(rootDict, plist.XMLFormat, "\t")
	if err != nil {
		return err
	}

	// Write back to file
	err = os.WriteFile(filePath, out, os.ModePerm)
	if err != nil {
		return err
	}

	return nil
}

func ModifyInfoPlist(filePath, appKey, version, buildVersion, projectName string) error {
	// Read the plist file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	// Parse the plist into a map
	var rootDict map[string]interface{}
	_, err = plist.Unmarshal(data, &rootDict)
	if err != nil {
		return err
	}

	// Set basic keys
	rootDict["CFBundleDisplayName"] = projectName
	rootDict["CFBundleShortVersionString"] = version
	rootDict["CFBundleVersion"] = buildVersion

	// Handle CFBundleURLTypes
	urlTypes, ok := rootDict["CFBundleURLTypes"].([]interface{})
	if ok && len(urlTypes) > 0 {
		// Update first dictionary in array
		if dic, ok := urlTypes[0].(map[string]interface{}); ok {
			dic["CFBundleTypeRole"] = "Editor"
			dic["CFBundleURLName"] = "houtu"
			dic["CFBundleURLSchemes"] = []interface{}{appKey}
		}
	} else {
		// Create new entry
		newDic := map[string]interface{}{
			"CFBundleTypeRole":   "Editor",
			"CFBundleURLName":    "houtu",
			"CFBundleURLSchemes": []interface{}{appKey},
		}
		rootDict["CFBundleURLTypes"] = []interface{}{newDic}
	}

	// Marshal back to plist XML
	out, err := plist.MarshalIndent(rootDict, plist.XMLFormat, "\t")
	if err != nil {
		return err
	}

	// Write back to file
	err = os.WriteFile(filePath, out, os.ModePerm)
	if err != nil {
		return err
	}
	return nil
}
