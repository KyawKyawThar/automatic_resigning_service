package util

import "time"

func SetDefaultValueIfEmpty(value, defaultValue string) string {
	if value == "" {
		return defaultValue
	}
	return value
}

func GenerateJobID() string {
	// 生成唯一的任务ID
	return "job_" + time.Now().Format("20060102150405") + "_" + time.Now().Format("000000")
}
