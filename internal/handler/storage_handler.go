package handler

import (
	"buildSignature/internal/config"
	"buildSignature/internal/response"
	"buildSignature/internal/storage"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

// StorageHandler handles requests for file storage operations.
type StorageHandler struct {
	storageService storage.StorageService
}

// NewStorageHandler creates a new StorageHandler.
func NewStorageHandler(cfg *config.Config) (*StorageHandler, error) {
	var storageService storage.StorageService
	var err error

	switch cfg.Storage.Provider {
	case "s3":
		storageService, err = storage.NewS3Service(context.TODO(), cfg.Storage.S3.Region, cfg.Storage.S3.Endpoint, cfg.Storage.S3.AccessKey, cfg.Storage.S3.SecretKey)
	case "oss":
		storageService, err = storage.NewOssService(cfg.Storage.Oss.Endpoint, cfg.Storage.Oss.AccessKeyID, cfg.Storage.Oss.AccessKeySecret)
	default:
		return nil, fmt.Errorf("invalid storage provider: %s", cfg.Storage.Provider)
	}

	if err != nil {
		return nil, err
	}

	return &StorageHandler{
		storageService: storageService,
	}, nil
}

// Upload handles file uploads.
func (h *StorageHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "file is required")
		return
	}

	src, err := file.Open()
	if err != nil {
		response.Error(c, "failed to open file", nil)
		return
	}
	defer src.Close()

	url, err := h.storageService.Upload(c.PostForm("bucket"), file.Filename, src)
	if err != nil {
		go h.Callback(c.PostForm("callback_url"), "", err)
		response.Error(c, err.Error(), nil)
		return
	}

	response.Success(c, gin.H{"url": url})

	go h.Callback(c.PostForm("callback_url"), url, nil)
}

// Download handles file downloads.
func (h *StorageHandler) Download(c *gin.Context) {
	bucket := c.Query("bucket")
	key := c.Query("key")

	if bucket == "" || key == "" {
		response.BadRequest(c, "bucket and key are required")
		return
	}

	body, err := h.storageService.Download(bucket, key)
	if err != nil {
		response.Error(c, err.Error(), nil)
		return
	}
	defer body.Close()

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", key))
	io.Copy(c.Writer, body)
}

// Callback sends a POST request to the specified URL with the result of the file operation.
func (h *StorageHandler) Callback(callbackURL, fileURL string, err error) {
	if callbackURL == "" {
		return
	}

	status := "success"
	message := ""
	if err != nil {
		status = "failure"
		message = err.Error()
	}

	payload := gin.H{
		"status":  status,
		"url":     fileURL,
		"message": message,
	}

	jsonPayload, _ := json.Marshal(payload)
	http.Post(callbackURL, "application/json", bytes.NewBuffer(jsonPayload))
}
