package handler

import (
	"buildSignature/internal/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

// MetricsHandler handles metrics endpoints
type MetricsHandler struct {
}

// NewMetricsHandler creates a new metrics handler instance
func NewMetricsHandler() *MetricsHandler {
	return &MetricsHandler{}
}

// GetMetrics returns basic application metrics
func (h *MetricsHandler) GetMetrics(c *gin.Context) {
	// Simple metrics without Kafka
	metrics := gin.H{
		"status":  "healthy",
		"version": "1.0.0",
	}

	response.SuccessWithCode(c, http.StatusOK, metrics)
}
