package utils

import (
	"path/filepath"
	"strings"
)

// GetFileNameFromURL 从URL中获取文件名
func GetFileNameFromURL(url string) string {
	// 简单的实现，实际可能需要更复杂的URL解析
	parts := strings.Split(url, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return ""
}

// GetFileNameWithoutExt 获取不带扩展名的文件名
func GetFileNameWithoutExt(fileName string) string {
	return strings.TrimSuffix(fileName, filepath.Ext(fileName))
}

// GetFileExtension 获取文件扩展名
func GetFileExtension(fileName string) string {
	return filepath.Ext(fileName)
}

// IsAPKFile 判断是否为APK文件
func IsAPKFile(fileName string) bool {
	return strings.ToLower(GetFileExtension(fileName)) == ".apk"
}

// IsIPAFile 判断是否为IPA文件
func IsIPAFile(fileName string) bool {
	return strings.ToLower(GetFileExtension(fileName)) == ".ipa"
}
