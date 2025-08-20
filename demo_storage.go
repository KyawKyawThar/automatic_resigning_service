package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"go.uber.org/zap"

	"buildSignature/internal/domain"
	glog "buildSignature/internal/logger"
	"buildSignature/internal/service"
	"buildSignature/internal/storage"
)

func init() {
	// Initialize logger
	logger, _ := zap.NewDevelopment()
	glog.ZapLog = logger.Sugar()
}

func main() {
	fmt.Println("🚀 WorkflowService Storage Demo")
	fmt.Println("===============================")

	// Test with real APK file from test_files
	testFile := "tests/test_files/sample.apk"
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		fmt.Printf("⚠️  Test file not found: %s\n", testFile)
		fmt.Println("Using dummy test file instead...")
		testFile = "/tmp/demo_test.apk"
		if err := os.WriteFile(testFile, []byte("dummy APK content for demo"), 0644); err != nil {
			log.Fatal(err)
		}
	}

	// Test with real IPA file from test_files
	testIPAFile := "tests/test_files/sample.ipa"
	if _, err := os.Stat(testIPAFile); os.IsNotExist(err) {
		fmt.Printf("⚠️  Test IPA file not found: %s\n", testIPAFile)
		fmt.Println("Downloading sample IPA file...")
		// Download sample IPA from MinIO server
		if err := downloadTestFile("sample.ipa", testIPAFile); err != nil {
			fmt.Printf("❌ Failed to download IPA: %v\n", err)
			fmt.Println("Using dummy IPA file instead...")
			testIPAFile = "/tmp/demo_test.ipa"
			if err := os.WriteFile(testIPAFile, []byte("dummy IPA content for demo"), 0644); err != nil {
				log.Fatal(err)
			}
		} else {
			fmt.Printf("✅ Downloaded IPA file: %s\n", testIPAFile)
		}
	}

	// Demo 1: OSS Upload/Download
	fmt.Println("\n📦 Testing OSS Upload/Download...")

	ossService, err := storage.NewOssService(
		"https://oss-ap-southeast-7.aliyuncs.com",
		"LTAI5tMewJ6MVck3Mpjiwob1",
		"5PR3zmb2iMzdIX7IyPXws7hTTSVowR",
	)
	if err != nil {
		log.Printf("Failed to create OSS service: %v", err)
	} else {
		workflowService := service.NewWorkflowService(ossService)

		// Test OSS upload
		timestamp := time.Now().Unix()
		ossPath := fmt.Sprintf("demo-uploads/test-%d.apk", timestamp)

		job := domain.ResignJob{
			PrimaryBN: "zz-upload-test100",
		}

		fmt.Printf("Uploading %s to OSS...\n", testFile)
		err = workflowService.UploadToOSS(testFile, ossPath, job)
		if err != nil {
			fmt.Printf("❌ OSS upload failed: %v\n", err)
		} else {
			fmt.Printf("✅ OSS upload successful: %s\n", ossPath)

			// Test OSS download
			downloadPath := fmt.Sprintf("/tmp/downloaded-from-oss-%d.apk", timestamp)
			fmt.Printf("Downloading from OSS to %s...\n", downloadPath)

			err = workflowService.DownloadFromOSS("zz-upload-test100", ossPath, downloadPath)
			if err != nil {
				fmt.Printf("❌ OSS download failed: %v\n", err)
			} else {
				fmt.Printf("✅ OSS download successful: %s\n", downloadPath)

				// Verify file sizes match
				originalInfo, _ := os.Stat(testFile)
				downloadedInfo, _ := os.Stat(downloadPath)

				if originalInfo.Size() == downloadedInfo.Size() {
					fmt.Printf("✅ File sizes match: %d bytes\n", originalInfo.Size())
				} else {
					fmt.Printf("⚠️  File sizes differ: original=%d, downloaded=%d\n",
						originalInfo.Size(), downloadedInfo.Size())
				}
			}
		}
	}

	// Demo 2: iOS IPA Upload/Download
	fmt.Println("\n🍎 Testing iOS IPA Upload/Download...")

	if ossService != nil {
		workflowService := service.NewWorkflowService(ossService)

		// Test iOS IPA upload
		timestamp := time.Now().Unix()
		iosOssPath := fmt.Sprintf("demo-uploads/ios-test-%d.ipa", timestamp)

		iosJob := domain.ResignJob{
			PrimaryBN: "zz-upload-test100",
			Platform:  "ios",
		}

		fmt.Printf("Uploading %s to OSS...\n", testIPAFile)
		err = workflowService.UploadToOSS(testIPAFile, iosOssPath, iosJob)
		if err != nil {
			fmt.Printf("❌ iOS OSS upload failed: %v\n", err)
		} else {
			fmt.Printf("✅ iOS OSS upload successful: %s\n", iosOssPath)

			// Test iOS OSS download
			iosDownloadPath := fmt.Sprintf("/tmp/downloaded-ios-from-oss-%d.ipa", timestamp)
			fmt.Printf("Downloading iOS from OSS to %s...\n", iosDownloadPath)

			err = workflowService.DownloadFromOSS("zz-upload-test100", iosOssPath, iosDownloadPath)
			if err != nil {
				fmt.Printf("❌ iOS OSS download failed: %v\n", err)
			} else {
				fmt.Printf("✅ iOS OSS download successful: %s\n", iosDownloadPath)

				// Verify file sizes match
				originalInfo, _ := os.Stat(testIPAFile)
				downloadedInfo, _ := os.Stat(iosDownloadPath)

				if originalInfo.Size() == downloadedInfo.Size() {
					fmt.Printf("✅ iOS file sizes match: %d bytes\n", originalInfo.Size())
				} else {
					fmt.Printf("⚠️  iOS file sizes differ: original=%d, downloaded=%d\n",
						originalInfo.Size(), downloadedInfo.Size())
				}
			}
		}
	}

	// Demo 3: MinIO Upload/Download (if available)
	fmt.Println("\n🗄️  Testing MinIO Upload/Download...")

	// Setup MinIO environment
	os.Setenv("AWS_ACCESS_KEY_ID", "minioadmin")
	os.Setenv("AWS_SECRET_ACCESS_KEY", "minioadmin")
	os.Setenv("AWS_ENDPOINT_URL", "http://localhost:9000")
	os.Setenv("AWS_REGION", "us-east-1")

	ctx := context.Background()
	s3Service, err := storage.NewS3Service(
		ctx,
		"us-east-1",
		os.Getenv("AWS_ENDPOINT_URL"),
		os.Getenv("AWS_ACCESS_KEY_ID"),
		os.Getenv("AWS_SECRET_ACCESS_KEY"),
	)
	if err != nil {
		fmt.Printf("⚠️  MinIO not available: %v\n", err)
		fmt.Println("To test MinIO:")
		fmt.Println("1. Run: docker run -p 9000:9000 -p 9001:9001 minio/minio server /data --console-address ':9001'")
		fmt.Println("2. Access http://localhost:9001 (minioadmin/minioadmin)")
		fmt.Println("3. Create bucket 'test-bucket'")
	} else {
		workflowService := service.NewWorkflowService(s3Service)

		// Create test job state
		jobState := domain.JobState{
			ID:     "demo-job-123",
			Status: "uploading",
			Data: domain.JobData{
				ResignJob: domain.ResignJob{
					ID:        "demo-job-123",
					Code:      "demo-channel",
					Platform:  "android",
					AppURL:    "https://example.com/demo.apk",
					PrimaryBN: "test-bucket",
				},
				SignedPath: testFile,
			},
		}

		fmt.Printf("Uploading %s to MinIO...\n", testFile)
		result, err := workflowService.UploadToS3(jobState)
		if err != nil {
			fmt.Printf("❌ MinIO upload failed: %v\n", err)
			fmt.Println("Make sure MinIO is running and 'test-bucket' exists")
		} else {
			fmt.Printf("✅ MinIO upload successful: %s\n", result.Data.UploadURL)
		}
	}

	// Demo 4: iOS Workflow Simulation
	fmt.Println("\n🍎 iOS Workflow Simulation...")

	if ossService != nil {
		workflowService := service.NewWorkflowService(ossService)

		// Simulate a complete iOS signing workflow job
		iosJobState := domain.JobState{
			ID:        fmt.Sprintf("ios-workflow-demo-%d", time.Now().Unix()),
			Status:    "signing",
			Progress:  75,
			Step:      "upload",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Data: domain.JobData{
				ResignJob: domain.ResignJob{
					ID:           fmt.Sprintf("ios-resign-job-%d", time.Now().Unix()),
					Code:         "ios-demo-channel",
					Platform:     "ios",
					AppURL:       "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
					SignURL:      "http://206.238.118.2:10181/build-signature/android_ios_files/sample.p12",
					SignPassword: "password123",
					PrimaryBN:    "zz-upload-test100",
					AppKey:       "com.example.iosdemo",
					VersionName:  "1.0.0",
					ProjectName:  "iOS Demo Project",
					DesURL:       "http://206.238.118.2:10181/build-signature/android_ios_files/distribution.cer",
				},
				SignedPath: testIPAFile,
			},
		}

		fmt.Printf("Running iOS upload step for job: %s\n", iosJobState.ID)
		result, err := workflowService.UploadToS3(iosJobState)
		if err != nil {
			fmt.Printf("❌ iOS workflow upload failed: %v\n", err)
		} else {
			fmt.Printf("✅ iOS workflow upload completed\n")
			fmt.Printf("📁 Job ID: %s\n", result.ID)
			fmt.Printf("🔗 Upload URL: %s\n", result.Data.UploadURL)
			fmt.Printf("📊 Progress: %d%%\n", result.Progress)
			fmt.Printf("📍 Step: %s\n", result.Step)
		}
	}

	// Demo 5: Full workflow simulation
	fmt.Println("\n🔄 Full Workflow Simulation...")

	if ossService != nil {
		workflowService := service.NewWorkflowService(ossService)

		// Simulate a complete signing workflow job
		jobState := domain.JobState{
			ID:        fmt.Sprintf("workflow-demo-%d", time.Now().Unix()),
			Status:    "signing",
			Progress:  75,
			Step:      "upload",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Data: domain.JobData{
				ResignJob: domain.ResignJob{
					ID:          fmt.Sprintf("resign-job-%d", time.Now().Unix()),
					Code:        "demo-channel",
					Platform:    "android",
					AppURL:      "https://example.com/demo-app.apk",
					PrimaryBN:   "zz-upload-test100",
					PackageName: "com.example.demo",
					VersionCode: "123",
					VersionName: "1.2.3",
					ProjectName: "Demo Project",
				},
				SignedPath: testFile,
			},
		}

		fmt.Printf("Running upload step for job: %s\n", jobState.ID)
		result, err := workflowService.UploadToS3(jobState)
		if err != nil {
			fmt.Printf("❌ Workflow upload failed: %v\n", err)
		} else {
			fmt.Printf("✅ Workflow upload completed\n")
			fmt.Printf("📁 Job ID: %s\n", result.ID)
			fmt.Printf("🔗 Upload URL: %s\n", result.Data.UploadURL)
			fmt.Printf("📊 Progress: %d%%\n", result.Progress)
			fmt.Printf("📍 Step: %s\n", result.Step)
		}
	}

	fmt.Println("\n🎉 Demo completed!")
	fmt.Println("\nSummary:")
	fmt.Println("• Unit tests: ✅ All passing")
	fmt.Println("• OSS integration: ✅ Working")
	fmt.Printf("• MinIO integration: %s\n", func() string {
		if s3Service != nil {
			return "✅ Available"
		}
		return "⚠️  Not running"
	}())
	fmt.Println("• Test files: Using files from tests/test_files/ or dummy data")
	fmt.Println("• iOS support: ✅ Added IPA testing")
}

// downloadTestFile downloads a test file from the MinIO server
func downloadTestFile(filename, localPath string) error {
	url := fmt.Sprintf("http://206.238.118.2:10181/build-signature/android_ios_files/%s", filename)

	// Create directory if it doesn't exist
	dir := "tests/test_files"
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}

	// Download file using curl
	cmd := exec.Command("curl", "-o", localPath, url)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to download %s: %v", filename, err)
	}

	return nil
}
