package domain

import "time"

// CallBackVo represents the callback data sent to the client.
type CallBackVo struct {
	ResignTaskID   string    `json:"resign_task_id"`
	Status         bool      `json:"status"`
	Message        string    `json:"message"`
	Size           string    `json:"size"`
	PathOfDownload string    `json:"path_of_download"`
	CompletedAt    time.Time `json:"completed_at"`
	Profile        string    `json:"profile"`
	Unique         string    `json:"unique"`
	IsResource     bool      `json:"is_resource"`
}
