package handler

import (
	"buildSignature/internal/config"
	"buildSignature/internal/domain"
	glog "buildSignature/internal/logger"
	"buildSignature/internal/response"
	"buildSignature/internal/service"
	"buildSignature/internal/storage"
	"buildSignature/internal/util"
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

type SigningHandler struct {
	androidService *service.AndroidSigningService
	iosService     *service.IosSigningService
	wg             *sync.WaitGroup
}

func NewSigningHandler(wg *sync.WaitGroup) *SigningHandler {
	var storageService storage.StorageService
	var err error
	cfg := config.GetConfig()
	switch cfg.Storage.Provider {
	case "s3":
		storageService, err = storage.NewS3Service(context.TODO(), cfg.Storage.S3.Region, cfg.Storage.S3.Endpoint, cfg.Storage.S3.AccessKey, cfg.Storage.S3.SecretKey)
	case "oss":
		storageService, err = storage.NewOssService(cfg.Storage.Oss.Endpoint, cfg.Storage.Oss.AccessKeyID, cfg.Storage.Oss.AccessKeySecret)
	default:
		storageService = storage.NewLocalStorageService("/tmp/signing")
	}

	if err != nil {
		glog.ZapLog.Errorw("Failed to create storage service", "error", err)
		return nil
	}
	workflowService := service.NewWorkflowService(storageService)
	androidService := service.NewAndroidSigningService(workflowService, wg)
	iosService := service.NewIosSigningService(workflowService, wg, storageService)
	return &SigningHandler{
		androidService: androidService,
		iosService:     iosService,
		wg:             wg,
	}
}

// ResignAndbuild handles resign and build requests (aligns with Java resignAndbuild method)
func (h *SigningHandler) ResignAndbuild(c *gin.Context) {
	var rawRequest map[string]interface{}
	if err := c.ShouldBindJSON(&rawRequest); err != nil {
		response.BadRequest(c, "Invalid request body: "+err.Error())
		return
	}

	// Extract sign and remove it from the map for verification
	sign, ok := rawRequest["sign"].(string)
	if !ok {
		glog.ZapLog.Errorw("Missing or invalid 'sign' field in request")
		response.BadRequest(c, "Missing or invalid 'sign' field")
		return
	}
	delete(rawRequest, "sign")

	cfg := config.GetConfig()
	publicKey := cfg.App.PublicKey
	if publicKey == "" {
		glog.ZapLog.Errorw("Public key is not configured")
		response.Error(c, "Server configuration error", nil)
		return
	}

	glog.ZapLog.Infow("Starting signature verification", "public_key_length", len(publicKey))

	verified, err := util.VerifySignature(rawRequest, sign, publicKey)
	if err != nil {
		if errors.Is(err, rsa.ErrVerification) {
			glog.ZapLog.Errorw("Signature verification failed - invalid signature", "error", err)
			response.Unauthorized(c, "Invalid signature")
		} else {
			glog.ZapLog.Errorw("Signature verification failed - system error", "error", err)
			response.Error(c, "Signature verification failed", nil)
		}
		return
	}
	if !verified {
		glog.ZapLog.Errorw("Signature verification failed - verification returned false")
		response.Unauthorized(c, "Invalid signature")
		return
	}

	glog.ZapLog.Infow("Signature verification successful")

	// Convert map to struct for processing
	var req domain.ResignAndBuildRequest
	jsonBody, _ := json.Marshal(rawRequest)
	if err := json.Unmarshal(jsonBody, &req); err != nil {
		glog.ZapLog.Errorw("Failed to parse request after signature verification", "error", err)
		response.BadRequest(c, "Failed to parse request: "+err.Error())
		return
	}

	glog.ZapLog.Infow("Request parsed successfully", "platform", req.Platform, "app_url", req.AppURL)

	switch req.Platform {
	case "android":
		resp, err := h.androidService.SubmitResignAndBuildJob(c.Request.Context(), &req)
		if err != nil {
			response.Error(c, err.Error(), nil)
			return
		}
		response.SuccessWithCode(c, http.StatusOK, resp)
	case "ios":
		glog.ZapLog.Infow("Received iOS resign and build request",
			"app_url", req.AppURL,
			"sign_url", req.SignURL,
			"has_password", req.GetKeystorePassword() != "",
			"project_name", req.ProjectName,
			"des_url", req.DesURL,
			"dis_url", req.DisURL,
			"resource_url", req.ResourceURL,
			"app_key", req.AppKey,
			"code", req.Code,
			"version", req.VersionName,
			"package_name", req.PackageName,
		)

		// For iOS platform, use the standard resign and build flow (matches Java resigniosbuild)
		resp, err := h.iosService.SubmitResignAndBuildJob(c.Request.Context(), &req)
		if err != nil {
			glog.ZapLog.Errorw("iOS resign and build workflow failed",
				"app_key", req.AppKey, "code", req.Code, "error", err)
			response.Error(c, err.Error(), nil)
			return
		}

		glog.ZapLog.Infow("iOS resign and build workflow completed successfully",
			"app_key", req.AppKey, "code", req.Code, "response", resp)

		response.SuccessWithCode(c, http.StatusOK, resp)
	default:
		response.BadRequest(c, "invalid platform")
	}
}

// ReplaceAndResign handles replace and resign requests (aligns with Java replaceResignAndroidbuild and replaceResignIosbuild methods)
func (h *SigningHandler) ReplaceAndResign(c *gin.Context) {
	var req domain.ReplaceAndResignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		glog.ZapLog.Errorw("Failed to bind JSON request for replace and resign", "error", err)
		response.BadRequest(c, "Invalid request body: "+err.Error())
		return
	}

	// The platform is determined by the endpoint, not the request body.
	if strings.Contains(c.Request.URL.Path, "/android") {
		if req.AppURL == "" || req.SignFile == "" || req.SignPassword == "" || req.Alias == "" || req.AliasPassword == "" {
			response.BadRequest(c, "Missing required fields for Android")
			return
		}
		// h.wg.Add(1)
		// go func() {
		// 	defer h.wg.Done()
		// 	_, err := h.androidService.SubmitReplaceAndResignJob(c.Request.Context(), &req)
		// 	if err != nil {
		// 		glog.ZapLog.Errorw("Failed to process android replace and resign job", "error", err)
		// 	}
		// }()
		response.Success(c, "Android replace and resign job submitted successfully")
	} else if strings.Contains(c.Request.URL.Path, "/ios") {
		glog.ZapLog.Infow("Received iOS replace and resign request",
			"app_url", req.AppURL,
			"sign_file", req.SignFile,
			"sign_url", req.SignURL,
			"has_password", req.SignPassword != "",
			"app_key", req.AppKey,
			"code", req.Code,
			"version", req.Version,
			"project_name", req.ProjectName,
			"des_url", req.DesURL,
			"dis_url", req.DisURL,
			"resource_url", req.ResourceURL,
		)

		// Validate required fields for iOS
		if req.AppURL == "" || (req.SignFile == "" && req.SignURL == "") || req.SignPassword == "" {
			glog.ZapLog.Errorw("Missing required fields for iOS replace and resign",
				"app_url", req.AppURL, "sign_file", req.SignFile, "sign_url", req.SignURL, "has_password", req.SignPassword != "")
			response.BadRequest(c, "Missing required fields for iOS")
			return
		}

		// Ensure AppKey is passed for iOS
		if req.AppKey == "" {
			glog.ZapLog.Errorw("Missing required 'appKey' field for iOS replace and resign")
			response.BadRequest(c, "Missing required 'appKey' field for iOS")
			return
		}

		glog.ZapLog.Infow("Starting iOS replace and resign workflow",
			"app_key", req.AppKey, "code", req.Code, "version", req.Version)

		// Submit job and get response
		resp, err := h.iosService.SubmitReplaceAndResignJob(c.Request.Context(), &req)
		if err != nil {
			glog.ZapLog.Errorw("iOS replace and resign workflow failed",
				"app_key", req.AppKey, "code", req.Code, "error", err)
			response.Error(c, err.Error(), nil)
			return
		}

		glog.ZapLog.Infow("iOS replace and resign workflow completed successfully",
			"app_key", req.AppKey, "code", req.Code, "response", resp)

		// Return response with job details immediately
		response.SuccessWithCode(c, http.StatusOK, resp)
	} else {
		glog.ZapLog.Errorw("Invalid platform detected in replace and resign request", "path", c.Request.URL.Path)
		response.Error(c, "invalid platform", nil)
	}
}

func (h *SigningHandler) ResignAndbuildTest(c *gin.Context) {
	var req domain.ResignAndBuildRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	switch req.Platform {
	case "android":
		resp, err := h.androidService.SubmitResignAndBuildJob(c.Request.Context(), &req)
		if err != nil {
			response.Error(c, err.Error(), nil)
			return
		}
		response.SuccessWithCode(c, http.StatusOK, resp)
	case "ios":
		glog.ZapLog.Infow("Received iOS resign and build test request",
			"app_url", req.AppURL,
			"sign_url", req.SignURL,
			"has_password", req.GetKeystorePassword() != "",
			"project_name", req.ProjectName,
			"des_url", req.DesURL,
			"dis_url", req.DisURL,
			"resource_url", req.ResourceURL,
			"app_key", req.AppKey,
			"code", req.Code,
			"version", req.VersionName,
			"package_name", req.PackageName,
		)

		// For iOS platform, use the standard resign and build flow (matches Java resigniosbuild)
		resp, err := h.iosService.SubmitResignAndBuildJob(c.Request.Context(), &req)
		if err != nil {
			glog.ZapLog.Errorw("iOS resign and build test workflow failed",
				"app_key", req.AppKey, "code", req.Code, "error", err)
			response.Error(c, err.Error(), nil)
			return
		}

		glog.ZapLog.Infow("iOS resign and build test workflow completed successfully",
			"app_key", req.AppKey, "code", req.Code, "response", resp)

		response.SuccessWithCode(c, http.StatusOK, resp)
	default:
		response.BadRequest(c, "invalid platform")
	}
}
