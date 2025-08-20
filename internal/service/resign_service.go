package service

import (
	"buildSignature/internal/domain"
	"buildSignature/internal/pkg/utils"
	"fmt"
	"os"
	"path/filepath"
	"time"

	glog "buildSignature/internal/logger"

	"howett.net/plist"
)

// ResignService 重签服务
type ResignService struct {
	// 配置信息
	config *Config
}

// NewResignService 创建重签服务实例
func NewResignService() *ResignService {
	return &ResignService{
		config: &Config{
			SignPath:      "/app/thrid/downpath/",
			ApkToolPath:   "/app/thrid",
			BuildToolPath: "/app/thrid/android-9/lib",
			WYToolPath:    "/app/thrid/wangyi/ProtectBin",
			AppPath:       "/app/thrid/apppath/",
			LogPath:       "/app/thrid/log/",
			ChannelApp:    "channel/",
			ProjectPath:   "/app/",
			EnvComd:       "sh",
		},
	}
}

// Config 配置信息
type Config struct {
	SignPath      string
	ApkToolPath   string
	BuildToolPath string
	WYToolPath    string
	AppPath       string
	LogPath       string
	ChannelApp    string
	ProjectPath   string
	EnvComd       string
}

// ResignAndroidBuild 重签Android应用 - 对应Java resignAndroidbuild方法
func (s *ResignService) ResignAndroidBuild(job domain.ResignJob) domain.ResignResult {
	glog.Infof("安卓重签传入参数: %+v", job)

	result := domain.ResignResult{
		ResignTaskID: job.ID,
		Status:       false,
		Message:      "",
		CompletedAt:  time.Now(),
	}
	s.updateJobStatus(job.ID, "processing", "Starting Android resign process")

	// 1. 下载签名文件
	s.updateJobStatus(job.ID, "processing", "Downloading signing files")
	signFileName := utils.GetFileNameFromURL(job.SignURL)
	if err := s.downloadFile(job.SignURL, signFileName, s.config.SignPath); err != nil {
		result.Message = "下载签名文件失败: " + err.Error()
		s.updateJobStatus(job.ID, "failed", result.Message)
		return result
	}

	// 2. 下载APK文件
	s.updateJobStatus(job.ID, "processing", "Downloading APK file")
	fileName := utils.GetFileNameFromURL(job.AppURL)
	if err := s.downloadFile(job.AppURL, fileName, s.config.AppPath); err != nil {
		result.Message = "下载APK文件失败: " + err.Error()
		s.updateJobStatus(job.ID, "failed", result.Message)
		return result
	}

	// 3. 反编译APK
	s.updateJobStatus(job.ID, "processing", "Decompiling APK")
	unzipFileName := fmt.Sprintf("%d", time.Now().Unix())
	if err := s.decompileAPK(fileName, unzipFileName); err != nil {
		result.Message = "反编译失败: " + err.Error()
		s.updateJobStatus(job.ID, "failed", result.Message)
		return result
	}

	// 4. 修改包文件
	s.updateJobStatus(job.ID, "processing", "Modifying APK files")
	if err := s.modifyAPK(job, unzipFileName); err != nil {
		result.Message = "修改包文件失败: " + err.Error()
		s.updateJobStatus(job.ID, "failed", result.Message)
		return result
	}

	// 5. 重新打包
	s.updateJobStatus(job.ID, "processing", "Repacking APK")
	if err := s.repackAPK(unzipFileName); err != nil {
		result.Message = "重新打包失败: " + err.Error()
		s.updateJobStatus(job.ID, "failed", result.Message)
		return result
	}

	// 6. 重签
	resignName := fmt.Sprintf("%s_%d_%s", utils.GetFileNameWithoutExt(fileName), time.Now().Unix(), job.Code)
	s.updateJobStatus(job.ID, "processing", "Resigning APK")
	if err := s.resignAPK(job, unzipFileName, resignName); err != nil {
		result.Message = "重签失败: " + err.Error()
		s.updateJobStatus(job.ID, "failed", result.Message)
		return result
	}

	// 7. 验签
	s.updateJobStatus(job.ID, "processing", "Verifying APK signature")
	if err := s.verifyAPK(resignName); err != nil {
		result.Message = "验签失败: " + err.Error()
		s.updateJobStatus(job.ID, "failed", result.Message)
		return result
	}

	// 8. 上传到S3
	s3Path := s.config.ChannelApp + resignName + ".apk"
	s.updateJobStatus(job.ID, "processing", "Uploading to S3")
	if err := s.uploadToS3(resignName+".apk", s3Path, job); err != nil {
		result.Message = "上传S3失败: " + err.Error()
		s.updateJobStatus(job.ID, "failed", result.Message)
		return result
	}

	// 9. 清理临时文件
	s.updateJobStatus(job.ID, "processing", "Cleaning up files")
	s.cleanupFiles(fileName, unzipFileName, resignName)

	// 成功
	result.Status = true
	result.Message = "重签成功"
	result.Size = s.getFileSize(resignName + ".apk")
	result.PathOfDownload = "/" + s3Path
	s.updateJobStatus(job.ID, "success", "Resign successful")

	glog.Infof("安卓重签完成, job_id=%s", job.ID)
	return result
}

// ResignIosBuild 重签iOS应用 - 对应Java resigniosbuild方法 (aligns with Java resigniosbuild)
func (s *ResignService) ResignIosBuild(job domain.ResignJob) domain.ResignResult {
	glog.Infof("iOS重签传入参数: %+v", job)

	result := domain.ResignResult{
		ResignTaskID: job.ID,
		Status:       false,
		Message:      "",
		CompletedAt:  time.Now(),
	}
	s.updateJobStatus(job.ID, "processing", "Starting iOS resign process")

	// 1. 下载IPA文件
	s.updateJobStatus(job.ID, "processing", "Downloading IPA file")
	fileName := utils.GetFileNameFromURL(job.AppURL)
	if err := s.downloadFile(job.AppURL, fileName, s.config.AppPath); err != nil {
		result.Message = "下载IPA文件失败: " + err.Error()
		s.updateJobStatus(job.ID, "failed", result.Message)
		return result
	}

	// 2. 解压IPA
	s.updateJobStatus(job.ID, "processing", "Unzipping IPA")
	if err := s.unzipIPA(fileName); err != nil {
		result.Message = "解压IPA失败: " + err.Error()
		s.updateJobStatus(job.ID, "failed", result.Message)
		return result
	}

	// 3. 修改metadata
	s.updateJobStatus(job.ID, "processing", "Modifying iOS metadata")
	if err := s.modifyIOSMetadata(job, fileName); err != nil {
		result.Message = "修改metadata失败: " + err.Error()
		s.updateJobStatus(job.ID, "failed", result.Message)
		return result
	}

	// 4. 重新打包
	s.updateJobStatus(job.ID, "processing", "Repacking IPA")
	if err := s.repackIPA(fileName); err != nil {
		result.Message = "重新打包失败: " + err.Error()
		s.updateJobStatus(job.ID, "failed", result.Message)
		return result
	}

	// 5. 上传到S3
	s3Path := s.config.ChannelApp + fileName
	s.updateJobStatus(job.ID, "processing", "Uploading to S3")
	if err := s.uploadToS3(fileName, s3Path, job); err != nil {
		result.Message = "上传S3失败: " + err.Error()
		s.updateJobStatus(job.ID, "failed", result.Message)
		return result
	}

	// 6. 清理临时文件
	s.updateJobStatus(job.ID, "processing", "Cleaning up files")
	s.cleanupIOSFiles(fileName)

	// 成功
	result.Status = true
	result.Message = "重签成功"
	result.Size = s.getFileSize(fileName)
	result.PathOfDownload = "/" + s3Path
	s.updateJobStatus(job.ID, "success", "Resign successful")

	glog.Infof("iOS重签完成, job_id=%s", job.ID)
	return result
}

// 以下是具体的实现方法，需要根据实际情况实现
func (s *ResignService) downloadFile(url, fileName, path string) error {
	// TODO: 实现文件下载逻辑
	glog.Infof("下载文件: %s -> %s", url, path+fileName)
	return nil
}

func (s *ResignService) decompileAPK(fileName, unzipFileName string) error {
	// TODO: 实现APK反编译逻辑
	glog.Infof("反编译APK: %s -> %s", fileName, unzipFileName)
	return nil
}

func (s *ResignService) modifyAPK(job domain.ResignJob, unzipFileName string) error {
	// TODO: 实现修改APK逻辑
	glog.Infof("修改APK: %s, channel_code=%s", unzipFileName, job.Code)
	return nil
}

func (s *ResignService) repackAPK(unzipFileName string) error {
	// TODO: 实现重新打包逻辑
	glog.Infof("重新打包APK: %s", unzipFileName)
	return nil
}

func (s *ResignService) resignAPK(job domain.ResignJob, unzipFileName, resignName string) error {
	// TODO: 实现重签逻辑
	glog.Infof("重签APK: %s -> %s", unzipFileName, resignName)
	return nil
}

func (s *ResignService) verifyAPK(resignName string) error {
	// TODO: 实现验签逻辑
	glog.Infof("验签APK: %s", resignName)
	return nil
}

func (s *ResignService) uploadToS3(localPath, s3Path string, job domain.ResignJob) error {
	// TODO: 实现S3上传逻辑
	glog.Infof("上传S3: %s -> %s", localPath, s3Path)
	return nil
}

func (s *ResignService) cleanupFiles(fileName, unzipFileName, resignName string) {
	// TODO: 实现清理逻辑
	glog.Infof("清理文件: %s, %s, %s", fileName, unzipFileName, resignName)
}

func (s *ResignService) getFileSize(fileName string) string {
	// TODO: 实现获取文件大小逻辑
	return "1MB"
}

func (s *ResignService) unzipIPA(fileName string) error {
	// TODO: 实现IPA解压逻辑
	glog.Infof("解压IPA: %s", fileName)
	return nil
}

func (s *ResignService) modifyIOSMetadata(job domain.ResignJob, fileName string) error {
	glog.Infof("修改iOS metadata: %s, channel_code=%s", fileName, job.Code)

	unzipPath := filepath.Join(s.config.AppPath, utils.GetFileNameWithoutExt(fileName))
	payloadPath := filepath.Join(unzipPath, "Payload")

	appBundleName, err := findAppBundlePath(payloadPath)
	if err != nil {
		return fmt.Errorf("failed to find app bundle: %v", err)
	}

	// Modify MetaData.plist
	metaDataPath := filepath.Join(payloadPath, appBundleName, "MetaData.plist")
	if _, err := os.Stat(metaDataPath); err == nil {
		if err := modifyMetaDataPlist(metaDataPath, job.Code); err != nil {
			return fmt.Errorf("failed to modify MetaData.plist: %v", err)
		}
		glog.Infof("Modified MetaData.plist: %s", metaDataPath)
	} else {
		glog.Infof("MetaData.plist not found, skipping: %s", metaDataPath)
	}

	// Modify Info.plist
	if job.AppKey != "" {
		infoPlistPath := filepath.Join(payloadPath, appBundleName, "Info.plist")
		if _, err := os.Stat(infoPlistPath); err == nil {
			if err := modifyInfoPlist(infoPlistPath, job); err != nil {
				return fmt.Errorf("failed to modify Info.plist: %v", err)
			}
			glog.Infof("Modified Info.plist: %s", infoPlistPath)
		}
	}

	return nil
}

func (s *ResignService) repackIPA(fileName string) error {
	// TODO: 实现重新打包IPA逻辑
	glog.Infof("重新打包IPA: %s", fileName)
	return nil
}

func (s *ResignService) cleanupIOSFiles(fileName string) {
	// TODO: 实现清理iOS文件逻辑
	glog.Infof("清理iOS文件: %s", fileName)
}

func findAppBundlePath(payloadPath string) (string, error) {
	files, err := os.ReadDir(payloadPath)
	if err != nil {
		return "", err
	}
	for _, file := range files {
		if file.IsDir() && filepath.Ext(file.Name()) == ".app" {
			return file.Name(), nil
		}
	}
	return "", fmt.Errorf("no .app bundle found in %s", payloadPath)
}

func modifyMetaDataPlist(path, iCode string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	var data map[string]interface{}
	decoder := plist.NewDecoder(file)
	if err := decoder.Decode(&data); err != nil {
		return err
	}

	data["iCode"] = iCode

	outFile, err := os.Create(path)
	if err != nil {
		return err
	}
	defer outFile.Close()

	encoder := plist.NewEncoder(outFile)
	encoder.Indent("  ")
	return encoder.Encode(data)
}

func modifyInfoPlist(path string, job domain.ResignJob) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	var data map[string]interface{}
	decoder := plist.NewDecoder(file)
	if err := decoder.Decode(&data); err != nil {
		return err
	}

	if job.ProjectName != "" {
		data["CFBundleDisplayName"] = job.ProjectName
	}
	if job.VersionName != "" {
		data["CFBundleShortVersionString"] = job.VersionName
	}
	if job.VersionCode != "" {
		data["CFBundleVersion"] = job.VersionCode
	}

	if job.AppKey != "" {
		urlTypes, ok := data["CFBundleURLTypes"].([]interface{})
		if !ok {
			urlTypes = make([]interface{}, 0)
		}

		newURLType := map[string]interface{}{
			"CFBundleTypeRole":   "Editor",
			"CFBundleURLName":    "houtu",
			"CFBundleURLSchemes": []string{job.AppKey},
		}

		// For simplicity, we'll just append. A more robust implementation
		// would check if a similar URL type already exists.
		urlTypes = append(urlTypes, newURLType)
		data["CFBundleURLTypes"] = urlTypes
	}

	outFile, err := os.Create(path)
	if err != nil {
		return err
	}
	defer outFile.Close()

	encoder := plist.NewEncoder(outFile)
	encoder.Indent("  ")
	return encoder.Encode(data)
}

// updateJobStatus - Redis functionality removed
func (s *ResignService) updateJobStatus(jobID string, status string, message string) {
	// Status tracking now handled by direct workflow processing
	glog.Infof("Job %s status updated: %s - %s", jobID, status, message)
}

// getJobStatus - Redis functionality removed
func (s *ResignService) getJobStatus(jobID string) (map[string]string, error) {
	// Status querying now handled by file-based storage or database
	return nil, fmt.Errorf("job status querying not implemented")
}
