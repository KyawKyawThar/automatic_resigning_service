package ipa

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestUnzip(t *testing.T) {
	// Create a temporary directory for the test using os.MkdirTemp
	tmpDir, err := os.MkdirTemp("", "unzip-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a dummy zip file (simulating an IPA)
	zipPath := filepath.Join(tmpDir, "test.zip")
	destDir := filepath.Join(tmpDir, "output")

	// Create a new zip archive.
	newZipFile, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("Failed to create zip file: %v", err)
	}
	zipWriter := zip.NewWriter(newZipFile)

	// Add some files to the archive
	filesToZip := []struct {
		Name, Body string
	}{
		{"test.txt", "hello world"},
		{"folder/test2.txt", "another file"},
	}

	for _, file := range filesToZip {
		f, err := zipWriter.Create(file.Name)
		if err != nil {
			t.Fatalf("Failed to create entry in zip: %v", err)
		}
		_, err = f.Write([]byte(file.Body))
		if err != nil {
			t.Fatalf("Failed to write to entry in zip: %v", err)
		}
	}

	zipWriter.Close()
	newZipFile.Close()

	// Call the Unzip function
	if err := Unzip(zipPath, destDir); err != nil {
		t.Fatalf("Unzip failed: %v", err)
	}

	// Verify the files were extracted
	for _, file := range filesToZip {
		extractedFilePath := filepath.Join(destDir, file.Name)
		if _, err := os.Stat(extractedFilePath); os.IsNotExist(err) {
			t.Errorf("Expected file to be extracted, but it was not: %s", extractedFilePath)
		}

		// Read the extracted file content using os.ReadFile
		content, err := os.ReadFile(extractedFilePath)
		if err != nil {
			t.Errorf("Failed to read extracted file: %v", err)
		}

		if string(content) != file.Body {
			t.Errorf("File content mismatch. Got %q, want %q", string(content), file.Body)
		}
	}
}
