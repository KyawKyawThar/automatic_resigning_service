# iOS Signing Flow Documentation

## Overview

This document describes the iOS signing implementation in the buildSignature-go service, which provides iOS app resigning and repackaging capabilities via REST API endpoints.

The zsign tool downloads these `.mobileprovision` files and uses them during the signing process to embed the necessary provisioning information into the signed iOS application.

## Architecture

### iOS Workflow Steps

The iOS signing process is broken down into the following steps:

1. **Download** - Downloads IPA and certificate files
2. **Unzip** - Unzips IPA file to access app bundle
3. **Modify** - Modifies app metadata (plist files)
4. **Replace Resources** - Replaces app resources (optional)
5. **Repack** - Repacks the modified app
6. **Sign** - Signs the app with zsign tool (optional)
7. **Upload** - Uploads to S3 storage
8. **Complete** - Sends completion callback

### Message Flow

```
Client Request → Handler → Kafka Producer → Kafka Topic → Kafka Consumer → Service → Next Kafka Topic
```

## API Endpoints

### 1. iOS Replace and Resign

#### POST /api/resign/replaceandresign/ios

Submit an iOS app for resource replacement and resigning.

**Request Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
    "code": "IOS_TEST_001",
    "platform": "ios",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
    "signFile": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.p12",
    "signPassword": "123456",
    "appKey": "testappkey",
    "versionName": "1.0.0",
    "projectName": "TestIOSApp",
    "desUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/example.mobileprovision",
    "resourceUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/resources.zip",
    "disUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/example.mobileprovision"
}
```

**Field Descriptions:**
- `code` (string, required): Unique job identifier/code
- `platform` (string, required): Must be "ios"
- `appUrl` (string, required): URL to download IPA file
- `signFile` (string, required): URL to download p12 certificate
- `signPassword` (string, required): p12 certificate password
- `appKey` (string, required): App key for URL schemes
- `versionName` (string, required): App version name
- `projectName` (string, required): Project name
- `desUrl` (string, required): URL to download provisioning profile (.mobileprovision file)
- `resourceUrl` (string, required): URL to download resource files
- `disUrl` (string, required): URL to download provisioning profile (.mobileprovision file)

**⚠️ Important Note:** Both `desUrl` and `disUrl` must point to `.mobileprovision` files (provisioning profiles), not to signed IPA files or `.cer` files. The zsign tool requires these provisioning profiles to sign the iOS application.

**Response (200 OK):**
```json
{
    "code": 200,
    "data": {
        "job_id": "uuid-here",
        "status": "pending",
        "message": "Replace and resign job submitted successfully"
    }
}
```

### 2. Basic iOS Resign

#### POST /api/resign/app/resignandbuild

Submit an iOS app for basic resigning (platform = "ios").

**⚠️ Note:** This endpoint requires signature verification. For testing without signature, use `/api/resign/app/test/resignandbuild`.

**Request Body:**
```json
{
  "code": "IOS_BASIC_001",
    "platform": "ios",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
    "signURL": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.p12",
    "signPassword": "123456",
    "projectName": "TestIOSBasic",
    "packageName": "ios package",
     "versionName": "1.2.3",
    "desUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/example.mobileprovision"
}
```

**Field Descriptions:**
- `code` (string, required): Unique job identifier/code
- `platform` (string, required): Must be "ios"
- `appUrl` (string, required): URL to download IPA file
- `signFile` (string, required): URL to download p12 certificate
- `signPassword` (string, required): p12 certificate password
- `projectName` (string, required): Project name
- `desUrl` (string, required): URL to download provisioning profile (.mobileprovision file)
- `sign` (string, required): Signature for verification

**⚠️ Important Note:** The `desUrl` field must point to a `.mobileprovision` file (provisioning profile), not to a signed IPA file. The zsign tool requires this provisioning profile to sign the iOS application.

#### POST /api/resign/app/test/resignandbuild

Submit an iOS app for basic resigning **WITHOUT signature verification** (for testing purposes).

**Request Body:**
```json
{
  "code": "IOS_BASIC_001",
    "platform": "ios",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
    "signURL": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.p12",
    "signPassword": "123456",
    "projectName": "TestIOSBasic",
    "packageName": "ios package",
     "versionName": "1.2.3",
    "desUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/example.mobileprovision"
}
```

**Response (200 OK):**
```json
{
    "code": http.StatusOK,
    "data": {
        "job_id": "uuid-here",
        "status": "pending",
        "message": "iOS signing job submitted successfully"
    }
}
```

## Implementation Details

### 1. iOS Scripts

#### iosunzip.sh
Unzips IPA file to access the app bundle:
```bash
#!/bin/bash
# Usage: ./iosunzip.sh <apppath> <ipaname> <zipname> <fileName> <logpath>

cd $1
mv $2 $3
mkdir $4
unzip -o $3 -d $4 >> $FILE 2>&1
```

#### ioszip.sh
Repacks the modified app into IPA:
```bash
#!/bin/bash
# Usage: ./ioszip.sh <apppath> <ipaname> <zipname> <fileName> <logpath>

cd $1
cd $4
zip -q -r $3 * >> $FILE 2>&1
mv $3 $2
```

#### zsign.sh
Signs the IPA with zsign tool:
```bash
#!/bin/bash
# Usage: ./zsign.sh <apppath> <p12> <signPassword> <iosdisUrl> <fileName> <logpath>

cd $1
/app/zsign -k $2 -p $3 -m $4 -o $5 -z 9 $5
```

### 2. iOS Utilities

#### ios_utils.go
Contains iOS-specific utilities:

- `FindAppBundlePath()` - Finds .app bundle in Payload directory
- `ModifyMetaDataPlist()` - Modifies MetaData.plist to add iCode
- `ModifyInfoPlist()` - Modifies Info.plist with app metadata
- `GetIPAPackageType()` - Returns ".ipa" extension
- `GetIPAZipExtension()` - Returns ".zip" extension

### 3. Workflow Service Integration

The iOS workflow is integrated into the main `WorkflowService`:

```go
// DecompileApp - handles both Android and iOS
func (s *WorkflowService) DecompileApp(jobState domain.JobState) (domain.JobState, error) {
    if jobState.Data.Platform == "android" {
        // Android decompile logic
        return s.decompileAPK(fileName, unzipFileName)
    } else {
        // iOS unzip logic
        return s.unzipIPA(fileName)
    }
}

// ModifyApp - handles both Android and iOS
func (s *WorkflowService) ModifyApp(jobState domain.JobState) (domain.JobState, error) {
    if jobState.Data.Platform == "android" {
        // Android modification logic
        return s.modifyAPK(jobState.Data.ResignJob, jobState.Data.DecompilePath)
    } else {
        // iOS modification logic
        return s.modifyIOSMetadata(jobState.Data.ResignJob, jobState.Data.DecompilePath)
    }
}
```

### 4. iOS-Specific Methods

#### unzipIPA()
Unzips IPA file using iosunzip.sh script:
```go
func (s *WorkflowService) unzipIPA(fileName string) error {
    cfg := s.getConfig()
    scriptPath := "./scripts/iosunzip.sh"
    ipaPath := cfg.AppPath + "/" + fileName
    zipName := fileName + ".zip"
    unzipDir := strings.TrimSuffix(fileName, ".ipa")
    logPrefix := cfg.LogPath + "/"

    cmd := exec.Command(scriptPath, cfg.AppPath, ipaPath, zipName, unzipDir, logPrefix)
    // ... execute command
}
```

#### modifyIOSMetadata()
Modifies iOS metadata files:
```go
func (s *WorkflowService) modifyIOSMetadata(job domain.ResignJob, unzipFileName string) error {
    cfg := s.getConfig()
    
    // Find app bundle path
    payloadPath := cfg.AppPath + "/" + unzipFileName + "/Payload/"
    appBundleName, err := utils.FindAppBundlePath(payloadPath)
    
    // Modify MetaData.plist if it exists
    metaDataPath := payloadPath + appBundleName + "/MetaData.plist"
    if err := utils.ModifyMetaDataPlist(metaDataPath, job.Code); err != nil {
        return err
    }
    
    // Modify Info.plist if needed
    if job.AppKey != "" {
        infoPlistPath := payloadPath + appBundleName + "/Info.plist"
        if err := utils.ModifyInfoPlist(infoPlistPath, job.AppKey, version, buildVersion, projectName); err != nil {
            return err
        }
    }
    
    return nil
}
```

#### repackIPA()
Repacks IPA file using ioszip.sh script:
```go
func (s *WorkflowService) repackIPA(fileName string) error {
    cfg := s.getConfig()
    scriptPath := "./scripts/ioszip.sh"
    ipaName := fileName
    zipName := fileName + ".zip"
    unzipDir := strings.TrimSuffix(fileName, ".ipa")
    logPrefix := cfg.LogPath + "/"

    cmd := exec.Command(scriptPath, cfg.AppPath, ipaName, zipName, unzipDir, logPrefix)
    // ... execute command
}
```

#### zsignIPA()
Signs IPA with zsign tool:
```go
func (s *WorkflowService) zsignIPA(jobState *domain.JobState) error {
    job := jobState.Data.ResignJob
    fileName := util.GetStringFileNameByUrl(job.AppURL)
    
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
    
    // Execute zsign script with provisioning profile
    cmd := exec.Command(scriptPath, p12FilePath, job.SignPassword, mobileProvisionFilePath, inputIpaPath, outputIpaPath)
    // ... execute command
}
```

**Note:** The `job.DesURL` field is used to download the provisioning profile (`.mobileprovision` file) which is required by the zsign tool for iOS app signing. This is different from the destination URL for the final signed app.

## Testing

### Test Files

The service includes test files for iOS:

- `sample.ipa` - Sample iOS app
- `sample.p12` - Sample p12 certificate
- `example.mobileprovision` - Sample provisioning profile (required for signing)
- `resources.zip` - Sample resource files

### Running Tests

```bash
# Start the server
./run-dev.sh

# In another terminal, run iOS tests
cd tests
go run ios_test.go
```

### Test Examples

**Test iOS Replace and Resign:**
```bash
curl -X POST "http://localhost:8080/api/resign/replaceandresign/ios" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "IOS_TEST_001",
    "platform": "ios",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
    "signFile": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.p12",
    "signPassword": "123456",
    "appKey": "testappkey",
    "versionName": "1.0.0",
    "projectName": "TestIOSApp",
    "desUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/example.mobileprovision",
    "resourceUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/resources.zip",
    "disUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/example.mobileprovision"
  }'
```

**Test Basic iOS Resign:**
```bash
curl -X POST "http://localhost:8080/api/resign/app/resignandbuild" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "IOS_BASIC_001",
    "platform": "ios",
    "appUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
    "signFile": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.p12",
    "signPassword": "password123",
    "projectName": "TestIOSBasic",
    "desUrl": "http://206.238.118.2:10181/build-signature/android_ios_files/example.mobileprovision"
  }'
```

## Configuration

### Required Tools

- `zsign` - iOS signing tool (must be installed at `/app/zsign`)
- `unzip` - For unzipping IPA files
- `zip` - For repacking IPA files

### Environment Variables

```bash
# iOS-specific paths
IOS_SCRIPTS_PATH=./scripts
IOS_WORK_DIR=/tmp/ios-signing
ZSIGN_PATH=/app/zsign
```

## Error Handling

### Common Errors

1. **IPA unzip failed** - Check if IPA file is valid
2. **App bundle not found** - Check Payload directory structure
3. **Plist modification failed** - Check plist file format
4. **ZSign signing failed** - Check certificate validity
5. **IPA repack failed** - Check file permissions

### Error Response Format

```json
{
    "code": 500,
    "error": "iOS signing workflow failed",
    "details": "failed to unzip IPA: exit status 1"
}
```

## Future Enhancements

1. **Resource Replacement** - Implement full resource replacement logic
2. **Certificate Management** - Add certificate validation and management
3. **Hardening Support** - Add iOS app hardening capabilities
4. **Batch Processing** - Support for batch iOS signing
5. **Progress Tracking** - Real-time progress updates for iOS workflow

## Comparison with Android

| Feature | Android | iOS |
|---------|---------|-----|
| **Package Type** | APK | IPA |
| **Decompile** | apktool | unzip |
| **Modification** | strings.xml | Info.plist, MetaData.plist |
| **Signing** | apksigner | zsign |
| **Hardening** | 天域, 网易盾 | Not implemented |
| **Resource Replacement** | Not supported | Supported |

## Conclusion

The iOS signing implementation provides a complete workflow for iOS app resigning and repackaging, with support for metadata modification, resource replacement, and certificate-based signing. The implementation follows the same architectural patterns as the Android workflow, ensuring consistency and maintainability. 