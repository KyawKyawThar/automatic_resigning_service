package service

import (
	"buildSignature/internal/config"
	"buildSignature/internal/domain"
	"buildSignature/internal/pkg/utils"
	"buildSignature/internal/storage"
	"buildSignature/internal/util"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	glog "buildSignature/internal/logger"

	"go.uber.org/zap"
	"golang.org/x/sync/semaphore"
)

// WorkflowService handles individual workflow steps
type WorkflowService struct {
	// Callback function to send results
	sendResultCallback func(data []byte, topic string, key ...string)
	storageService     storage.StorageService
	logger             *zap.SugaredLogger
	decompileSemaphore *semaphore.Weighted
}

// NewWorkflowService creates a new workflow service instance
func NewWorkflowService(storageService storage.StorageService) *WorkflowService {
	// Initialize concurrency limit based on environment
	concurrencyLimit := int64(4) // Default for local development
	if _, err := os.Stat("/.dockerenv"); err == nil {
		// Running in Docker - use conservative concurrency limit
		concurrencyLimit = 2
	}

	return &WorkflowService{
		storageService:     storageService,
		logger:             glog.ZapLog,
		decompileSemaphore: semaphore.NewWeighted(concurrencyLimit),
	}
}

// SetSendResultCallback sets the callback function for sending results
func (s *WorkflowService) SetSendResultCallback(callback func(data []byte, topic string, key ...string)) {
	s.sendResultCallback = callback
}

// cleanScriptOutput removes excessive whitespace and special characters from script output
func (s *WorkflowService) cleanScriptOutput(output string) string {
	// Remove excessive whitespace and special characters
	cleaned := strings.TrimSpace(output)

	// Replace multiple consecutive spaces with single space using regex
	re := regexp.MustCompile(`\s+`)
	cleaned = re.ReplaceAllString(cleaned, " ")

	// Remove excessive newlines (keep maximum 2 consecutive newlines)
	for strings.Contains(cleaned, "\n\n\n") {
		cleaned = strings.ReplaceAll(cleaned, "\n\n\n", "\n\n")
	}

	// Remove non-printable characters except newlines and tabs
	var result strings.Builder
	for _, r := range cleaned {
		if r >= 32 && r <= 126 || r == '\n' || r == '\t' {
			result.WriteRune(r)
		}
	}

	return strings.TrimSpace(result.String())
}

// getConfig returns the application configuration with dev mode overrides
func (s *WorkflowService) getConfig() *config.Paths {
	basePaths := &config.GetConfig().App.Paths

	// Check for dev mode environment variables first
	devAppPath := os.Getenv("DEV_APP_PATH")
	devSignPath := os.Getenv("DEV_SIGN_PATH")

	// Auto-detect if we need dev paths (when paths are empty or pointing to Docker containers)
	needsDevPaths := (basePaths.AppPath == "" || basePaths.SignPath == "" ||
		strings.HasPrefix(basePaths.AppPath, "/app/") ||
		strings.HasPrefix(basePaths.SignPath, "/app/"))

	if devAppPath != "" || devSignPath != "" || needsDevPaths {
		// Get project root directory for relative paths
		workDir, err := util.FindProjectRoot()
		if err != nil {
			// Fallback to current working directory if project root not found
			workDir, _ = os.Getwd()
		}

		// Create a copy and override with dev paths
		devPaths := &config.Paths{
			AppPath:     basePaths.AppPath,
			SignPath:    basePaths.SignPath,
			LogPath:     basePaths.LogPath,
			ProjectPath: basePaths.ProjectPath,
			ApkToolPath: basePaths.ApkToolPath,
		}

		// Set dev paths with fallbacks
		if devAppPath != "" {
			devPaths.AppPath = devAppPath
		} else if needsDevPaths {
			devPaths.AppPath = filepath.Join(workDir, "tmp", "dev", "app")
		}

		if devSignPath != "" {
			devPaths.SignPath = devSignPath
		} else if needsDevPaths {
			devPaths.SignPath = filepath.Join(workDir, "tmp", "dev", "sign")
		}

		// Override tool paths for local development
		if needsDevPaths {
			devPaths.ApkToolPath = filepath.Join(workDir, "thrid", "apktool.jar")
		}

		// Ensure directories exist
		os.MkdirAll(devPaths.AppPath, 0755)
		os.MkdirAll(devPaths.SignPath, 0755)

		return devPaths
	}

	return basePaths
} // DownloadFiles downloads the required files for the job
func (s *WorkflowService) DownloadFiles(jobState domain.JobState) (domain.JobState, error) {
	glog.Infof("Downloading files for job: %s", jobState.ID)

	// Validate step
	if jobState.Step != "download" {
		originalStep := jobState.Step
		jobState.Status = "failed"
		jobState.Step = "download_failed"
		jobState.UpdatedAt = time.Now()
		return jobState, fmt.Errorf("unsupported step: %s", originalStep)
	}

	cfg := s.getConfig()

	// Create unique directories for this job to avoid file conflicts
	uniqueSuffix := fmt.Sprintf("_%s_%d", jobState.ID, time.Now().UnixNano())
	jobAppPath := cfg.AppPath + uniqueSuffix
	jobSignPath := cfg.SignPath + uniqueSuffix

	// Update status to downloading
	jobState.Status = "processing"
	jobState.Step = "downloading"
	jobState.Progress = 10
	jobState.UpdatedAt = time.Now()

	// Download APK/IPA file
	var (
		fileName string
		suffix   string
	)
	switch jobState.Data.ResignJob.Platform {
	case util.AndroidPlatform:
		fileName = util.GetStringFileNameByUrl(jobState.Data.ResignJob.AppURL)
		suffix = ""
	case util.IOSPlatform:
		fileName = util.GetUniqueFileName(jobState.Data.ResignJob.AppURL)
		suffix = util.SuffixIOS
	default:
		jobState.Status = "failed"
		jobState.Step = "unsupported_platform"
		jobState.UpdatedAt = time.Now()
		return jobState, fmt.Errorf("unsupported platform: %s", jobState.Data.ResignJob.Platform)
	}

	downloadPath := jobAppPath + "/" + fileName
	if err := s.downloadFile(jobState.Data.ResignJob.AppURL, fileName+suffix, jobAppPath); err != nil {
		jobState.Status = "failed"
		jobState.Step = "download_failed"
		jobState.UpdatedAt = time.Now()
		return jobState, fmt.Errorf("failed to download app file: %v", err)
	}
	jobState.Data.DownloadPath = downloadPath

	// Store the unique paths in the job state for later use
	if jobState.Data.StepData == nil {
		jobState.Data.StepData = make(map[string]interface{})
	}
	jobState.Data.StepData["jobAppPath"] = jobAppPath
	jobState.Data.StepData["jobSignPath"] = jobSignPath
	jobState.Data.StepData["fileName"] = fileName

	// Download signature file if needed
	if jobState.Data.ResignJob.SignURL != "" {
		signFileName := util.GetStringFileNameByUrl(jobState.Data.ResignJob.SignURL)
		if err := s.downloadFile(jobState.Data.ResignJob.SignURL, signFileName, jobSignPath); err != nil {
			jobState.Status = "failed"
			jobState.Step = "sign_download_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("failed to download signature file: %v", err)
		}
		jobState.Data.SignFile = signFileName
	}

	// Update status to download completed
	jobState.Step = "decompile"
	jobState.Progress = 20
	jobState.UpdatedAt = time.Now()

	glog.Infof("Download completed for job: %s", jobState.ID)
	return jobState, nil
}

// DecompileApp decompiles the downloaded app
func (s *WorkflowService) DecompileApp(jobState domain.JobState) (domain.JobState, error) {
	glog.Infof("Decompiling app for job: %s", jobState.ID)

	// Validate step
	if jobState.Step != "decompile" {
		originalStep := jobState.Step
		jobState.Status = "failed"
		jobState.Step = "decompile_failed"
		jobState.UpdatedAt = time.Now()
		return jobState, fmt.Errorf("unsupported step: %s", originalStep)
	}

	// Update status to decompiling
	jobState.Status = "processing"
	jobState.Step = "decompiling"
	jobState.Progress = 30
	jobState.UpdatedAt = time.Now()

	// Get the unique paths from the job state
	jobAppPath, exists := jobState.Data.StepData["jobAppPath"].(string)
	if !exists {
		cfg := s.getConfig()
		jobAppPath = cfg.AppPath // fallback to default
	}

	fileName := util.GetStringFileNameByUrl(jobState.Data.ResignJob.AppURL)

	// Generate job-specific directory name
	jobDirName := fmt.Sprintf("%d", time.Now().Unix())

	if jobState.Data.ResignJob.Platform == "android" {
		if err := s.decompileAPK(jobAppPath, fileName, jobDirName); err != nil {
			jobState.Status = "failed"
			jobState.Step = "decompile_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("failed to decompile APK: %v", err)
		}
		jobState.Data.DecompilePath = filepath.Join(jobAppPath, jobDirName)
	} else {
		if err := s.unzipIPA(&jobState, jobDirName); err != nil {
			jobState.Status = "failed"
			jobState.Step = "decompile_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("failed to unzip IPA: %v", err)
		}
	}

	jobState.Data.DecompilePath = filepath.Join(jobAppPath, jobDirName)
	jobState.Step = "modify"
	jobState.Progress = 40
	jobState.UpdatedAt = time.Now()

	glog.Infof("Decompile completed for job: %s, %s", jobState.ID, jobState.Step)
	jobState.Step = "modify"
	return jobState, nil
}

// ModifyApp modifies the app metadata
func (s *WorkflowService) ModifyApp(jobState domain.JobState) (domain.JobState, error) {
	glog.Infof("Modifying app for job: %s, current step: %s", jobState.ID, jobState.Step)

	// Validate step
	if jobState.Step != "modify" {
		originalStep := jobState.Step
		jobState.Status = "failed"
		jobState.Step = "modify_failed"
		jobState.UpdatedAt = time.Now()
		return jobState, fmt.Errorf("unsupported step: %s", originalStep)
	}

	// Validate decompile path
	if jobState.Data.DecompilePath == "" {
		jobState.Status = "failed"
		jobState.Step = "modify_failed"
		jobState.UpdatedAt = time.Now()
		return jobState, fmt.Errorf("decompile path is empty")
	}

	// Update status to modifying
	jobState.Status = "processing"
	jobState.Step = "modifying"
	jobState.Progress = 50
	jobState.UpdatedAt = time.Now()

	if jobState.Data.ResignJob.Platform == "android" {
		if err := s.modifyAPK(jobState.Data.DecompilePath, jobState.Data.ResignJob, ""); err != nil {
			jobState.Status = "failed"
			jobState.Step = "modify_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("failed to modify APK: %v", err)
		}
	} else {
		// For iOS, we need to modify metadata and replace resources
		if err := s.modifyIOSMetadata(jobState.Data.ResignJob, jobState.Data.DecompilePath); err != nil {
			jobState.Status = "failed"
			jobState.Step = "modify_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("failed to modify iOS metadata: %v", err)
		}

		// Replace iOS resources if provided
		if jobState.Data.ResignJob.ResourceURL != "" {
			if err := s.replaceIOSResources(jobState.Data.ResignJob, jobState.Data.DecompilePath); err != nil {
				jobState.Status = "failed"
				jobState.Step = "modify_failed"
				jobState.UpdatedAt = time.Now()
				return jobState, fmt.Errorf("failed to replace iOS resources: %v", err)
			}
		}
	}

	jobState.Data.ModifiedPath = jobState.Data.DecompilePath
	jobState.Status = "success"
	jobState.Progress = 60
	jobState.UpdatedAt = time.Now()

	glog.Infof("Modify completed for job: %s", jobState.ID)
	return jobState, nil
}

// HardenApp applies hardening to the modified app based on firmType
func (s *WorkflowService) HardenApp(jobState domain.JobState) (domain.JobState, error) {
	glog.Infof("Hardening app for job: %s, firmType: %d", jobState.ID, jobState.Data.ResignJob.FirmType)

	// Get specific hardening step name
	hardeningStep := domain.GetHardeningStep(jobState.Data.ResignJob.FirmType)
	if hardeningStep == "" {
		glog.Infof("No hardening required for firmType: %d", jobState.Data.ResignJob.FirmType)
		return jobState, nil
	}

	// Update status to specific hardening step
	jobState.Status = "processing"
	jobState.Step = hardeningStep
	jobState.Progress = 65
	jobState.UpdatedAt = time.Now()

	// Only Android apps support hardening currently
	if jobState.Data.ResignJob.Platform != "android" {
		glog.Infof("Skipping hardening for non-Android platform: %s", jobState.Data.ResignJob.Platform)
		return jobState, nil
	}

	// Apply appropriate hardening based on firmType (matching Java build-signature project)
	switch jobState.Data.ResignJob.FirmType {
	case 3: // FirmApk - API-based hardening service (天域加固) - matches Java firmApk
		if err := s.hardenFirmAPK(jobState.Data.DecompilePath, jobState.Data.ResignJob); err != nil {
			jobState.Status = "failed"
			jobState.Step = "harden_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("failed to harden APK (firmApk): %v", err)
		}
	case 4: // CustomFirmApk - Custom hardening scripts - matches Java customFirmApk
		if err := s.hardenCustom(jobState); err != nil {
			jobState.Status = "failed"
			jobState.Step = "harden_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("failed to harden APK (custom): %v", err)
		}
	// case 5: // LeguFirmApk - Legu hardening service - matches Java lefirmApk
	// 	if err := s.hardenLeguAPI(jobState.Data.DecompilePath, jobState.Data.ResignJob); err != nil {
	// 		jobState.Status = "failed"
	// 		jobState.Step = "harden_failed"
	// 		jobState.UpdatedAt = time.Now()
	// 		return jobState, fmt.Errorf("failed to harden APK (legu): %v", err)
	// 	}
	case 6: // WyFirmApk - Wangyi hardening service - matches Java wyFirmApk
		if err := s.hardenWangyi(jobState.Data.DecompilePath); err != nil {
			jobState.Status = "failed"
			jobState.Step = "harden_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("failed to harden APK (wangyi): %v", err)
		}
	default:
		return jobState, fmt.Errorf("unsupported firmType for hardening: %d", jobState.Data.ResignJob.FirmType)
	}

	jobState.Data.HardenedPath = jobState.Data.DecompilePath // Path updated after hardening
	jobState.Progress = 70
	jobState.UpdatedAt = time.Now()

	glog.Infof("Hardening completed for job: %s", jobState.ID)
	return jobState, nil
}

// BuildApp builds the modified app
func (s *WorkflowService) BuildApp(jobState domain.JobState) (domain.JobState, error) {
	glog.Infof("Building app for job: %s", jobState.ID)

	// Update status to building
	jobState.Status = "processing"
	jobState.Step = "building"
	jobState.Progress = 75
	jobState.UpdatedAt = time.Now()

	// Get the unique paths from the job state
	jobAppPath, exists := jobState.Data.StepData["jobAppPath"].(string)
	if !exists {
		cfg := s.getConfig()
		jobAppPath = cfg.AppPath // fallback to default
	}

	// Use hardened path if hardening was applied, otherwise use decompile path
	sourcePath := jobState.Data.DecompilePath
	if jobState.Data.HardenedPath != "" {
		sourcePath = jobState.Data.HardenedPath
		glog.Infof("Using hardened path for building: %s", sourcePath)
	}
	unzipFileName := filepath.Base(sourcePath)

	if jobState.Data.ResignJob.Platform == "android" {
		if err := s.repackAPK(jobAppPath, unzipFileName); err != nil {
			jobState.Status = "failed"
			jobState.Step = "build_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("failed to repack APK: %v", err)
		}
		jobState.Data.BuildPath = jobAppPath + "/" + unzipFileName + ".apk"
	} else {
		// The source path is the decompiled directory. The base name is the unzip folder name.
		unzipDirName := filepath.Base(sourcePath)
		if err := s.repackIPA(&jobState, unzipDirName); err != nil {
			jobState.Status = "failed"
			jobState.Step = "build_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("failed to repack IPA: %v", err)
		}
	}

	jobState.Progress = 85
	jobState.UpdatedAt = time.Now()

	glog.Infof("Build completed for job: %s", jobState.ID)
	return jobState, nil
}

// SignApp signs the built app
func (s *WorkflowService) SignApp(jobState domain.JobState) (domain.JobState, error) {
	glog.Infof("Signing app for job: %s", jobState.ID)

	// Update status to signing
	jobState.Status = "processing"
	jobState.Step = "signing"
	jobState.Progress = 90
	jobState.UpdatedAt = time.Now()

	cfg := s.getConfig()

	// Get the unique job directory path
	jobAppPath, exists := jobState.Data.StepData["jobAppPath"].(string)
	if !exists {
		glog.Infof("WARNING: jobAppPath not found in StepData for job %s, using fallback", jobState.ID)
		jobAppPath = cfg.AppPath // fallback to default
	}
	fileName := util.GetStringFileNameByUrl(jobState.Data.ResignJob.AppURL)
	resignName := fmt.Sprintf("%s_%d_%s", util.GetStringFileFirstNameByUrl(fileName), time.Now().Unix(), jobState.Data.ResignJob.Code)

	if jobState.Data.ResignJob.Platform == "android" {
		unzipFileName := filepath.Base(jobState.Data.DecompilePath)
		if err := s.resignAPK(&jobState, unzipFileName, resignName); err != nil {
			jobState.Status = "failed"
			jobState.Step = "sign_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("failed to sign APK: %v", err)
		}
		jobState.Data.SignedPath = jobAppPath + "/" + resignName + ".apk"
	} else {
		// iOS signing logic
		if err := s.zsignIPA(&jobState); err != nil {
			jobState.Status = "failed"
			jobState.Step = "sign_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("failed to sign IPA: %v", err)
		}
		jobState.Data.SignedPath = jobState.Data.BuildPath
	}

	jobState.Progress = 95
	jobState.UpdatedAt = time.Now()

	// Only clean up keystore file immediately if not in hardening workflow
	// For hardening workflows, keystore will be cleaned up after final signing
	if jobState.Data.ResignJob.FirmType == 0 {
		s.CleanupKeystoreFile(jobState)
	}

	glog.Infof("Sign completed for job: %s", jobState.ID)
	return jobState, nil
}

// VerifyApp verifies the signed app
func (s *WorkflowService) VerifyApp(jobState domain.JobState) (domain.JobState, error) {
	glog.Infof("Verifying app for job: %s", jobState.ID)

	// Update status to verifying
	jobState.Status = "processing"
	jobState.Step = "verifying"
	jobState.Progress = 92
	jobState.UpdatedAt = time.Now()

	if jobState.Data.ResignJob.Platform == "android" {
		// Use the SignedPath that was set during signing instead of regenerating resignName
		if jobState.Data.SignedPath == "" {
			jobState.Status = "failed"
			jobState.Step = "verify_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("signed APK path not found")
		}

		// Use checkResignAPK for verification (matches Java workflow)
		if err := s.checkResignAPKInternal(jobState.Data.SignedPath); err != nil {
			jobState.Status = "failed"
			jobState.Step = "verify_failed"
			jobState.UpdatedAt = time.Now()
			return jobState, fmt.Errorf("failed to verify APK with checkresign: %v", err)
		}
	}

	jobState.Data.VerifiedPath = jobState.Data.SignedPath
	jobState.Progress = 95
	jobState.UpdatedAt = time.Now()

	glog.Infof("Verify completed for job: %s", jobState.ID)
	return jobState, nil
}

// CompleteJob completes the job and sends callback
func (s *WorkflowService) CompleteJob(jobState domain.JobState) error {
	glog.Infof("Completing job: %s", jobState.ID)

	// Update status to completing
	jobState.Status = "processing"
	jobState.Step = "completing"
	jobState.Progress = 98
	jobState.UpdatedAt = time.Now()

	// Create result
	result := domain.ResignResult{
		ResignTaskID:   jobState.ID,
		Status:         true,
		Message:        "重签成功",
		Size:           s.getFileSize(jobState.Data.VerifiedPath),
		PathOfDownload: "/" + jobState.Data.UploadURL,
		CompletedAt:    time.Now(),
		Profile:        jobState.Data.ResignJob.Profile,
		Unique:         jobState.Data.ResignJob.Unique,
		IsResource:     jobState.Data.ResignJob.Type == "resource",
	}

	// Send result using callback (replaces direct Kafka call)
	resultData, err := json.Marshal(result)
	if err != nil {
		glog.Errorf("Failed to marshal result for job %s: %v", jobState.ID, err)
		// Update status to failed
		jobState.Status = "failed"
		jobState.Step = "complete_failed"
		jobState.UpdatedAt = time.Now()
		return fmt.Errorf("failed to marshal result: %v", err)
	}

	if s.sendResultCallback != nil {
		s.sendResultCallback(resultData, "resign-results", jobState.ID)
	}

	// Update final status to completed
	jobState.Status = "completed"
	jobState.Step = "completed"
	jobState.Progress = 100
	jobState.UpdatedAt = time.Now()

	// Cleanup temporary files
	s.cleanupFiles(jobState)

	glog.Infof("Job completed: %s", jobState.ID)
	return nil
}

// Helper methods (implementations from resign_service.go)
// downloadFile downloads file from URL (aligns with Java DownloadUploadUtils.downLoadFromUrl method)
func (s *WorkflowService) downloadFile(url, fileName, path string) error {
	fullPath := filepath.Join(path, fileName)
	glog.Infof("Downloading file: %s -> %s", url, fullPath)

	// Create the directory if it doesn't exist
	if err := os.MkdirAll(path, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %v", path, err)
	}

	// Handle local files
	if strings.HasPrefix(url, "file://") {
		sourcePath := strings.TrimPrefix(url, "file://")
		sourceFile, err := os.Open(sourcePath)
		if err != nil {
			return fmt.Errorf("failed to open local file %s: %v", sourcePath, err)
		}
		defer sourceFile.Close()

		destFile, err := os.Create(fullPath)
		if err != nil {
			return fmt.Errorf("failed to create destination file %s: %v", fullPath, err)
		}
		defer destFile.Close()

		_, err = io.Copy(destFile, sourceFile)
		if err != nil {
			return fmt.Errorf("failed to copy local file: %v", err)
		}
	} else {
		// Download the file
		resp, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("failed to download file from %s: %v", url, err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("failed to download file: HTTP %d", resp.StatusCode)
		}

		// Create the file
		out, err := os.Create(fullPath)
		if err != nil {
			return fmt.Errorf("failed to create file %s: %v", fullPath, err)
		}
		defer out.Close()

		// Copy the content
		_, err = io.Copy(out, resp.Body)
		if err != nil {
			return fmt.Errorf("failed to save file %s: %v", fullPath, err)
		}
	}

	glog.Infof("Successfully downloaded: %s", fullPath)
	return nil
}

func (s *WorkflowService) decompileAPK(workDir, fileName, unzipFileName string) error {
	glog.Infof("Decompiling APK: %s -> %s", fileName, unzipFileName)

	// Acquire semaphore to limit concurrent decompilation processes
	ctx := context.Background()
	if err := s.decompileSemaphore.Acquire(ctx, 1); err != nil {
		return fmt.Errorf("failed to acquire decompilation semaphore: %v", err)
	}
	defer s.decompileSemaphore.Release(1)

	projectRoot, err := util.FindProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to find project root: %v", err)
	}
	scriptPath := filepath.Join(projectRoot, "scripts", "decompile.sh")
	apkPath := filepath.Join(workDir, fileName)
	outputDir := workDir + "/" + unzipFileName
	logPath := filepath.Join(projectRoot, "logs", "channel-resign-service.log") // Log path (script will add date and .log)

	// Make logPath absolute
	if !filepath.IsAbs(logPath) {
		var err error
		logPath, err = filepath.Abs(logPath)
		if err != nil {
			return fmt.Errorf("failed to get absolute log path: %v", err)
		}
	}

	cmd := exec.Command(scriptPath, workDir, apkPath, outputDir, logPath)

	// Set the working directory to project root to ensure scripts can find resources
	// Get current executable path and derive project root
	if projectRoot := config.GetConfig().App.Paths.ProjectPath; projectRoot != "" && projectRoot != "/app" {
		// Use configured project path if available and not the default container path
		cmd.Dir = projectRoot
	} else {
		// Fallback: get current working directory (should be project root when running locally)
		if wd, err := os.Getwd(); err == nil {
			cmd.Dir = wd
		}
	}

	// Preserve the environment including PATH
	cmd.Env = os.Environ()
	// apkPath := filepath.Join(workDir, fileName)
	// outputDir := filepath.Join(workDir, unzipFileName)

	// cmd := exec.Command(scriptPath, apkPath, outputDir)
	// cmd.Dir = projectRoot

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		glog.Errorf("Decompile script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		glog.Errorf("Stdout: %s", out.String())

		// Check for specific error types in the output
		stderrOutput := stderr.String()
		stdoutOutput := out.String()
		combinedOutput := stderrOutput + stdoutOutput

		if strings.Contains(combinedOutput, "Insufficient disk space") ||
			strings.Contains(combinedOutput, "No space left on device") {
			return fmt.Errorf("APK decompilation failed: insufficient disk space. Please free up disk space and try again")
		}

		return fmt.Errorf("decompile script failed: %v\n%s", err, stderr.String())
	}

	glog.Infof("APK decompilation completed successfully")
	return nil
}

// unzipIPA unzips iOS app (aligns with Java unzipIos method)
func (s *WorkflowService) unzipIPA(jobState *domain.JobState, unzipSubDir string) error {
	fileName, exists := jobState.Data.StepData["fileName"].(string)
	if !exists {
		return fmt.Errorf("fileName not found in StepData for job %s", jobState.ID)
	}
	glog.Infof("Unzipping IPA: %s to %s", fileName, unzipSubDir)

	projectRoot, err := util.FindProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to find project root: %v", err)
	}
	scriptPath := filepath.Join(projectRoot, "scripts", "iosunzip.sh")

	// Get the unique job directory path where the IPA was downloaded
	jobAppPath, exists := jobState.Data.StepData["jobAppPath"].(string)
	if !exists {
		return fmt.Errorf("jobAppPath not found in StepData for job %s", jobState.ID)
	}

	ipaName := fileName + util.SuffixIOS
	zipName := fileName + util.SuffixZip

	cmd := exec.Command(scriptPath, jobAppPath, ipaName, zipName, fileName, "")

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err = cmd.Run()
	if err != nil {
		glog.Errorf("iOS unzip script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		glog.Errorf("Stdout: %s", out.String())
		return fmt.Errorf("iOS unzip script failed: %v\n%s", err, stderr.String())
	}
	jobState.Data.DecompilePath = jobState.Data.DownloadPath
	glog.Infof("iOS IPA unzip completed successfully")
	return nil
}

func (s *WorkflowService) modifyAPK(decompilePath string, job domain.ResignJob, unused string) error {
	glog.Infof("Modifying APK: %s, channel_code=%s, packageName=%s", decompilePath, job.Code, job.PackageName)
	projectRoot, err := util.FindProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to find project root: %v", err)
	}
	scriptPath := filepath.Join(projectRoot, "scripts", "modify.sh")

	// Handle package name modification based on workflow type
	packageName := ""
	if job.AllowPackageNameChange && job.PackageName != "" {
		packageName = job.PackageName
		glog.Infof("Package name change allowed for replace-and-resign workflow: %s", job.PackageName)
	} else if job.PackageName != "" {
		glog.Infof("Package name change requested (%s) but not allowed for this workflow type (AllowPackageNameChange=%t)",
			job.PackageName, job.AllowPackageNameChange)
	}

	versionCode := job.VersionCode
	versionName := job.VersionName
	channelCode := job.Code
	projectName := job.ProjectName

	// Log the decision
	if job.PackageName != "" && !job.AllowPackageNameChange {
		glog.Infof("Package name change blocked to prevent blank screen issues for non-replace-and-resign workflows")
	}

	// If any parameter is empty, pass empty string which the script will handle
	if versionCode == "" {
		versionCode = ""
	}
	if versionName == "" {
		versionName = ""
	}
	if projectName == "" {
		projectName = ""
	}

	cmd := exec.Command(scriptPath, decompilePath, packageName, versionCode, versionName, channelCode, projectName)

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		glog.Errorf("Modify script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		glog.Errorf("Stdout: %s", out.String())
		return fmt.Errorf("modify script failed: %v\n%s", err, stderr.String())
	}

	glog.Infof("APK modification completed successfully")
	return nil
}

// modifyIOSMetadata modifies iOS app metadata (aligns with Java modifyIosMetaDataPlist method)
func (s *WorkflowService) modifyIOSMetadata(job domain.ResignJob, unzipFileName string) error {
	glog.Infof("Modifying iOS metadata: %s, channel_code=%s", unzipFileName, job.Code)

	// The decompile path is the job-specific directory containing the unzipped contents.
	decompilePath := unzipFileName
	payloadPath := filepath.Join(decompilePath, "Payload")
	appBundleName, err := util.FindAppBundlePath(payloadPath)
	if err != nil {
		return fmt.Errorf("failed to find app bundle: %v", err)
	}

	// Modify MetaData.plist if it exists
	metaDataPath := filepath.Join(payloadPath, appBundleName, "MetaData.plist")
	if _, err := os.Stat(metaDataPath); err == nil {
		if err := util.ModifyMetaDataPlist(metaDataPath, job.Code); err != nil {
			return fmt.Errorf("failed to modify MetaData.plist: %v", err)
		}
		glog.Infof("Modified MetaData.plist: %s", metaDataPath)
	} else {
		glog.Infof("MetaData.plist not found, skipping: %s", metaDataPath)
	}

	// Modify Info.plist if needed (for replace and resign flow)
	if job.AppKey != "" {
		infoPlistPath := filepath.Join(payloadPath, appBundleName, "Info.plist")
		if _, err := os.Stat(infoPlistPath); err == nil {
			version := job.VersionName
			if version == "" {
				version = "1.0"
			}
			buildVersion := strings.ReplaceAll(version, ".", "")
			projectName := job.ProjectName
			if projectName == "" {
				projectName = "ResignedApp"
			}

			if err := util.ModifyInfoPlist(infoPlistPath, job.AppKey, version, buildVersion, projectName); err != nil {
				return fmt.Errorf("failed to modify Info.plist: %v", err)
			}
			glog.Infof("Modified Info.plist: %s", infoPlistPath)
		}
	}

	return nil
}

// replaceIOSResources replaces iOS app resources
// replaceIOSResources replaces iOS app resources (aligns with Java resource replacement logic)
func (s *WorkflowService) replaceIOSResources(job domain.ResignJob, unzipDir string) error {
	glog.Infof("Replacing iOS resources: %s, resource_url=%s", unzipDir, job.ResourceURL)

	if job.ResourceURL == "" {
		glog.Infof("No resource URL provided, skipping resource replacement")
		return nil
	}

	// Validate resource URL accessibility before downloading
	if err := s.validateResourceURL(job.ResourceURL); err != nil {
		glog.Warnf("Resource URL validation failed, skipping resource replacement: %v", err)
		return nil // Skip resource replacement instead of failing the entire process
	}

	cfg := s.getConfig()

	// Download resource file
	resourceFileName := util.GetStringFileNameByUrl(job.ResourceURL)
	resourcePath := filepath.Join(cfg.AppPath, resourceFileName)

	if err := s.downloadFile(job.ResourceURL, resourceFileName, cfg.AppPath); err != nil {
		glog.Warnf("Failed to download resource file, skipping resource replacement: %v", err)
		return nil // Skip resource replacement instead of failing the entire process
	}

	// Get the app bundle path
	// The unzipDir is already the unzipped directory
	payloadPath := filepath.Join(unzipDir, "Payload")
	appBundleName, err := util.FindAppBundlePath(payloadPath)
	if err != nil {
		return fmt.Errorf("failed to find app bundle: %v", err)
	}

	appBundlePath := filepath.Join(payloadPath, appBundleName)

	// Extract resource file if it's a zip
	if strings.HasSuffix(resourceFileName, ".zip") {
		resourceExtractDir := filepath.Join(cfg.AppPath, "resources")
		os.MkdirAll(resourceExtractDir, 0755)

		cmd := exec.Command("unzip", "-o", resourcePath, "-d", resourceExtractDir)
		output, err := cmd.CombinedOutput()
		if err != nil {
			glog.Errorf("Failed to extract resource file: %v, output: %s", err, string(output))
			return fmt.Errorf("failed to extract resource file: %v, output: %s", err, string(output))
		}

		// Check if resources directory has any files
		entries, err := os.ReadDir(resourceExtractDir)
		if err != nil {
			glog.Errorf("Failed to read resources directory: %v", err)
			return fmt.Errorf("failed to read resources directory: %v", err)
		}

		if len(entries) == 0 {
			glog.Warnf("Resources directory is empty after extraction, skipping copy")
			return nil
		}

		// Copy extracted resources to app bundle using rsync for better reliability
		// First try rsync, fallback to cp if not available
		var copyCmd *exec.Cmd
		if _, err := exec.LookPath("rsync"); err == nil {
			// Use rsync for better handling of empty directories and file attributes
			copyCmd = exec.Command("rsync", "-av", "--remove-source-files", resourceExtractDir+"/", appBundlePath+"/")
		} else {
			// Fallback to cp with proper handling
			copyCmd = exec.Command("sh", "-c", fmt.Sprintf("cp -r %s/* %s/ 2>/dev/null || true", resourceExtractDir, appBundlePath))
		}

		output, err = copyCmd.CombinedOutput()
		if err != nil {
			glog.Errorf("Failed to copy resources to app bundle: %v, output: %s", err, string(output))
			return fmt.Errorf("failed to copy resources: %v, output: %s", err, string(output))
		}

		glog.Infof("Resources copied successfully, count: %d, output: %s", len(entries), string(output))
	} else {
		// Single file resource, copy directly
		cmd := exec.Command("cp", resourcePath, appBundlePath)
		output, err := cmd.CombinedOutput()
		if err != nil {
			glog.Errorf("Failed to copy resource file: %v, output: %s", err, string(output))
			return fmt.Errorf("failed to copy resource file: %v, output: %s", err, string(output))
		}
	}

	glog.Infof("iOS resources replaced successfully: %s", appBundlePath)
	return nil
}

// validateResourceURL checks if the resource URL is accessible
func (s *WorkflowService) validateResourceURL(url string) error {
	// Handle file:// URLs differently
	if strings.HasPrefix(url, "file://") {
		// For local file URLs, check if the file exists
		filePath := strings.TrimPrefix(url, "file://")
		if _, err := os.Stat(filePath); err != nil {
			return fmt.Errorf("local file not accessible: %v", err)
		}
		return nil
	}

	// Use curl with HEAD request to check if remote URL is accessible
	cmd := exec.Command("curl", "-I", "--connect-timeout", "10", "--max-time", "30", url)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("resource URL validation failed: %v, output: %s", err, string(output))
	}

	// Check if response contains HTTP 200 or 206 status
	outputStr := string(output)
	if !strings.Contains(outputStr, "HTTP/1.1 200") && !strings.Contains(outputStr, "HTTP/2 200") &&
		!strings.Contains(outputStr, "HTTP/1.1 206") && !strings.Contains(outputStr, "HTTP/2 206") {
		return fmt.Errorf("resource URL returned non-success status")
	}

	return nil
}

func (s *WorkflowService) repackAPK(workDir, unzipFileName string) error {
	glog.Infof("Repacking APK: %s", unzipFileName)

	// Use semaphore to limit concurrent repack operations (same as decompile)
	ctx := context.Background()
	if err := s.decompileSemaphore.Acquire(ctx, 1); err != nil {
		return fmt.Errorf("failed to acquire semaphore for repack: %v", err)
	}
	defer s.decompileSemaphore.Release(1)

	projectRoot, err := util.FindProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to find project root: %v", err)
	}
	scriptPath := filepath.Join(projectRoot, "scripts", "repack.sh")
	sourceDir := workDir + "/" + unzipFileName
	outputApk := sourceDir + ".apk"

	cmd := exec.Command(scriptPath, workDir, sourceDir, outputApk)

	// Set the working directory to project root to ensure scripts can find resources
	cmd.Dir = projectRoot

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		glog.Errorf("Repack script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		glog.Errorf("Stdout: %s", out.String())
		return fmt.Errorf("repack script failed: %v\n%s", err, stderr.String())
	}

	glog.Infof("APK repack completed successfully")
	return nil
}

// repackIPA repacks iOS app (aligns with Java zipIos method)
func (s *WorkflowService) repackIPA(jobState *domain.JobState, sourceDirName string) error {
	fileName, exists := jobState.Data.StepData["fileName"].(string)
	if !exists {
		return fmt.Errorf("fileName not found in StepData for job %s", jobState.ID)
	}
	glog.Infof("Repacking IPA: %s from %s", fileName, sourceDirName)

	projectRoot, err := util.FindProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to find project root: %v", err)
	}
	scriptPath := filepath.Join(projectRoot, "scripts", "ioszip.sh")

	// Get the unique job directory path
	jobAppPath, exists := jobState.Data.StepData["jobAppPath"].(string)
	if !exists {
		return fmt.Errorf("jobAppPath not found in StepData for job %s", jobState.ID)
	}

	ipaName := fileName + util.SuffixIOS
	zipName := fileName + util.SuffixZip

	// The script will cd into jobAppPath, then into the sourceDirName
	cmd := exec.Command(scriptPath, jobAppPath, ipaName, zipName, fileName, "")

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err = cmd.Run()
	if err != nil {
		glog.Errorf("iOS zip script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		glog.Errorf("Stdout: %s", out.String())
		return fmt.Errorf("iOS zip script failed: %v\n%s", err, stderr.String())
	}
	// The repacked IPA will be in the job's app path.
	jobState.Data.BuildPath = filepath.Join(jobAppPath, fileName)
	jobState.Data.SignedPath = filepath.Join(jobAppPath, fileName, ipaName)
	glog.Infof("iOS IPA repack completed successfully")
	return nil
}

func (s *WorkflowService) resignAPK(jobState *domain.JobState, unzipFileName, resignName string) error {
	glog.Infof("Signing APK: %s -> %s", unzipFileName, resignName)
	cfg := s.getConfig()
	resignJob := jobState.Data.ResignJob

	// Get the unique paths from the job state
	jobAppPath, appExists := jobState.Data.StepData["jobAppPath"].(string)
	jobSignPath, signExists := jobState.Data.StepData["jobSignPath"].(string)

	if !appExists {
		jobAppPath = cfg.AppPath // fallback to default
	}
	if !signExists {
		jobSignPath = cfg.SignPath // fallback to default
	}

	projectRoot, err := util.FindProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to find project root: %v", err)
	}
	scriptPath := filepath.Join(projectRoot, "scripts", "rebuild.sh")

	// Use the actual downloaded keystore file path from jobState
	keystorePath := filepath.Join(jobSignPath, jobState.Data.SignFile)
	inputApk := jobAppPath + "/" + unzipFileName + ".apk"
	outputApk := jobAppPath + "/" + resignName + ".apk"

	// Check if keystore file exists before proceeding
	if _, err := os.Stat(keystorePath); os.IsNotExist(err) {
		return fmt.Errorf("keystore file not found: %s", keystorePath)
	}

	cmd := exec.Command(scriptPath, jobAppPath, keystorePath, resignJob.Alias, resignJob.SignPassword, resignJob.AliasPassword, outputApk, inputApk, resignJob.MinSDKVersion)

	// Set the working directory to project root to ensure scripts can find resources
	cmd.Dir = projectRoot

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		glog.Errorf("Resign script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		return fmt.Errorf("resign script failed: %v\n%s", err, stderr.String())
	}

	glog.Infof("APK signing completed successfully")
	return nil
}

// Legacy resignAPK function for backward compatibility with android_signing_service.go
func (s *WorkflowService) resignAPKLegacy(workDir string, job domain.ResignJob, unzipFileName, resignName string) error {
	// Create a temporary JobState for the new function with proper paths
	jobState := &domain.JobState{
		Data: domain.JobData{
			ResignJob: job, // This embeds all ResignJob fields including SignFile
			StepData: map[string]interface{}{
				"jobAppPath":  workDir,
				"jobSignPath": workDir,
			},
			SignFile: "cert.keystore", // The keystore file name used in replace-and-resign
		},
	}

	return s.resignAPK(jobState, unzipFileName, resignName)
}

func (s *WorkflowService) verifyAPK(apkPath string, minSDKVersion string) error {
	glog.Infof("Verifying APK: %s", apkPath)
	projectRoot, err := util.FindProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to find project root: %v", err)
	}
	scriptPath := filepath.Join(projectRoot, "scripts", "checkresign.sh")

	// Prepare parameters matching Java checkResignApk method
	buildToolPath := projectRoot                                                // Working directory
	outputDir := filepath.Join(filepath.Dir(apkPath), "verify_output")          // Output directory for verification
	logPath := filepath.Join(projectRoot, "logs", "channel-resign-service.log") // Log path (script will add date and .log)

	// Make logPath absolute
	if !filepath.IsAbs(logPath) {
		var err error
		logPath, err = filepath.Abs(logPath)
		if err != nil {
			return fmt.Errorf("failed to get absolute log path: %v", err)
		}
	}

	// Ensure log directory exists
	logDir := filepath.Dir(logPath)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %v", err)
	}

	// Parameters: $1=buildtoolpath $2=apkPath $3=outputDir $4=logPath
	cmd := exec.Command(scriptPath, buildToolPath, apkPath, outputDir, logPath)

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		glog.Errorf("Verify script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		return fmt.Errorf("verify script failed: %v\n%s", err, stderr.String())
	}

	glog.Infof("Verify script output: %s", s.cleanScriptOutput(out.String()))
	return nil
}

// CheckResignAPK calls the checkresign.sh script to verify APK signing (matches Java checkResignApk method)
// Parameters: buildtoolpath, apkPath, logPath (same as Java MultiChannelBuildTool.checkResignApk)
func (s *AndroidSigningService) CheckResignAPK(buildtoolpath, apkPath, logPath string) error {
	if buildtoolpath == "" || apkPath == "" || logPath == "" {
		return fmt.Errorf("all parameters are required for checkresign.sh")
	}

	// Path to checkresign.sh script
	scriptPath := filepath.Join(buildtoolpath, "scripts", "checkresign.sh")

	// Check if script exists
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		return fmt.Errorf("checkresign.sh script not found at %s", scriptPath)
	}

	// Ensure log directory exists
	logDir := filepath.Dir(logPath)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory %s: %v", logDir, err)
	}

	// Prepare command - matches Java: envcomd + projectpath + "checkresign.sh " + buildtoolpath + " " + apkPath + " " + logpath
	cmd := exec.Command("/bin/sh", scriptPath, buildtoolpath, apkPath, logPath)
	cmd.Dir = buildtoolpath

	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	glog.Infof("Running checkresign.sh with parameters (matching Java checkResignApk):")
	glog.Infof("  buildtoolpath: %s", buildtoolpath)
	glog.Infof("  apkPath: %s", apkPath)
	glog.Infof("  logPath: %s", logPath)

	if err := cmd.Run(); err != nil {
		glog.Errorf("Checkresign script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		return fmt.Errorf("checkresign script failed: %v\n%s", err, stderr.String())
	}

	glog.Infof("Checkresign script output: %s", s.workflowSvc.cleanScriptOutput(out.String()))
	return nil
}

// CheckResignAPKWorkflow is a workflow method that calls checkresign.sh for APK verification
func (s *WorkflowService) CheckResignAPKWorkflow(apkPath string) error {
	glog.Infof("Check-resigning APK: %s", apkPath)

	projectRoot, err := util.FindProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to find project root: %v", err)
	}

	// Prepare parameters matching Java checkResignApk method exactly
	buildToolPath := projectRoot                                                // Working directory
	logPath := filepath.Join(projectRoot, "logs", "channel-resign-service.log") // Log path (script will add date and .log)

	// Make logPath absolute
	if !filepath.IsAbs(logPath) {
		var err error
		logPath, err = filepath.Abs(logPath)
		if err != nil {
			return fmt.Errorf("failed to get absolute log path: %v", err)
		}
	}

	// Ensure log directory exists
	logDir := filepath.Dir(logPath)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %v", err)
	}

	// Create an AndroidSigningService instance to call CheckResignAPK
	androidService := &AndroidSigningService{}

	// Call the CheckResignAPK function (matches Java: buildtoolpath, apkPath, logPath)
	if err := androidService.CheckResignAPK(buildToolPath, apkPath, logPath); err != nil {
		return fmt.Errorf("checkresign verification failed: %v", err)
	}

	glog.Infof("Check-resign verification completed successfully for: %s", apkPath)
	return nil
}

// checkResignAPKInternal is an internal method used by the workflow for APK verification
// This matches the Java implementation where checkResignApk is called before S3 upload
func (s *WorkflowService) checkResignAPKInternal(apkPath string) error {
	projectRoot, err := util.FindProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to find project root: %v", err)
	}

	// Prepare parameters matching Java checkResignApk method exactly
	buildToolPath := projectRoot                                                // Working directory
	logPath := filepath.Join(projectRoot, "logs", "channel-resign-service.log") // Log path (script will add date and .log)

	// Make logPath absolute
	if !filepath.IsAbs(logPath) {
		var err error
		logPath, err = filepath.Abs(logPath)
		if err != nil {
			return fmt.Errorf("failed to get absolute log path: %v", err)
		}
	}

	// Ensure log directory exists
	logDir := filepath.Dir(logPath)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %v", err)
	}

	// Create an AndroidSigningService instance to call CheckResignAPK
	androidService := &AndroidSigningService{}

	// Call the CheckResignAPK function (matches Java: buildtoolpath, apkPath, logPath)
	if err := androidService.CheckResignAPK(buildToolPath, apkPath, logPath); err != nil {
		return fmt.Errorf("checkresign verification failed: %v", err)
	}

	glog.Infof("Internal checkresign verification completed for: %s", apkPath)
	return nil
}

// checkresign.sh is now integrated into the signing workflow:
//
// AUTOMATIC INTEGRATION (matches Java project):
// - Called automatically in VerifyApp() step of signing workflow
// - Happens after signing, before S3 upload (same as Java)
// - No separate API calls needed
//
// MANUAL TESTING OPTIONS:
// 1. Direct service call (for testing):
//    androidService := &AndroidSigningService{}
//    err := androidService.CheckResignAPK("/buildtools", "/app.apk", "/logs")
//
// 2. Workflow method (for testing):
//    err := workflowService.CheckResignAPKWorkflow("/path/to/app.apk")

// zsignIPA signs the IPA file using zsign tool
// zsignIPA signs iOS app using zsign tool (aligns with Java zsign method)
func (s *WorkflowService) zsignIPA(jobState *domain.JobState) error {
	job := jobState.Data.ResignJob
	fileName := util.GetStringFileNameByUrl(job.AppURL)
	glog.Infof("Signing IPA with zsign: %s", fileName)

	projectRoot, err := util.FindProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to find project root: %v", err)
	}
	scriptPath := filepath.Join(projectRoot, "scripts", "zsign.sh")

	// Get unique job paths
	jobSignPath, signExists := jobState.Data.StepData["jobSignPath"].(string)
	if !signExists {
		return fmt.Errorf("jobSignPath not found in StepData for job %s", jobState.ID)
	}

	// Get certificate file names
	p12FileName := util.GetStringFileNameByUrl(job.SignURL)
	mobileProvisionFileName := util.GetStringFileNameByUrl(job.DesURL)

	// Download files to the correct job-specific directories
	if job.SignURL != "" {
		if err := s.downloadFile(job.SignURL, p12FileName, jobSignPath); err != nil {
			return fmt.Errorf("failed to download p12 certificate: %v", err)
		}
	}
	if job.DesURL != "" {
		if err := s.downloadFile(job.DesURL, mobileProvisionFileName, jobSignPath); err != nil {
			return fmt.Errorf("failed to download distribution certificate: %v", err)
		}
	}

	// Construct full paths for the script
	p12FilePath := filepath.Join(jobSignPath, p12FileName)
	mobileProvisionFilePath := filepath.Join(jobSignPath, mobileProvisionFileName)
	inputIpaPath := jobState.Data.BuildPath // Use the repacked IPA path
	outputIpaPath := strings.Replace(inputIpaPath, ".ipa", "_signed.ipa", 1)

	// Execute zsign script
	cmd := exec.Command(scriptPath, p12FilePath, job.SignPassword, mobileProvisionFilePath, inputIpaPath, outputIpaPath)

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	cmd.Dir = projectRoot // zsign tool might be relative to project root
	err = cmd.Run()
	if err != nil {
		glog.Errorf("ZSign script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		glog.Errorf("Stdout: %s", out.String())
		return fmt.Errorf("zsign script failed: %v\n%s", err, stderr.String())
	}

	// Update job state with the new signed path
	jobState.Data.SignedPath = outputIpaPath
	glog.Infof("ZSign script output: %s", s.cleanScriptOutput(out.String()))
	return nil
}

// func (s *WorkflowService) uploadToS3(localPath, s3Path string, job domain.ResignJob) error {
// 	glog.Infof("Uploading to S3: %s -> %s", localPath, s3Path)
// 	return nil
// }

func (s *WorkflowService) getFileSize(fileName string) string {
	return "1MB"
}

// cleanupFiles cleans up temporary files (aligns with Java cleanup logic)
func (s *WorkflowService) cleanupFiles(jobState domain.JobState) {
	glog.Infof("Cleaning up files for job: %s", jobState.ID)

	cfg := s.getConfig()

	// Check if cleanup is enabled (default: true for development)
	cleanupEnabled := true
	if cleanupEnabledEnv := os.Getenv("CLEANUP_ENABLED"); cleanupEnabledEnv == "false" {
		cleanupEnabled = false
		glog.Infof("Cleanup disabled by environment variable for job: %s", jobState.ID)
		return
	}

	if !cleanupEnabled {
		glog.Infof("Cleanup skipped for job: %s", jobState.ID)
		return
	}

	// List of files and directories to clean up
	filesToCleanup := []string{}

	// Add original downloaded APK
	if jobState.Data.DownloadPath != "" {
		filesToCleanup = append(filesToCleanup, jobState.Data.DownloadPath)
		glog.Infof("Scheduled for cleanup: downloaded APK - %s", jobState.Data.DownloadPath)
	}

	// Add decompiled directory (entire job folder)
	if jobState.Data.DecompilePath != "" {
		filesToCleanup = append(filesToCleanup, jobState.Data.DecompilePath)
		glog.Infof("Scheduled for cleanup: decompiled directory - %s", jobState.Data.DecompilePath)
	}

	// Add built APK (intermediate file)
	if jobState.Data.BuildPath != "" {
		filesToCleanup = append(filesToCleanup, jobState.Data.BuildPath)
		glog.Infof("Scheduled for cleanup: built APK - %s", jobState.Data.BuildPath)
	}

	// Always clean up keystore file (downloaded temporarily)
	if jobState.Data.SignFile != "" {
		// Use unique job directory path for keystore cleanup
		if jobSignPath, exists := jobState.Data.StepData["jobSignPath"].(string); exists {
			keystorePath := filepath.Join(jobSignPath, jobState.Data.SignFile)
			filesToCleanup = append(filesToCleanup, keystorePath)
			glog.Infof("Scheduled for cleanup: keystore file - %s", keystorePath)
		} else {
			// Fallback to default path
			keystorePath := filepath.Join(cfg.SignPath, jobState.Data.SignFile)
			filesToCleanup = append(filesToCleanup, keystorePath)
			glog.Infof("Scheduled for cleanup: keystore file (fallback) - %s", keystorePath)
		}
	}

	// Handle signed APK cleanup based on upload success
	if jobState.Data.SignedPath != "" {
		shouldCleanSignedAPK := false

		// Check if S3 upload was successful
		if jobState.Data.UploadURL != "" && !strings.HasPrefix(jobState.Data.UploadURL, "file://") {
			// S3 upload was successful, clean up the signed APK
			shouldCleanSignedAPK = true
			glog.Infof("S3 upload successful, scheduling signed APK for cleanup: %s", jobState.Data.SignedPath)
		} else if jobState.Data.UploadURL != "" && strings.HasPrefix(jobState.Data.UploadURL, "file://") {
			// Local development mode, check environment variable
			if keepSignedEnv := os.Getenv("KEEP_SIGNED_APK"); keepSignedEnv == "false" {
				shouldCleanSignedAPK = true
				glog.Infof("Local development mode with KEEP_SIGNED_APK=false, scheduling signed APK for cleanup: %s", jobState.Data.SignedPath)
			} else {
				glog.Infof("Local development mode, keeping signed APK: %s", jobState.Data.SignedPath)
			}
		} else {
			// Upload failed or no upload URL, keep the signed APK as backup
			glog.Infof("S3 upload failed or not attempted, keeping signed APK as backup: %s", jobState.Data.SignedPath)
		}

		if shouldCleanSignedAPK {
			filesToCleanup = append(filesToCleanup, jobState.Data.SignedPath)
			glog.Infof("Scheduled for cleanup: signed APK - %s", jobState.Data.SignedPath)

			// Also clean up the corresponding .idsig file (APK signature file)
			idsigPath := jobState.Data.SignedPath + ".idsig"
			filesToCleanup = append(filesToCleanup, idsigPath)
			glog.Infof("Scheduled for cleanup: APK signature file - %s", idsigPath)
		} else {
			// Even if we keep the APK, we should clean up the .idsig file since it's regenerated each time
			idsigPath := jobState.Data.SignedPath + ".idsig"
			filesToCleanup = append(filesToCleanup, idsigPath)
			glog.Infof("Scheduled for cleanup: APK signature file (keeping APK) - %s", idsigPath)
		}
	}

	// Check for cleanup delay (useful for production debugging)
	cleanupDelay := os.Getenv("CLEANUP_DELAY_SECONDS")
	if cleanupDelay != "" {
		if delay, err := time.ParseDuration(cleanupDelay + "s"); err == nil && delay > 0 {
			glog.Infof("Delaying cleanup for %v for job: %s", delay, jobState.ID)
			time.Sleep(delay)
		}
	}

	// Perform cleanup
	cleanupCount := 0
	for _, filePath := range filesToCleanup {
		if filePath == "" {
			continue
		}

		// Check if it's a file or directory
		info, err := os.Stat(filePath)
		if err != nil {
			if !os.IsNotExist(err) {
				glog.Warnf("Failed to stat file for cleanup: %s, error: %v", filePath, err)
			}
			continue
		}

		if info.IsDir() {
			// Remove directory and all contents
			err = os.RemoveAll(filePath)
			if err != nil {
				glog.Errorf("Failed to remove directory: %s, error: %v", filePath, err)
			} else {
				glog.Infof("Successfully removed directory: %s", filePath)
				cleanupCount++
			}
		} else {
			// Remove file
			err = os.Remove(filePath)
			if err != nil {
				glog.Errorf("Failed to remove file: %s, error: %v", filePath, err)
			} else {
				glog.Infof("Successfully removed file: %s", filePath)
				cleanupCount++
			}
		}
	}

	glog.Infof("Cleanup completed for job %s: removed %d items", jobState.ID, cleanupCount)

	// Clean up the job directories themselves
	s.cleanupJobDirectories(jobState)

	// Optional: Clean up old APK files to prevent disk space issues
	s.cleanupOldAPKFiles()
}

// RedownloadKeystoreFile re-downloads the keystore file for additional signing operations
func (s *WorkflowService) RedownloadKeystoreFile(jobState domain.JobState) error {
	if jobState.Data.ResignJob.SignURL == "" {
		return fmt.Errorf("no keystore URL specified")
	}

	// Get the unique job directory path
	jobSignPath, exists := jobState.Data.StepData["jobSignPath"].(string)
	if !exists {
		cfg := s.getConfig()
		jobSignPath = cfg.SignPath // fallback to default
	}

	// Download keystore file again
	signFileName := util.GetStringFileNameByUrl(jobState.Data.ResignJob.SignURL)
	if err := s.downloadFile(jobState.Data.ResignJob.SignURL, signFileName, jobSignPath); err != nil {
		return fmt.Errorf("failed to re-download keystore file: %v", err)
	}

	glog.Infof("Re-downloaded keystore file for final signing: %s", signFileName)
	return nil
}

// CleanupKeystoreFile immediately cleans up keystore file after signing
func (s *WorkflowService) CleanupKeystoreFile(jobState domain.JobState) {
	if jobState.Data.SignFile == "" {
		return
	}

	var keystorePath string

	// Use unique job directory path for keystore cleanup
	if jobSignPath, exists := jobState.Data.StepData["jobSignPath"].(string); exists {
		keystorePath = filepath.Join(jobSignPath, jobState.Data.SignFile)
	} else {
		// Fallback to default path
		cfg := s.getConfig()
		keystorePath = filepath.Join(cfg.SignPath, jobState.Data.SignFile)
	}

	// Remove keystore file immediately
	if _, err := os.Stat(keystorePath); err == nil {
		if err := os.Remove(keystorePath); err != nil {
			glog.Errorf("Failed to cleanup keystore file immediately: %s, error: %v", keystorePath, err)
		} else {
			glog.Infof("Immediately cleaned up keystore file: %s", keystorePath)
		}
	}
}

// cleanupJobDirectories removes the job directories after all files are cleaned up
func (s *WorkflowService) cleanupJobDirectories(jobState domain.JobState) {
	// Get the job paths from stepData
	if jobAppPath, exists := jobState.Data.StepData["jobAppPath"].(string); exists {
		if _, err := os.Stat(jobAppPath); err == nil {
			if err := os.RemoveAll(jobAppPath); err != nil {
				glog.Errorf("Failed to remove app job directory: %s, error: %v", jobAppPath, err)
			} else {
				glog.Infof("Successfully removed app job directory: %s", jobAppPath)
			}
		}
	}

	if jobSignPath, exists := jobState.Data.StepData["jobSignPath"].(string); exists {
		if _, err := os.Stat(jobSignPath); err == nil {
			if err := os.RemoveAll(jobSignPath); err != nil {
				glog.Errorf("Failed to remove sign job directory: %s, error: %v", jobSignPath, err)
			} else {
				glog.Infof("Successfully removed sign job directory: %s", jobSignPath)
			}
		}
	}
}

// UploadToS3 uploads the signed app to S3/MinIO storage
// UploadToS3 uploads file to S3 (aligns with Java OssUtils.uploadAmazonS3 method)
func (s *WorkflowService) UploadToS3(jobState domain.JobState) (domain.JobState, error) {
	glog.Infof("Uploading app to S3 for job: %s", jobState.ID)

	// Validate that we have a signed file to upload
	if jobState.Data.SignedPath == "" {
		return jobState, fmt.Errorf("no signed file path available for upload")
	}

	// Check if signed file exists
	if _, err := os.Stat(jobState.Data.SignedPath); os.IsNotExist(err) {
		return jobState, fmt.Errorf("signed file does not exist: %s", jobState.Data.SignedPath)
	}

	// Generate S3 path
	fileName := utils.GetFileNameFromURL(jobState.Data.SignedPath)
	s3Path := fmt.Sprintf("signed/%s", fileName)
	if jobState.Data.Platform == util.AndroidPlatform {
		fileName = utils.GetFileNameFromURL(jobState.Data.ResignJob.AppURL)
		resignName := fmt.Sprintf("%s_%d_%s", utils.GetFileNameWithoutExt(fileName), time.Now().Unix(), jobState.Data.ResignJob.Code)
		s3Path = fmt.Sprintf("signed/%s/%s", jobState.Data.Code, resignName+util.SuffixAndroid)
	}

	// Get bucket from job configuration
	bucket := jobState.Data.ResignJob.PrimaryBN
	if bucket == "" {
		// Fallback to configuration
		cfg := config.GetConfig()
		switch cfg.Storage.Provider {
		case "s3":
			bucket = cfg.Storage.S3.Bucket
		case "oss":
			bucket = cfg.Storage.Oss.Bucket
		}
	}

	// In development mode, if no bucket is configured, use local file path
	if bucket == "" {
		glog.Infof("No S3 bucket configured, using local file path for development")
		// Generate a local file URL for development
		localURL := fmt.Sprintf("file://%s", jobState.Data.SignedPath)

		// Update job state with local file path
		jobState.Data.UploadURL = localURL

		glog.Infof("Using local file for development: %s", localURL)
		return jobState, nil
	}

	// Open the signed file
	file, err := os.Open(jobState.Data.SignedPath)
	if err != nil {
		return jobState, fmt.Errorf("failed to open signed file %s: %v", jobState.Data.SignedPath, err)
	}
	defer file.Close()

	// Upload using storage service
	uploadURL, err := s.storageService.Upload(bucket, s3Path, file)
	if err != nil {
		return jobState, fmt.Errorf("failed to upload to storage: %v", err)
	}

	// Update job state with upload URL
	jobState.Data.UploadURL = uploadURL

	glog.Infof("Successfully uploaded file for job %s. URL: %s", jobState.ID, uploadURL)
	return jobState, nil
}

// DownloadFromS3 downloads a file from S3 storage to local path
func (s *WorkflowService) DownloadFromS3(bucket, key, localPath string) error {
	glog.Infof("Downloading from S3: %s/%s -> %s", bucket, key, localPath)

	// Create directory if it doesn't exist
	dir := filepath.Dir(localPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %v", dir, err)
	}

	// Download from S3
	reader, err := s.storageService.Download(bucket, key)
	if err != nil {
		return fmt.Errorf("failed to download from S3: %v", err)
	}
	defer reader.Close()

	// Create local file
	file, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create local file %s: %v", localPath, err)
	}
	defer file.Close()

	// Copy data
	_, err = io.Copy(file, reader)
	if err != nil {
		return fmt.Errorf("failed to save file %s: %v", localPath, err)
	}

	glog.Infof("Successfully downloaded from S3 to: %s", localPath)
	return nil
}

// UploadToOSS uploads a file to OSS (Alibaba Cloud Object Storage) storage
func (s *WorkflowService) UploadToOSS(localPath, ossPath string, job domain.ResignJob) error {
	glog.Infof("Uploading to OSS: %s -> %s", localPath, ossPath)

	// Get bucket from job configuration or use default
	bucket := job.PrimaryBN
	if bucket == "" {
		// Fallback to configuration
		cfg := config.GetConfig()
		if cfg.Storage.Provider == "oss" {
			bucket = cfg.Storage.Oss.Bucket
		}
	}

	if bucket == "" {
		return fmt.Errorf("no OSS bucket specified for upload")
	}

	// Check if local file exists
	if _, err := os.Stat(localPath); os.IsNotExist(err) {
		return fmt.Errorf("local file does not exist: %s", localPath)
	}

	// Open local file
	file, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open local file %s: %v", localPath, err)
	}
	defer file.Close()

	// Upload using storage service
	uploadURL, err := s.storageService.Upload(bucket, ossPath, file)
	if err != nil {
		return fmt.Errorf("failed to upload to OSS: %v", err)
	}

	glog.Infof("Successfully uploaded file to OSS. URL: %s", uploadURL)
	return nil
}

// DownloadFromOSS downloads a file from OSS (Alibaba Cloud Object Storage) to local path
func (s *WorkflowService) DownloadFromOSS(bucket, key, localPath string) error {
	glog.Infof("Downloading from OSS: %s/%s -> %s", bucket, key, localPath)

	// Create directory if it doesn't exist
	dir := filepath.Dir(localPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %v", dir, err)
	}

	// Download from OSS
	reader, err := s.storageService.Download(bucket, key)
	if err != nil {
		return fmt.Errorf("failed to download from OSS: %v", err)
	}
	defer reader.Close()

	// Create local file
	file, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create local file %s: %v", localPath, err)
	}
	defer file.Close()

	// Copy data
	_, err = io.Copy(file, reader)
	if err != nil {
		return fmt.Errorf("failed to save file %s: %v", localPath, err)
	}

	glog.Infof("Successfully downloaded from OSS to: %s", localPath)
	return nil
}

// cleanupOldAPKFiles removes old signed APK files to prevent disk space issues
// This function is controlled by environment variables:
// - CLEANUP_OLD_APKS: set to "true" to enable (default: false)
// - OLD_APK_RETENTION_HOURS: number of hours to keep old APKs (default: 24)
// - OLD_APK_MAX_COUNT: maximum number of old APKs to keep (default: 10)
func (s *WorkflowService) cleanupOldAPKFiles() {
	// Check if old APK cleanup is enabled
	if cleanupOldEnv := os.Getenv("CLEANUP_OLD_APKS"); cleanupOldEnv != "true" {
		return // Skip if not explicitly enabled
	}

	cfg := s.getConfig()
	appPath := cfg.AppPath

	// Get retention settings from environment variables
	retentionHours := 24 // Default: keep files for 24 hours
	if retentionEnv := os.Getenv("OLD_APK_RETENTION_HOURS"); retentionEnv != "" {
		if hours, err := strconv.Atoi(retentionEnv); err == nil && hours > 0 {
			retentionHours = hours
		}
	}

	maxCount := 10 // Default: keep maximum 10 old APKs
	if maxCountEnv := os.Getenv("OLD_APK_MAX_COUNT"); maxCountEnv != "" {
		if count, err := strconv.Atoi(maxCountEnv); err == nil && count > 0 {
			maxCount = count
		}
	}

	glog.Infof("Starting old APK cleanup: retention=%d hours, max_count=%d", retentionHours, maxCount)

	// Find old APK files
	files, err := filepath.Glob(filepath.Join(appPath, "*.apk"))
	if err != nil {
		glog.Errorf("Failed to list APK files for cleanup: %v", err)
		return
	}

	if len(files) == 0 {
		return // No APK files to clean up
	}

	// Sort files by modification time (newest first)
	sort.Slice(files, func(i, j int) bool {
		statI, errI := os.Stat(files[i])
		statJ, errJ := os.Stat(files[j])
		if errI != nil || errJ != nil {
			return false
		}
		return statI.ModTime().After(statJ.ModTime())
	})

	cutoffTime := time.Now().Add(-time.Duration(retentionHours) * time.Hour)
	cleanupCount := 0

	for i, file := range files {
		stat, err := os.Stat(file)
		if err != nil {
			continue
		}

		// Check if file should be removed based on age or count
		shouldRemove := false

		// Remove if older than retention period
		if stat.ModTime().Before(cutoffTime) {
			shouldRemove = true
		}

		// Remove if exceeds maximum count (keep newest files)
		if i >= maxCount {
			shouldRemove = true
		}

		if shouldRemove {
			err = os.Remove(file)
			if err != nil {
				glog.Errorf("Failed to remove old APK: %s, error: %v", file, err)
			} else {
				glog.Infof("Removed old APK: %s (age: %v)", filepath.Base(file), time.Since(stat.ModTime()))
				cleanupCount++
			}
		}
	}

	if cleanupCount > 0 {
		glog.Infof("Old APK cleanup completed: removed %d files", cleanupCount)
	}
}

// hardenFirmAPK applies API-based hardening using external service (firmType 3) - matches Java firmApk
func (s *WorkflowService) hardenFirmAPK(decompilePath string, job domain.ResignJob) error {
	glog.Infof("Starting harden-firmapk process for: %s", decompilePath)

	scriptPath := filepath.Join(s.getConfig().ProjectPath, "scripts", "hardenapk.sh")
	glog.Infof("Using script path: %s", scriptPath)

	// Execute API-based hardening script (天域加固)
	// In Java this calls a REST API service, but for now use the hardenapk.sh script
	cmd := exec.Command("/bin/bash", scriptPath, decompilePath)
	cmd.Dir = s.getConfig().ProjectPath

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		glog.Errorf("FirmAPK hardening script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		return fmt.Errorf("firmAPK hardening script failed: %v\n%s", err, stderr.String())
	}

	glog.Infof("harden-firmapk script output: %s", s.cleanScriptOutput(out.String()))
	glog.Infof("harden-firmapk completed for: %s", decompilePath)
	return nil
}

// hardenLeguAPI applies Legu hardening using API service (firmType 5) - matches Java lefirmApk
func (s *WorkflowService) hardenLeguAPI(decompilePath string, job domain.ResignJob) error {
	glog.Infof("Starting harden-leguapi process for: %s", decompilePath)

	scriptPath := filepath.Join(s.getConfig().ProjectPath, "scripts", "legu.sh")
	glog.Infof("Using script path: %s", scriptPath)

	// Execute Legu API hardening script (similar to Java lefirmApk)
	// Java uses MD5 hash and API calls, for now use the legu.sh script
	cmd := exec.Command("/bin/bash", scriptPath, decompilePath)
	cmd.Dir = s.getConfig().ProjectPath

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		glog.Errorf("Legu API hardening script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		return fmt.Errorf("legu API hardening script failed: %v\n%s", err, stderr.String())
	}

	glog.Infof("harden-leguapi script output: %s", s.cleanScriptOutput(out.String()))
	glog.Infof("harden-leguapi completed for: %s", decompilePath)
	return nil
}

// hardenAPK applies standard APK hardening (firmType 3) - Deprecated, use hardenFirmAPK instead
// This method kept for backward compatibility, but firmType 3 should use API-based hardening
func (s *WorkflowService) hardenAPK(decompilePath string) error {
	glog.Infof("Starting harden-apk process for: %s", decompilePath)
	glog.Warnf("Using deprecated hardenAPK method. FirmType 3 should use hardenFirmAPK for API-based hardening.")

	scriptPath := filepath.Join(s.getConfig().ProjectPath, "scripts", "hardenapk.sh")
	glog.Infof("Using script path: %s", scriptPath)

	// Execute standard APK hardening script
	cmd := exec.Command("/bin/bash", scriptPath, decompilePath)
	cmd.Dir = s.getConfig().ProjectPath

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		glog.Errorf("Standard APK hardening script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		return fmt.Errorf("standard APK hardening script failed: %v\n%s", err, stderr.String())
	}

	glog.Infof("harden-apk script output: %s", s.cleanScriptOutput(out.String()))
	glog.Infof("harden-apk completed for: %s", decompilePath)
	return nil
}

// hardenCustom applies custom hardening using customfirm.sh script (firmType 4) - matches Java customFirmApk
func (s *WorkflowService) hardenCustom(jobState domain.JobState) error {
	decompilePath := jobState.Data.DecompilePath
	resignJob := jobState.Data.ResignJob
	glog.Infof("Starting harden-custom process for: %s", decompilePath)

	// Get project paths and create necessary directories
	projectPath := s.getConfig().ProjectPath
	glog.Infof("DEBUG: ProjectPath from config: '%s'", projectPath)

	// Convert projectPath to absolute path if it's relative
	if !filepath.IsAbs(projectPath) {
		absPath, err := filepath.Abs(projectPath)
		if err != nil {
			return fmt.Errorf("failed to get absolute path for project: %v", err)
		}
		projectPath = absPath
		glog.Infof("DEBUG: Converted to absolute projectPath: '%s'", projectPath)
	}

	if projectPath == "" {
		// Fallback to current working directory
		var err error
		projectPath, err = os.Getwd()
		if err != nil {
			return fmt.Errorf("failed to get working directory: %v", err)
		}
		glog.Infof("DEBUG: Using working directory as ProjectPath: '%s'", projectPath)
	}
	scriptPath := filepath.Join(projectPath, "scripts", "customfirm.sh")
	tempDirName := fmt.Sprintf("custom_harden_%d", time.Now().Unix())
	tempDir := filepath.Join(projectPath, "tmp", tempDirName)

	// Use tmp folder structure instead of thrid folder
	// Create a tools directory in tmp and copy necessary tools there
	toolsSourceDir := filepath.Join(projectPath, "thrid") // Source of tools (temporary)
	hardeningToolSource := filepath.Join(tempDir, "tools_source")
	glog.Infof("WINLHAN DEBUG: hardeningToolSource = %s", hardeningToolSource)
	hardeningToolDest := filepath.Join(tempDir, "tools")

	// Create the tools source directory in tmp and copy tools from thrid
	if err := os.MkdirAll(hardeningToolSource, 0755); err != nil {
		return fmt.Errorf("failed to create tools source directory: %v", err)
	}

	// Copy all necessary tools from thrid to tmp/tools_source
	// We need to copy: anxin-jiagu/, android-9/, wangyi/, apktool.jar, config.ini
	toolsToCopy := []string{"anxin-jiagu", "android-9", "wangyi", "apktool.jar", "config.ini"}

	for _, tool := range toolsToCopy {
		srcPath := filepath.Join(toolsSourceDir, tool)
		dstPath := filepath.Join(hardeningToolSource, tool)

		// Check if source exists
		if _, err := os.Stat(srcPath); os.IsNotExist(err) {
			glog.Warnf("Tool %s not found in thrid directory, skipping", tool)
			continue
		}

		// Copy file or directory
		if err := s.copyPath(srcPath, dstPath); err != nil {
			return fmt.Errorf("failed to copy %s to tmp: %v", tool, err)
		}
	}

	// Validate anxin-jiagu.jar before proceeding
	anxinJiarPath := filepath.Join(hardeningToolSource, "anxin-jiagu", "anxin-jiagu.jar")
	if _, err := os.Stat(anxinJiarPath); os.IsNotExist(err) {
		return fmt.Errorf("anxin-jiagu.jar not found at %s", anxinJiarPath)
	} // Validate JAR file by checking if it's a valid ZIP/JAR file
	// Note: anxin-jiagu.jar doesn't support -help parameter, so we validate by ZIP header
	if file, fileErr := os.Open(anxinJiarPath); fileErr == nil {
		defer file.Close()
		// Read first few bytes to check if it's a valid ZIP/JAR (starts with PK)
		header := make([]byte, 4)
		if _, readErr := file.Read(header); readErr != nil || string(header[:2]) != "PK" {
			glog.Errorf("anxin-jiagu.jar validation failed: invalid ZIP header")
			return fmt.Errorf("anxin-jiagu.jar is corrupted or invalid. Custom hardening (firmType 4) cannot proceed. Please replace the JAR file at %s", anxinJiarPath)
		}
		glog.Infof("anxin-jiagu.jar validation passed - valid ZIP/JAR file detected")
	} else {
		glog.Errorf("anxin-jiagu.jar validation failed: cannot open file - %v", fileErr)
		return fmt.Errorf("anxin-jiagu.jar is corrupted or invalid. Custom hardening (firmType 4) cannot proceed. Please replace the JAR file at %s", anxinJiarPath)
	}

	// APK paths - make sure they are absolute
	apkName := filepath.Base(decompilePath) + ".apk"
	originalApkSource := filepath.Join(projectPath, decompilePath+".apk") // The built APK - make absolute
	originalApkDest := filepath.Join(tempDir, apkName)

	// Hardened APK paths
	hardenedApkSource := filepath.Join(hardeningToolDest, "output", apkName)
	hardenedApkDest := filepath.Join(projectPath, decompilePath+"_hardened.apk") // Make absolute

	// Log file prefix (must be absolute path)
	logPrefix := filepath.Join(projectPath, "logs", "customfirm_")

	// Get the local keystore path (same pattern as in resignAPK function)
	jobSignPath, signExists := jobState.Data.StepData["jobSignPath"].(string)
	if !signExists {
		return fmt.Errorf("jobSignPath not found in step data")
	}

	// Ensure we get just the filename, not the full URL
	signFileName := util.GetStringFileNameByUrl(resignJob.SignURL)
	keystorePath := filepath.Join(projectPath, jobSignPath, signFileName) // Make absolute

	// Verify keystore file exists
	if _, err := os.Stat(keystorePath); os.IsNotExist(err) {
		return fmt.Errorf("keystore file not found for hardening: %s", keystorePath)
	}

	glog.Infof("Using script path: %s", scriptPath)
	glog.Infof("Working directory: %s", decompilePath)
	glog.Infof("Temp directory: %s", tempDirName)
	glog.Infof("Log prefix: %s", logPrefix)
	glog.Infof("Local keystore path: %s", keystorePath)

	// Prepare all 14 parameters for customfirm.sh
	args := []string{
		scriptPath,              // script itself
		decompilePath,           // $1 - working directory
		tempDirName,             // $2 - temp directory to create
		hardeningToolSource,     // $3 - SecurityHardeningTool source
		hardeningToolDest,       // $4 - SecurityHardeningTool destination
		originalApkSource,       // $5 - original APK source
		originalApkDest,         // $6 - original APK destination
		keystorePath,            // $7 - LOCAL keystore path (not URL!)
		resignJob.SignPassword,  // $8 - keystore password
		resignJob.Alias,         // $9 - alias
		resignJob.AliasPassword, // $10 - alias password
		hardenedApkSource,       // $11 - hardened APK source
		hardenedApkDest,         // $12 - hardened APK destination
		tempDir,                 // $13 - temp directory to remove
		logPrefix,               // $14 - log file prefix
	}

	glog.Infof("Script args: %v", args)

	// Execute custom hardening script
	cmd := exec.Command("/bin/bash", args...)
	cmd.Dir = projectPath
	// Set environment to include PATH for system commands
	cmd.Env = os.Environ()

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		glog.Errorf("Custom hardening script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		glog.Errorf("Stdout: %s", out.String())
		return fmt.Errorf("custom hardening script failed: %v\n%s", err, stderr.String())
	}

	glog.Infof("harden-custom script output: %s", s.cleanScriptOutput(out.String()))
	glog.Infof("harden-custom completed for: %s", decompilePath)
	return nil
}

// hardenLegu applies Legu hardening using legu.sh script (firmType 5) - Deprecated, use hardenLeguAPI instead
// This method kept for backward compatibility, but firmType 5 should use API-based Legu hardening
func (s *WorkflowService) hardenLegu(decompilePath string) error {
	glog.Infof("Starting harden-legu process for: %s", decompilePath)
	glog.Warnf("Using deprecated hardenLegu method. FirmType 5 should use hardenLeguAPI for API-based Legu hardening.")

	scriptPath := filepath.Join(s.getConfig().ProjectPath, "scripts", "legu.sh")
	glog.Infof("Using script path: %s", scriptPath)

	// Execute Legu hardening script
	cmd := exec.Command("/bin/bash", scriptPath, decompilePath)
	cmd.Dir = s.getConfig().ProjectPath

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		glog.Errorf("Legu hardening script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		return fmt.Errorf("legu hardening script failed: %v\n%s", err, stderr.String())
	}

	glog.Infof("harden-legu script output: %s", s.cleanScriptOutput(out.String()))
	glog.Infof("harden-legu completed for: %s", decompilePath)
	return nil
}

// hardenWangyi applies Wangyi hardening using wyfirm.sh script (firmType 6) - matches Java wyFirmApk
func (s *WorkflowService) hardenWangyi(decompilePath string) error {
	glog.Infof("Starting harden-wyfirm process for: %s", decompilePath)

	// Get project root directory (handles both runtime and test scenarios)
	cwd, cwdErr := os.Getwd()
	if cwdErr != nil {
		return fmt.Errorf("failed to get current working directory: %v", cwdErr)
	}

	// Find project root by looking for go.mod file
	projectRoot := cwd
	for {
		if _, err := os.Stat(filepath.Join(projectRoot, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(projectRoot)
		if parent == projectRoot {
			// Reached filesystem root without finding go.mod
			break
		}
		projectRoot = parent
	}

	scriptPath := filepath.Join(projectRoot, "scripts", "wyfirm.sh")
	glog.Infof("Using script path: %s", scriptPath)
	glog.Infof("DEBUG: Current working directory: %s", cwd)
	glog.Infof("DEBUG: ProjectPath from config: %s", s.getConfig().ProjectPath)

	// Make script path absolute
	if !filepath.IsAbs(scriptPath) {
		var err error
		scriptPath, err = filepath.Abs(scriptPath)
		if err != nil {
			return fmt.Errorf("failed to get absolute script path: %v", err)
		}
		glog.Infof("DEBUG: Absolute script path: %s", scriptPath)
	}

	// Verify script exists
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		return fmt.Errorf("script file not found: %s", scriptPath)
	}
	glog.Infof("DEBUG: Script file exists: %s", scriptPath)

	// Prepare parameters matching Java wyFirmApk method
	workDir := filepath.Dir(decompilePath)                                      // Working directory
	apkPath := decompilePath + ".apk"                                           // APK file path
	logPath := filepath.Join(projectRoot, "logs", "channel-resign-service.log") // Log path using project root directory

	// Make logPath absolute
	if !filepath.IsAbs(logPath) {
		var err error
		logPath, err = filepath.Abs(logPath)
		if err != nil {
			return fmt.Errorf("failed to get absolute log path: %v", err)
		}
	}

	// Ensure APK file exists
	if _, err := os.Stat(apkPath); os.IsNotExist(err) {
		return fmt.Errorf("APK file not found: %s", apkPath)
	}

	// Ensure log directory exists
	logDir := filepath.Dir(logPath)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %v", err)
	}

	// Execute Wangyi hardening script with proper parameters (matches Java wyFirmApk)
	// Parameters: $1=workDir $2=apkPath $3=logPath
	cmd := exec.Command("/bin/bash", scriptPath, workDir, apkPath, logPath)
	// Set working directory to work directory so NHPProtect creates output there instead of project root
	cmd.Dir = workDir

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		glog.Errorf("Wangyi hardening script execution failed: %v", err)
		glog.Errorf("Stderr: %s", stderr.String())
		return fmt.Errorf("wangyi hardening script failed: %v\n%s", err, stderr.String())
	}

	glog.Infof("harden-wyfirm script output: %s", s.cleanScriptOutput(out.String()))
	glog.Infof("harden-wyfirm completed for: %s", decompilePath)
	return nil
}

// copyPath copies a file or directory from src to dst
func (s *WorkflowService) copyPath(src, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	if srcInfo.IsDir() {
		return s.copyDir(src, dst)
	}
	return s.copyFile(src, dst)
}

// copyFile copies a single file from src to dst
func (s *WorkflowService) copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	// Create destination directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

// copyDir recursively copies a directory from src to dst
func (s *WorkflowService) copyDir(src, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dst, srcInfo.Mode()); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := s.copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := s.copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}
