package domain

import "time"

// ResignJob 重签任务 - 对应Java SignatureVo
type ResignJob struct {
	ID            string `json:"id"`
	Code          string `json:"code"`     // channel code
	Platform      string `json:"platform"` // android/ios
	AppURL        string `json:"app_url"`
	VersionCode   string `json:"version_code"`
	MinSDKVersion string `json:"min_sdk_version"`

	SignURL       string `json:"sign_url"`
	Alias         string `json:"alias"`
	PackageName   string `json:"package_name"`
	SignPassword  string `json:"sign_password"`
	SignName      string `json:"sign_name"`
	AliasPassword string `json:"alias_password"`
	FirmType      int    `json:"firm_type"`
	SignFile      string `json:"sign_file"`
	DesURL        string `json:"des_url"`

	// Workflow control flags
	AllowPackageNameChange bool `json:"allow_package_name_change"` // Allow package name modification for replace-and-resign workflows

	// iOS specific fields
	ResourceURL string `json:"resource_url"` // For iOS resource replacement
	DisURL      string `json:"dis_url"`      // iOS distribution certificate URL

	ProjectName string `json:"project_name"`
	VersionName string `json:"version_name"`
	Type        string `json:"type"`
	AppKey      string `json:"app_key"`

	Sign  string `json:"sign"`
	IP    string `json:"ip"`
	User  string `json:"user_name"`
	Pass  string `json:"password"`
	CerID string `json:"cer_id"`
	Port  int    `json:"port"`

	// Amazon S3配置
	PrimaryAKI string `json:"primary_aki"`
	PrimaryAKS string `json:"primary_aks"`
	PrimaryBN  string `json:"primary_bn"`
	PrimaryEP  string `json:"primary_ep"`
	PrimaryAI  string `json:"primary_ai"`
	BackUpAKI  string `json:"back_up_aki"`
	BackUpAKS  string `json:"back_up_aks"`
	BackUpBN   string `json:"back_up_bn"`
	BackUpEP   string `json:"back_up_ep"`

	AmazonAKI string `json:"amazon_aki"`
	AmazonAKS string `json:"amazon_aks"`
	AmazonBN  string `json:"amazon_bn"`
	AmazonEP  string `json:"amazon_ep"`

	Profile string `json:"profile"`
	Unique  string `json:"unique"`

	// 任务状态
	Status    string    `json:"status"` // queued, processing, completed, failed
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ResignResult 重签结果 - 对应Java CallBackVo
type ResignResult struct {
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

// JobState represents the state of a signing job through the workflow
type JobState struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`   // queued, downloading, decompiling, modifying, building, signing, verifying, uploading, completed, failed
	Progress  int       `json:"progress"` // 0-100 percentage
	Step      string    `json:"step"`     // current step in workflow
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Data      JobData   `json:"data"`
	Error     string    `json:"error,omitempty"`
}

// JobData contains the data needed for each step
type JobData struct {
	// Original request data
	ResignJob `json:"resign_job"`

	// Workflow data
	DownloadPath  string `json:"download_path,omitempty"`  // Path to downloaded file
	DecompilePath string `json:"decompile_path,omitempty"` // Path to decompiled files
	ModifiedPath  string `json:"modified_path,omitempty"`  // Path to modified files
	HardenedPath  string `json:"hardened_path,omitempty"`  // Path to hardened files
	BuildPath     string `json:"build_path,omitempty"`     // Path to built file
	SignedPath    string `json:"signed_path,omitempty"`    // Path to signed file
	VerifiedPath  string `json:"verified_path,omitempty"`  // Path to verified file
	UploadURL     string `json:"upload_url,omitempty"`     // S3 URL of uploaded file
	SignFile      string `json:"sign_file,omitempty"`      // Downloaded keystore filename

	// Step-specific data
	StepData map[string]interface{} `json:"step_data,omitempty"`
}

// WorkflowStep represents a step in the signing workflow
type WorkflowStep struct {
	ID          string    `json:"id"`
	JobID       string    `json:"job_id"`
	Step        string    `json:"step"`
	Status      string    `json:"status"` // pending, processing, completed, failed
	StartedAt   time.Time `json:"started_at,omitempty"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
	Error       string    `json:"error,omitempty"`
	Data        JobData   `json:"data"`
}

// WorkflowSteps defines the order of steps in the signing workflow
var WorkflowSteps = []string{
	"download",
	"decompile",
	"modify",
	"harden", // Hardening step (conditional based on FirmType)
	"build",
	"sign",
	"verify",
	"upload",
	"complete",
}

// HardeningSteps defines the available hardening types
var HardeningSteps = []string{
	"harden-apk",    // FirmType 3 - Standard APK hardening
	"harden-custom", // FirmType 4 - Custom hardening
	"harden-legu",   // FirmType 5 - Legu hardening
	"harden-wyfirm", // FirmType 6 - Wangyi hardening
}

// GetHardeningStep returns the specific hardening step based on FirmType
func GetHardeningStep(firmType int) string {
	switch firmType {
	case 3: // FirmApk - Standard APK hardening
		return "harden-apk"
	case 4: // CustomFirmApk - Custom hardening
		return "harden-custom"
	case 5: // LeguFirmApk - Legu hardening
		return "harden-legu"
	case 6: // WyFirmApk - Wangyi hardening
		return "harden-wyfirm"
	default:
		return "" // No hardening required
	}
}
