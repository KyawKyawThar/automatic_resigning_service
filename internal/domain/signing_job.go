package domain

import (
	"fmt"
	"time"
)

// Platform represents the target platform for app signing
type Platform string

const (
	PlatformAndroid Platform = "android"
	PlatformIOS     Platform = "ios"
)

// JobStatus represents the current status of a signing job
type JobStatus string

const (
	JobStatusPending    JobStatus = "pending"
	JobStatusProcessing JobStatus = "processing"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
)

type FirmType int

const (
	FirmApk       FirmType = 3
	CustomFirmApk FirmType = 4
	LeguFirmApk   FirmType = 5 // Not defined in java code, but added for completeness
	WyFirmApk     FirmType = 6 // Not defined in java code, but added for completeness
)

// SigningJob represents a signing job entity
type SigningJob struct {
	ID            string     `json:"id" gorm:"primaryKey"`
	Code          string     `json:"code" gorm:"type:varchar(50);not null"`
	Platform      Platform   `json:"platform" gorm:"type:varchar(20);not null"`
	AppURL        string     `json:"app_url" gorm:"type:text;not null"`
	SignURL       string     `json:"sign_url" gorm:"type:text;not null"`
	SignPassword  string     `json:"sign_password" gorm:"type:varchar(255);not null"`
	Alias         string     `json:"alias" gorm:"type:varchar(100);not null"`
	AliasPassword string     `json:"alias_password" gorm:"type:varchar(255);not null"`
	PackageName   string     `json:"package_name" gorm:"type:varchar(255);not null"`
	VersionCode   string     `json:"version_code" gorm:"type:varchar(50);not null"`
	VersionName   string     `json:"version_name" gorm:"type:varchar(50);not null"`
	ProjectName   string     `json:"project_name" gorm:"type:varchar(255);not null"`
	AppKey        string     `json:"app_key,omitempty" gorm:"type:varchar(255)"`
	MinSDKVersion string     `json:"min_sdk_version" gorm:"type:varchar(20)"`
	DesURL        string     `json:"des_url" gorm:"type:text;not null"`
	DisURL        string     `json:"dis_url,omitempty" gorm:"type:text"` // iOS distribution certificate URL
	Status        JobStatus  `json:"status" gorm:"type:varchar(20);default:'pending'"`
	ResultURL     string     `json:"result_url" gorm:"type:text"`
	ErrorMessage  string     `json:"error_message" gorm:"type:text"`
	CreatedAt     time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	CompletedAt   *time.Time `json:"completed_at"`

	// Extended fields for replace and resign functionality
	ResourceURL string `json:"resource_url,omitempty" gorm:"type:text"`   // New resources ZIP URL
	Profile     string `json:"profile,omitempty" gorm:"type:varchar(50)"` // Profile identifier
	FirmType    *int   `json:"firm_type,omitempty" gorm:"type:int"`       // Firmware type for hardening
}

// AndroidSigningRequest represents the full legacy request payload (for backward compatibility)
type AndroidSigningRequest struct {
	Code          string `json:"code" binding:"required"`
	AppURL        string `json:"appUrl" binding:"required" validate:"url"`
	SignURL       string `json:"signUrl" binding:"required" validate:"url"`
	SignPassword  string `json:"signPassword" binding:"required"`
	Alias         string `json:"alias" binding:"required"`
	AliasPassword string `json:"aliasPassword" binding:"required"`
	PackageName   string `json:"packageName" binding:"required"`
	VersionCode   string `json:"versionCode" binding:"required"`
	VersionName   string `json:"versionName" binding:"required"`
	ProjectName   string `json:"projectName" binding:"required"`
	FirmType      *int   `json:"firmType,omitempty"` // Optional firmware type
	DesURL        string `json:"desUrl" binding:"required" validate:"url"`
	MinSDKVersion string `json:"minSdkVersion,omitempty"`
	Profile       string `json:"profile,omitempty"`
}

// ResignAndBuildRequest represents the new simplified request payload for /app/resignandbuild
// Supports both new camelCase format and legacy format for backward compatibility
type ResignAndBuildRequest struct {
	// Core required fields (new format)
	Platform         string `json:"platform" binding:"required"`
	AppURL           string `json:"appUrl" binding:"required" validate:"url"`
	SignURL          string `json:"signUrl" binding:"required" validate:"url"`
	KeystorePassword string `json:"keystorePassword,omitempty"`
	KeyAlias         string `json:"keyAlias,omitempty"`
	KeyPassword      string `json:"keyPassword,omitempty"`

	// Legacy format support (optional)
	Code          string `json:"code,omitempty"`
	SignPassword  string `json:"signPassword,omitempty"`
	Alias         string `json:"alias,omitempty"`
	AliasPassword string `json:"aliasPassword,omitempty"`
	PackageName   string `json:"packageName,omitempty"`
	VersionCode   string `json:"versionCode,omitempty"`
	VersionName   string `json:"versionName,omitempty"`
	ProjectName   string `json:"projectName,omitempty"`
	FirmType      *int   `json:"firmType,omitempty"`
	DesURL        string `json:"desUrl,omitempty"`
	MinSDKVersion string `json:"minSdkVersion,omitempty"`
	ResourceURL   string `json:"resourceUrl,omitempty"` // New resources ZIP URL
	DisURL        string `json:"disURL,omitempty"`      // iOS distribution certificate URL
	AppKey        string `json:"appKey,omitempty"`      // App key for iOS resign
	Profile       string `json:"profile,omitempty"`
}

// GetKeystorePassword returns the keystore password from either new or legacy format
func (r *ResignAndBuildRequest) GetKeystorePassword() string {
	if r.KeystorePassword != "" {
		return r.KeystorePassword
	}
	return r.SignPassword
}

// GetKeyAlias returns the key alias from either new or legacy format
func (r *ResignAndBuildRequest) GetKeyAlias() string {
	if r.KeyAlias != "" {
		return r.KeyAlias
	}
	return r.Alias
}

// GetKeyPassword returns the key password from either new or legacy format
func (r *ResignAndBuildRequest) GetKeyPassword() string {
	if r.KeyPassword != "" {
		return r.KeyPassword
	}
	return r.AliasPassword
}

// Validate ensures the request has the required fields in either format
func (r *ResignAndBuildRequest) Validate() error {
	if r.GetKeystorePassword() == "" {
		return fmt.Errorf("keystorePassword or signPassword is required")
	}
	if r.GetKeyAlias() == "" {
		return fmt.Errorf("keyAlias or alias is required")
	}
	if r.GetKeyPassword() == "" {
		return fmt.Errorf("keyPassword or aliasPassword is required")
	}
	return nil
}

// SigningResponse represents the response for signing requests
type SigningResponse struct {
	JobID   string    `json:"job_id"`
	Status  JobStatus `json:"status"`
	Message string    `json:"message"`
}

// ReplaceAndResignRequest represents the request for replace and resign API
// This matches the Java build-signature project API format
type ReplaceAndResignRequest struct {
	ID            int64  `json:"id,omitempty"`
	AppURL        string `json:"appUrl,omitempty"`
	SignFile      string `json:"signFile,omitempty"`
	SignPassword  string `json:"signPassword,omitempty"`
	Version       string `json:"version,omitempty"`
	ProjectName   string `json:"projectName,omitempty"`
	DisURL        string `json:"disUrl,omitempty"`
	DesURL        string `json:"desUrl,omitempty"`
	ResourceURL   string `json:"resourceUrl,omitempty"`
	PrimaryAKI    string `json:"primaryAKI,omitempty"`
	PrimaryAKS    string `json:"primaryAKS,omitempty"`
	PrimaryBN     string `json:"primaryBN,omitempty"`
	PrimaryEP     string `json:"primaryEP,omitempty"`
	PrimaryAI     string `json:"primaryAI,omitempty"`
	BackUpAKI     string `json:"backUpAKI,omitempty"`
	BackUpAKS     string `json:"backUpAKS,omitempty"`
	BackUpBN      string `json:"backUpBN,omitempty"`
	BackUpEP      string `json:"backUpEP,omitempty"`
	AmazonS3AKI   string `json:"amazonS3AKI,omitempty"`
	AmazonS3AKS   string `json:"amazonS3AKS,omitempty"`
	AmazonS3BN    string `json:"amazonS3BN,omitempty"`
	AmazonS3EP    string `json:"amazonS3EP,omitempty"`
	Profile       string `json:"profile,omitempty"`
	AppKey        string `json:"appKey,omitempty"`
	Sign          string `json:"sign,omitempty"`
	Unique        string `json:"unique,omitempty"`
	SignURL       string `json:"signUrl,omitempty"`
	Alias         string `json:"alias,omitempty"`
	AliasPassword string `json:"aliasPassword,omitempty"`
	PackageName   string `json:"packageName,omitempty"`
	VersionCode   string `json:"versionCode,omitempty"`
	MinSDKVersion string `json:"minSdkVersion,omitempty"`
	Code          string `json:"code,omitempty"`
}
