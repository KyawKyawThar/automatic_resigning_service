package util

import (
	"archive/zip"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnzip(t *testing.T) {
	// Create a temporary directory for the test
	tmpDir, err := ioutil.TempDir("", "unzip-test")
	assert.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// Create a dummy zip file
	zipFile := filepath.Join(tmpDir, "test.zip")
	destDir := filepath.Join(tmpDir, "unzipped")

	// Create a new zip archive.
	newZipFile, err := os.Create(zipFile)
	assert.NoError(t, err)

	zipWriter := zip.NewWriter(newZipFile)

	// Add a file to the zip archive
	_, err = zipWriter.Create("test.txt")
	assert.NoError(t, err)

	// Add a directory to the zip archive
	_, err = zipWriter.Create("testdir/")
	assert.NoError(t, err)

	err = zipWriter.Close()
	assert.NoError(t, err)
	newZipFile.Close()

	// Unzip the file
	err = Unzip(zipFile, destDir)
	assert.NoError(t, err)

	// Check if the file was unzipped
	_, err = os.Stat(filepath.Join(destDir, "test.txt"))
	assert.NoError(t, err)

	// Check if the directory was unzipped
	info, err := os.Stat(filepath.Join(destDir, "testdir"))
	assert.NoError(t, err)
	assert.True(t, info.IsDir())
}
