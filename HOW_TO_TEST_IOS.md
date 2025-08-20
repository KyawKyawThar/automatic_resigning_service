# How to Test the iOS Signing Process

This guide explains how to test the iOS signing functionality. You can test with dummy certificates to verify the process, or use your own Apple Developer credentials to create an installable `.ipa` file.

## Part 1: Testing with Dummy Certificates

This method uses dummy data to verify that the signing workflow is functioning correctly. The resulting `.ipa` will **not** be installable on a device.

### 1. Start the Main Application

First, ensure the `buildSignature-go` service is running.

```bash
./run-dev.sh
```

This starts the server on port `8080`.

### 2. Test iOS Resigning

In a **new terminal**, test the iOS resigning endpoint:

You can test iOS resigning using the standard endpoint:

```bash
curl -X POST http://localhost:8080/api/resign/app/resignandbuild \
  -H "Content-Type: application/json" \
  -d '{
    "platform": "ios",
    "app_url": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
    "des_url": "http://206.238.118.2:10181/build-signature/android_ios_files/sample.mobileprovision",
    "cer_id": "Dummy Code Signing Cert",
    "code": "TEST_CHANNEL",
    "sign_password": "123456",
    "alias": "iOSDist"
  }'
```

You will see output in the service logs indicating the signing steps are being executed.

---

## Part 2: Signing with Your Own Developer Certificate

To create an `.ipa` file that can be installed on your iPhone, you must use your own valid Apple Developer certificate and a provisioning profile that includes your device's UDID.

### 1. Prerequisites

*   **Apple Developer Account**: Required to create certificates and provisioning profiles.
*   **Certificate and Key**: Your signing certificate and private key must be installed in your **login keychain** on your Mac.
*   **Provisioning Profile**: A `.mobileprovision` file that includes your certificate and your test device's UDID.
*   **App-Specific Password**: If you have two-factor authentication enabled on your Apple ID, you may need an app-specific password for the script to unlock the keychain.

### 2. Prepare Your Files

1.  **Place your `.mobileprovision` file** in the `tests/test_files/` directory. For this example, let's name it `my_profile.mobileprovision`.
2.  **Ensure your signing certificate** is in your Mac's keychain. You can verify this by opening the "Keychain Access" application.

### 3. Test with Your Own Credentials

To test with your own Apple Developer credentials, modify the curl command with your specific details.

Find this section:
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
  }' | jq '.'
```

And change it to use your information:

*   `sign_password`: Your Mac's login password (or app-specific password) to unlock the keychain.
*   `alias`: The "Common Name" of your certificate as it appears in Keychain Access.
*   `cer_id`: The same "Common Name" of your certificate.
*   `dis_url`: The URL to your provisioning profile.

**Example using real data:**

```bash
curl -X POST http://localhost:8080/api/resign/app/resignandbuild \
  -H "Content-Type: application/json" \
  -d '{
		"code":          "MY_REAL_SIGNING_TEST",
		"platform":      "ios",
		"app_key":       "com.yourcompany.yourapp",
		"app_url":       "http://206.238.118.2:10181/build-signature/android_ios_files/sample.ipa",
		"sign_password": "YOUR_KEYCHAIN_PASSWORD",
		"alias":         "Apple Development: Your Name (XXXXXXXXXX)",
		"cer_id":        "Apple Development: Your Name (XXXXXXXXXX)",
		"dis_url":       "http://206.238.118.2:10181/build-signature/android_ios_files/my_profile.mobileprovision"
  }' | jq '.'
```

### 4. Run the Test and Find Your IPA

Execute the modified curl command:

The script will now use your real credentials to sign the app. **The exact path to the signed `.ipa` file will be printed in the script's output.**

### 5. Where to Find the Signed IPA File

The signed `.ipa` file is located in a temporary directory created for each job. The path structure is as follows:

**`tmp/dev/app/<TIMESTAMP>/<ipa_name>.ipa`**

*   **`tmp/dev/app/`**: This is the base directory for temporary application files when running in a local development environment.
*   **`<TIMESTAMP>`**: A sub-directory named with the Unix timestamp of when the job was started (e.g., `1678886400`).
*   **`<ipa_name>.ipa`**: The final, signed IPA file.

For example: `tmp/dev/app/1678886400/sample.ipa`

### 6. Install the App on Your iPhone

1.  **Navigate to the path** provided in the script's output to find your signed `.ipa` file.
2.  **Use Apple Configurator or Xcode** to install the `.ipa` file onto your connected iPhone.
    *   **Xcode**: Open the "Devices and Simulators" window (`Window > Devices and Simulators`), select your device, and drag the `.ipa` file into the "Installed Apps" section.
    *   **Apple Configurator**: Connect your device, select it, and drag the `.ipa` file onto the device view.

The app should now be installed on your iPhone.