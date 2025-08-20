package service

import (
	"buildSignature/internal/domain"
	glog "buildSignature/internal/logger"
	"buildSignature/internal/pkg/utils"
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AndroidSigningService struct {
	logger      *zap.SugaredLogger
	workDir     string
	scriptsDir  string
	workflowSvc *WorkflowService
	wg          *sync.WaitGroup
}

func NewAndroidSigningService(workflowSvc *WorkflowService, wg *sync.WaitGroup) *AndroidSigningService {
	workDir := "/tmp/signing"
	scriptsDir := "./scripts"

	// Ensure work directory exists
	os.MkdirAll(workDir, 0755)

	return &AndroidSigningService{
		logger:      glog.ZapLog,
		workDir:     workDir,
		scriptsDir:  scriptsDir,
		workflowSvc: workflowSvc,
		wg:          wg,
	}
}

// SubmitSigningJob creates a new signing job and submits it for async processing
func (s *AndroidSigningService) SubmitSigningJob(ctx context.Context, req *domain.AndroidSigningRequest) (*domain.SigningResponse, error) {
	// Generate unique job ID
	jobID := uuid.New().String()

	// Create signing job
	job := &domain.SigningJob{
		ID:            jobID,
		Code:          req.Code,
		Platform:      domain.PlatformAndroid,
		AppURL:        req.AppURL,
		SignURL:       req.SignURL,
		SignPassword:  req.SignPassword,
		Alias:         req.Alias,
		AliasPassword: req.AliasPassword,
		PackageName:   req.PackageName,
		VersionCode:   req.VersionCode,
		VersionName:   req.VersionName,
		ProjectName:   req.ProjectName,
		MinSDKVersion: req.MinSDKVersion,
		DesURL:        req.DesURL,
		Status:        domain.JobStatusPending,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		Profile:       req.Profile,
	}

	s.logger.Infow("Created Android signing job",
		"job_id", jobID,
		"code", req.Code,
		"app_url", req.AppURL,
		"sign_url", req.SignURL,
		"package_name", req.PackageName,
		"project_name", req.ProjectName,
	)

	// Process job asynchronously
	s.wg.Add(1)
	go s.ProcessSigningJobAsync(job)

	return &domain.SigningResponse{
		JobID:   jobID,
		Status:  domain.JobStatusPending,
		Message: "Android signing job submitted successfully",
	}, nil
}

// SubmitResignAndBuildJob creates a new signing job from simplified request and submits it for async processing (aligns with Java resignAndroidbuild)
func (s *AndroidSigningService) SubmitResignAndBuildJob(ctx context.Context, req *domain.ResignAndBuildRequest) (*domain.SigningResponse, error) {

	// Generate unique job ID
	jobID := uuid.New().String()

	// Support both new and legacy formats - use provided values or defaults
	code := req.Code
	if code == "" {
		code = "AUTO-" + jobID[:8] // Auto-generate if not provided
	}

	packageName := req.PackageName
	if packageName == "" {
		packageName = "com.example.resigned" // Default package name
	}

	versionCode := req.VersionCode
	if versionCode == "" {
		versionCode = "1" // Default version
	}

	versionName := req.VersionName
	if versionName == "" {
		versionName = "1.0" // Default version name
	}

	projectName := req.ProjectName
	if projectName == "" {
		projectName = "ResignedApp" // Default project name
	}

	// Create signing job supporting both legacy and new formats
	job := &domain.SigningJob{
		ID:            jobID,
		Code:          code,
		Platform:      domain.PlatformAndroid,
		AppURL:        req.AppURL,
		SignURL:       req.SignURL,
		SignPassword:  req.GetKeystorePassword(), // Use helper method
		Alias:         req.GetKeyAlias(),         // Use helper method
		AliasPassword: req.GetKeyPassword(),      // Use helper method
		PackageName:   packageName,
		VersionCode:   versionCode,
		VersionName:   versionName,
		ProjectName:   projectName,
		MinSDKVersion: req.MinSDKVersion,
		DesURL:        req.DesURL,   // Use provided desUrl or empty for auto-generation
		FirmType:      req.FirmType, // Add firmType from request
		Status:        domain.JobStatusPending,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		Profile:       req.Profile,
	}

	s.logger.Infow("Created Android signing job (supports legacy format)",
		"job_id", jobID,
		"code", code,
		"app_url", req.AppURL,
		"sign_url", req.SignURL,
		"key_alias", req.GetKeyAlias(),
		"package_name", packageName,
		"project_name", projectName,
		"firm_type", req.FirmType,
	)

	// Process job asynchronously
	s.wg.Add(1)
	go s.ProcessSigningJobAsync(job)

	return &domain.SigningResponse{
		JobID:   jobID,
		Status:  domain.JobStatusPending,
		Message: "任务已提交，正在处理中",
	}, nil
}

// ProcessSigningJob handles the actual signing workflow
func (s *AndroidSigningService) ProcessSigningJob(job *domain.SigningJob) {
	s.logger.Infow("Processing Android signing job",
		"job_id", job.ID,
		"platform", job.Platform,
		"package_name", job.PackageName)

	// Defer cleanup of temporary files
	workDir := filepath.Join(s.workDir, job.ID)
	defer os.RemoveAll(workDir)

	// Create callback object
	callback := domain.CallBackVo{
		ResignTaskID: job.ID,
		Profile:      job.Profile,
		Unique:       job.Code,
	}

	// Create workflow service
	workflowService := s.workflowSvc

	// Convert SigningJob to JobState
	jobState := domain.JobState{
		ID:        job.ID,
		Status:    "processing",
		Progress:  0,
		Step:      "download",
		CreatedAt: job.CreatedAt,
		UpdatedAt: time.Now(),
		Data: domain.JobData{
			ResignJob: domain.ResignJob{
				ID:            job.ID,
				Code:          job.Code,
				Platform:      "android",
				AppURL:        job.AppURL,
				SignURL:       job.SignURL,
				SignPassword:  job.SignPassword,
				Alias:         job.Alias,
				AliasPassword: job.AliasPassword,
				PackageName:   job.PackageName,
				VersionCode:   job.VersionCode,
				VersionName:   job.VersionName,
				ProjectName:   job.ProjectName,
				MinSDKVersion: job.MinSDKVersion,
				DesURL:        job.DesURL,
				FirmType: func() int {
					if job.FirmType != nil {
						return *job.FirmType
					}
					return 0
				}(),
				Status:    "processing",
				CreatedAt: job.CreatedAt,
				UpdatedAt: time.Now(),
			},
		},
	}

	// Process using workflow
	var err error
	jobState, err = workflowService.DownloadFiles(jobState)
	if err != nil {
		s.logger.Errorw("Download failed for job", "job_id", job.ID, "error", err)
		callback.Status = false
		callback.Message = "Download failed: " + err.Error()
		s.sendCallback(&callback)
		return
	}

	jobState, err = workflowService.DecompileApp(jobState)
	if err != nil {
		s.logger.Errorw("Decompile failed for job", "job_id", job.ID, "error", err)
		callback.Status = false
		callback.Message = "Decompile failed: " + err.Error()
		s.sendCallback(&callback)
		return
	}

	jobState, err = workflowService.ModifyApp(jobState)
	if err != nil {
		s.logger.Errorw("Modify failed for job", "job_id", job.ID, "error", err)
		callback.Status = false
		callback.Message = "Modify failed: " + err.Error()
		s.sendCallback(&callback)
		return
	}

	jobState, err = workflowService.BuildApp(jobState)
	if err != nil {
		s.logger.Errorw("Build failed for job", "job_id", job.ID, "error", err)
		callback.Status = false
		callback.Message = "Build failed: " + err.Error()
		s.sendCallback(&callback)
		return
	}

	// For firmType > 0, we need to sign first, then harden, then sign again
	s.logger.Infow("Checking firmType for hardening", "job_id", job.ID, "firmType", jobState.Data.ResignJob.FirmType)
	if jobState.Data.ResignJob.FirmType > 0 {
		s.logger.Infow("Starting hardening workflow", "job_id", job.ID, "firmType", jobState.Data.ResignJob.FirmType)

		// First signing (creates temporary signed APK for hardening)
		jobState, err = workflowService.SignApp(jobState)
		if err != nil {
			s.logger.Errorw("Initial sign failed for job", "job_id", job.ID, "error", err)
			callback.Status = false
			callback.Message = "Initial sign failed: " + err.Error()
			s.sendCallback(&callback)
			return
		}

		// Harden the signed APK
		jobState, err = workflowService.HardenApp(jobState)
		if err != nil {
			s.logger.Errorw("Harden failed for job", "job_id", job.ID, "error", err)
			callback.Status = false
			callback.Message = "Harden failed: " + err.Error()
			s.sendCallback(&callback)
			return
		}

		// Final signing of hardened APK
		jobState, err = workflowService.SignApp(jobState)
		if err != nil {
			s.logger.Errorw("Final sign failed for job", "job_id", job.ID, "error", err)
			callback.Status = false
			callback.Message = "Final sign failed: " + err.Error()
			s.sendCallback(&callback)
			return
		}

		// Clean up keystore file after final signing in hardening workflow
		workflowService.CleanupKeystoreFile(jobState)
	} else {
		s.logger.Infow("No hardening required", "job_id", job.ID, "firmType", jobState.Data.ResignJob.FirmType)
		// No hardening, just sign once (keystore cleanup happens automatically in SignApp)
		jobState, err = workflowService.SignApp(jobState)
		if err != nil {
			s.logger.Errorw("Sign failed for job", "job_id", job.ID, "error", err)
			callback.Status = false
			callback.Message = "Sign failed: " + err.Error()
			s.sendCallback(&callback)
			return
		}
	}

	jobState, err = workflowService.VerifyApp(jobState)
	if err != nil {
		s.logger.Errorw("Verify failed for job", "job_id", job.ID, "error", err)
		callback.Status = false
		callback.Message = "Verify failed: " + err.Error()
		s.sendCallback(&callback)
		return
	}

	jobState, err = workflowService.UploadToS3(jobState)
	if err != nil {
		s.logger.Errorw("Upload failed for job", "job_id", job.ID, "error", err)
		callback.Status = false
		callback.Message = "Upload failed: " + err.Error()
		s.sendCallback(&callback)
		return
	}

	err = workflowService.CompleteJob(jobState)
	if err != nil {
		s.logger.Errorw("Complete failed for job", "job_id", job.ID, "error", err)
		callback.Status = false
		callback.Message = "Complete failed: " + err.Error()
		s.sendCallback(&callback)
		return
	}

	s.logger.Infow("Android signing job completed successfully", "job_id", job.ID)
	callback.Status = true
	callback.Message = "Success"
	callback.PathOfDownload = jobState.Data.UploadURL
	s.sendCallback(&callback)
}

// ProcessSigningJobAsync wraps ProcessSigningJob for asynchronous execution with logging
func (s *AndroidSigningService) ProcessSigningJobAsync(job *domain.SigningJob) {
	defer s.wg.Done()

	s.logger.Infow("Starting async processing for job", "job_id", job.ID)
	s.ProcessSigningJob(job)
}

func (s *AndroidSigningService) sendCallback(callback *domain.CallBackVo) {
	callbackURL := utils.GetCallbackURL(callback.Profile, callback.Unique, callback.IsResource)

	if callbackURL == "" {
		s.logger.Warnw("Callback URL is not configured, skipping callback.", "job_id", callback.ResignTaskID)
		return
	}

	if err := utils.SendCallback(callback, callbackURL); err != nil {
		s.logger.Errorw("Failed to send callback", "job_id", callback.ResignTaskID, "error", err)
	} else {
		s.logger.Infow("Callback sent successfully", "job_id", callback.ResignTaskID, "URL", callbackURL)
	}
}
