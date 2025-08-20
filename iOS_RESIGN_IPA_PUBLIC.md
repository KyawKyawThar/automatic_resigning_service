# iOS Resign IPA Flow (Updated)

## Overview

This document outlines the iOS resigning process used by the `buildSignature-go` service. **Note: The `/resignipapublic` endpoint has been removed to maintain feature parity with the Java version, but the iOS resigning logic remains fully functional.** iOS resigning is handled through the standard `/resignandbuild` endpoint when platform is set to "ios".

---

## Architecture

### Resigning Steps

The resigning flow is composed of the following core steps:

1. **Use the standard `/resignandbuild` endpoint with platform set to "ios"**
2. **The service handles iOS resigning through the existing workflow using `ProcessSigningJobFixed()`**
3. **Complete workflow: Download → Unzip → Modify Metadata → Repack → Upload → Callback**
### Parameter Flow (Standard Endpoint)

The iOS resigning now uses the standard `/resignandbuild` endpoint with the following parameters:

```json
{
  "platform": "ios",
  "app_url": "URL_TO_IPA_FILE",
  "des_url": "URL_TO_MOBILEPROVISION",
  "cer_id": "CERTIFICATE_ID",
  "code": "CHANNEL_CODE",
  "sign_password": "KEYCHAIN_PASSWORD",
  "alias": "CERTIFICATE_ALIAS"
}
```

---

## Parameters

| Field           | Description                                 |
| --------------- | ------------------------------------------- |
| `platform`      | Must be set to "ios"                        |
| `app_url`       | URL to download IPA file                    |
| `des_url`       | URL to download provisioning profile        |
| `cer_id`        | Certificate ID (alias in Keychain)          |
| `code`          | Channel code (iCode), injected to metadata  |
| `sign_password` | Keychain unlock password                    |
| `alias`         | Certificate alias used in signing           |

---

## Implementation Details

### Standard iOS Resigning Workflow

1. **Argument Parsing**
   Parses the above flags and stores them in shell variables.

2. **Working Directory Setup**

   ```bash
   mkdir "$tempDir"
   cd "$tempDir"
   ```

3. **Download Files**

    * `curl` the `.ipa` and `.mobileprovision`
    * Validate existence and MIME type

4. **Unzip IPA**

   ```bash
   unzip -q $downloadIpaPath
   ```

5. **Modify `MetaData.plist`**
   Adds or replaces `iCode` with the given channel code.

6. **Modify `Info.plist`**
   Updates `CFBundleIdentifier` using data from the provisioning file.

7. **Add Associated Domain**
   Adds `applinks:<AppKey>.houtu666.com` if required by the app.

8. **Unlock Keychain**

   ```bash
   security unlock-keychain -p "$Password" "$HOME/Library/Keychains/login.keychain-db"
   ```

9. **Sign App**

    * Signs all `.framework` files in `Frameworks/`
    * Signs the `.app` itself using `codesign`

10. **Repack IPA**

    ```bash
    zip -rq "${uploadIpaName}" Payload/
    ```
---

## API Endpoints

### 1. Resign IPA Public

#### POST /api/resign/app/resignandbuild (iOS platform)

Submit an iOS app for resigning.

**Request Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
      "code":          "RESIGN_IPA_PUBLIC_TEST_001",
      "platform":      "ios",
      "app_key":       "com.example.testapp",
      "app_url":       "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
      "sign_password": "123456",
      "alias":         "iOSDist",
      "cer_id":        "Dummy Code Signing Cert",
      "dis_url":       "http://206.238.118.2:10181/build-signature/android_ios_files/sample.mobileprovision"
}
```

**Field Descriptions:**
- `code` (string, required): Unique job identifier/code
- `platform` (string, required): Must be "ios"
- `appKey` (string, required): App key for URL schemes
- `appUrl` (string, required): URL to download IPA file
- `signUrl` (string, required): URL to download p12 certificate
- `signPassword` (string, required): p12 certificate password
- `alias` (string, required): Certificate alias used in TYInstall config
- `disUrl` (string, required): URL to download distribution certificate

**Response (200 Success):**
```json
{
    "code": http.StatusOK,
    "data": "Success"
}
```

## Implementation Details

### 1. iOS Scripts

#### Standard iOS Workflow

```bash
#!/bin/sh

:<<EOF
$1: tempDir
$2: IPA file key
$3: IPA file URL
$4: Mobileprovision URL
$5: Certificate ID
$6: Channel Code
$7: Signing password
$8: Certificate alias
EOF

set -e



function resignIpa(){
#  UsersAdmin="$HOME"
#  UsersAdminChannel=$UsersAdmin/ipaChannel
#  [ -d $UsersAdminChannel ] || mkdir -p $UsersAdminChannel
#  cd $UsersAdminChannel
#  mkdir $(OPER_TEMP_DIR)
#  cd $(OPER_TEMP_DIR)
while [ "$1" != "" ]; do
    case $1 in
		    -TD | --tempDir)
            shift
			      tempDir="$1"
            ;;
        -AK | --appKey )
            shift
            appKey=("$1")
            ;;
        -IU | --ipaURL )
            shift
            ipaURL=("$1")
            ;;
        -MFU | --mobileFileURL)
            shift
			mobileFileURL="$1"
            ;;
        -CU | --CerID)
            shift
			CerID="$1"
            ;;
        -CC | --ChannelCode)
            shift
			ChannelCode="$1"
            ;;
        -PS | --Password)
            shift
            Password="$1"
            ;;
		-AS | --alias)
            shift
			 alias="${*:1}"
            ;;

    esac

    shift
done

#  深度唤醒
associated_domain="applinks:${appKey}.houtu666.com"
   echo "证书别名:"${alias}
   echo "机器密码:"${Password}
   echo "描述文件:"${mobileFileURL}
   echo "ipa包的地址:"${ipaURL}
# 下载ipa到当前目录
  mkdir $tempDir
  cd $tempDir
  downloadIpa ${ipaURL}
  echo "下载ipa成功"
# 下载描述文件
  loadMobilefile ${mobileFileURL}
  echo "下载mobileFile成功"
# 获取证书描述文件相关资料
  makeMobilefile
  echo "mobileFile验证成功"
# 配置tyinstall文件
  configMobileprovision
# 签名
  signIpa
  echo "ipa签名验证成功"
  exitAndLogResign "1"
}

resignTime=$(date +%Y%m%d%H%M%S)
random=$RANDOM

:<<!
DESC: 相关操作目录
!
function OPER_TEMP_DIR(){
echo ".tmp${resignTime}${random}"
}

# 判断URL是否异常
function isURL(){
# 取状态码第一行
    HTTP_Code=`curl -s --head $1 | head -n 1`
# http 状态码  200
    if [[ "$HTTP_Code" =~ "200" ]]; then
    echo "1"
    else
    echo "0"
    fi
}

# 签名ipa文件
function signIpa(){
  echo "unlock-keychain"
  security unlock-keychain -p $Password "$HOME/Library/Keychains/login.keychain-db"
  echo "解压"
  unzip -q $downloadIpaPath
  rm -rf Payload/*.app/_CodeSignature/
  cp embedded.mobileprovision Payload/*.app/
  cp $TYInstallFile Payload/*.app/
  if [ -d Payload/*.app/PlugIns ]; then
  rm -rf Payload/*.app/PlugIns
  echo "存在push，delete"
  fi

  if [ -f Payload/*.app/MetaData.plist ]; then
    /usr/libexec/PlistBuddy  -c "Set :iCode $ChannelCode" Payload/*.app/MetaData.plist || echo "不存在iCode"
  else
#创建
    /usr/libexec/PlistBuddy  -c  "print:" "Payload/*.app/MetaData.plist"
    /usr/libexec/PlistBuddy  -c "add iCode string $ChannelCode" Payload/*.app/MetaData.plist || echo "iCode添加失败"
   fi

  /usr/libexec/PlistBuddy -c "Set :CFBundleIdentifier $NewBundleID" Payload/*.app/Info.plist
# 重签 framework
   echo "签名Frameworks"
if [ -d Payload/*.app/Frameworks ]; then
  for file in Payload/*.app/Frameworks/*
  do
   /usr/bin/codesign -f -s "$CerID"  $file
  done
fi
   echo "签名ipa"
   /usr/bin/codesign -f -s "$CerID" --entitlements entitlements.plist Payload/*.app

  zip -rq "./${uploadIpaName}" Payload/
  echo "上传ipa"
#  UploadFileToInternalServer
}

# 上传
function UploadFileToInternalServer(){
   echo "上传ipa"
   fileip="55888"
   filesevrice="jsintegration@47.244.107.230"
   UPDATE_URL_SCM="https://files.houtu001.com"
#IPA
   Update_PATH_IPA_SCM="/home/jsintegration/build"
#正式和测试目录
   Update_PATH_IPA_SCMPROD="$Update_PATH_IPA_SCM/prod/iosChannel"
  target_path=$Update_PATH_IPA_SCMPROD
  ssh  -p $fileip $filesevrice "[ -d $target_path ] || mkdir -p $target_path"
  scp -r -P $fileip "./${uploadIpaName}" $filesevrice:$target_path
  echo "上传ipa成功"
  #服务上传地址
  ipauploadURL=${UPDATE_URL_SCM}/prod/iosChannel/${uploadIpaName}
}

#下载ipa包固定存放路径

function downloadIpa(){
  echo "下载开始"
  ipaURL=$1
  httpCode=$(isURL $ipaURL)
 if [ $httpCode == "1" ]; then
# 描述文件格式是否正确
    if [[ $ipaURL =~ ".ipa" ]]; then
        ipaName=${ipaURL##*/}
#        onlyName=$(basename "$ipaURL" .ipa)
#        uploadIpaName=${onlyName}${resignTime}${random}.ipa
        uploadIpaName=$(basename "$tempDir").ipa
        downloadIpaPath=./$ipaName
        curl $ipaURL -o $downloadIpaPath
# 判断文件是否存在
        if [[ ! -f "$downloadIpaPath" ]]; then
            exitAndLogResign "0" "下载${ipaURL}失败"
        fi
       else
            exitAndLogResign "0" "下载链接格式非.ipa格式"
       fi
else
   exitAndLogResign "0" "下载链接${ipaURL}响应失败"
fi

}


# 下载描述文件

function loadMobilefile(){
  mobileFileURL=${mobileFileURL}
  httpCode=$(isURL $mobileFileURL)
if [ $httpCode == "1" ]; then
# 描述文件格式是否正确
    if [[ $mobileFileURL =~ ".mobileprovision" ]]; then
        profileName=${mobileFileURL##*/}
        downloadMobilePath=./$profileName
        curl $mobileFileURL -o $downloadMobilePath
# 判断文件是否存在
        if [[ ! -f "$downloadMobilePath" ]]; then
            exitAndLogResign "0" "下载${mobileFileURL}失败"
        fi
       else
            exitAndLogResign "0" "下载链接格式非.mobileprovision格式"
       fi
else
   exitAndLogResign "0" "下载链接${mobileFileURL}响应失败"
fi

}

# 获取包名
function makeMobilefile(){
    EmbeddedFile="embedded.mobileprovision"
    cp $downloadMobilePath $EmbeddedFile
    # 处理 Entitlements.plist
    /usr/bin/security cms -D -i $EmbeddedFile > "embedded.plist"
    /usr/libexec/PlistBuddy -x -c 'Print:Entitlements' "embedded.plist" > "entitlements.plist"
    plistStr=`/usr/libexec/PlistBuddy -x -c 'Print:Entitlements' "embedded.plist"`
    TeamID=$(/usr/libexec/PlistBuddy -c "print :com.apple.developer.team-identifier:" "entitlements.plist")
    # 生成 BundleID
    TeamIDLength=${#TeamID}
    BundleIDLocation=`expr $TeamIDLength + 1`
    applicationIdentifier=$(/usr/libexec/PlistBuddy -c "print :application-identifier:" "entitlements.plist")
    applicationIdentifierLength=${#applicationIdentifier}
    NewBundleIDLength=`expr $applicationIdentifierLength - $BundleIDLocation`
    NewBundleID=${applicationIdentifier:BundleIDLocation:NewBundleIDLength}
    # 手动加入 tyinstall 的支持
    if [[ "$plistStr" =~ "com.apple.developer.associated-domains" ]];then
       /usr/libexec/PlistBuddy -c 'Delete :com.apple.developer.associated-domains' "entitlements.plist" || echo "删除失败"
       /usr/libexec/PlistBuddy -c 'Delete :keychain-access-groups' "entitlements.plist" || echo "删除失败"
       /usr/libexec/PlistBuddy -c 'Add :com.apple.developer.associated-domains array' "entitlements.plist"
      /usr/libexec/PlistBuddy -c "Add :com.apple.developer.associated-domains: string ${associated_domain}" "entitlements.plist"
    fi


}

# TYInstall支持
function configMobileprovision(){
   # Mobileprovision Name
   MobileprovisionName=$(basename ${downloadMobilePath})
# 生成TYInstall 文件
   TYInstallFile="TYInstall.plist"
   /usr/libexec/PlistBuddy -c  "print:" $TYInstallFile
# 写入相关属性
  /usr/libexec/PlistBuddy -c "add teamId string $TeamID" $TYInstallFile
  /usr/libexec/PlistBuddy -c "add codeSignIdentifier string $alias" $TYInstallFile
  /usr/libexec/PlistBuddy -c "add provisioningProfileSpecifier string $MobileprovisionName" $TYInstallFile

}


# 退出和输出日志
function exitAndLogResign() {
    logcode=$1
    if [ $logcode == "1" ]; then
      echo "ipaURL":$2
    else
      echo "errorStr":$2
      exit 1
    fi


}

resignIpa -TD $1 -AK $2 -IU $3 -MFU $4 -CU $5 -CC $6 -PS $7 -AS $8

```
### Modified for suitable integrating
1. **Add parameter and alternate original path**: `-TD` temporary working folder instead of `"/Users/admin"`
2. **Remove the upload part to handle in GO**: Comment function UploadFileToInternalServer
3. **Update all paths corresponding to new parameter**

### 2. Workflow Service Integration

The iOS resigning is handled through the `IosSigningService.ProcessSigningJobFixed()` method, which implements the exact same logic as the Java version:

- **Download IPA** from the provided URL
- **Unzip and process** the iOS app bundle
- **Modify metadata** (MetaData.plist with channel code)
- **Repack IPA** with updated content
- **Upload to S3** storage
- **Send callback** with results

This maintains full feature parity with the Java version while using the standard endpoint structure.


## Testing

### Test Files

The service includes test files for iOS:

- `sample.ipa` - Sample iOS app
- `sample.p12` - Sample p12 certificate
- `sample.mobileprovision` - Sample mobileprovision

### Running Tests

```bash
# Start the server
./run-dev.sh

# In another terminal, test iOS resigning
curl -X POST http://localhost:8080/api/resign/app/resignandbuild \
  -H "Content-Type: application/json" \
  -d '{
    "platform": "ios",
    "app_url": "URL_TO_IPA_FILE",
    "des_url": "URL_TO_MOBILEPROVISION",
    "cer_id": "CERTIFICATE_ID",
    "code": "CHANNEL_CODE",
    "sign_password": "KEYCHAIN_PASSWORD",
    "alias": "CERTIFICATE_ALIAS"
  }'
```

### Test Examples

**Test Resign IPA Public:**
```bash
curl -X POST http://localhost:8080/api/resign/app/resignandbuild \
  -H "Content-Type: application/json" \
  -d '{
		"code":          "RESIGN_IPA_PUBLIC_TEST_001",
		"platform":      "ios",
		"app_key":       "com.example.testapp",
		"app_url":       "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
		"sign_password": "123456",
		"alias":         "iOSDist",
		"cer_id":        "Dummy Code Signing Cert",
		"dis_url":       "http://206.238.118.2:10181/build-signature/android_ios_files/sample.mobileprovision"
  }'
```
