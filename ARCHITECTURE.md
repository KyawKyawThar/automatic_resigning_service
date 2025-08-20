    # Project: `build-signature` - Automated Application Resigning Service

---
### **1.1. What is a "Resigning Request"?**

In the context of mobile applications, **code signing** is a critical security process. It involves digitally signing an application package (`.apk` for Android, `.ipa` for iOS) with a unique cryptographic certificate. This signature serves two main purposes:

1.  **Authenticity:** It verifies the identity of the application's author or organization.
2.  **Integrity:** It guarantees that the application's code has not been altered or corrupted since it was signed.

**Re-signing** is the process of taking an already signed application and applying a *new* signature with a *different* certificate.

A **"resigning request,"** as handled by this project, is an API call that initiates this re-signing process. This is necessary for several common business scenarios:

*   **Enterprise Distribution:** A company might need to re-sign an application with its own enterprise certificate to distribute it to employees' devices without using a public app store.
*   **White-Labeling and Customization:** A software vendor might have a generic application that they customize for different clients. This involves replacing assets like logos and configuration files, and then re-signing the app with each client's unique certificate before delivery. The `ReplaceAndrResignController` in this project is built specifically for this purpose.
*   **App Store Deployment:** A development agency might build an app for a client, and the client then needs to re-sign it with their official App Store distribution certificate before publishing it.

Therefore, a resigning request to this service is a command to take an existing application, potentially modify it, and then apply a new digital signature so it can be distributed under a new authority.

---

### **1. High-Level Architecture**

This project is a sophisticated, server-side application designed to automate the process of resigning and repackaging mobile applications (both Android APKs and iOS IPAs). It functions as a web service that accepts API requests, orchestrates a complex workflow of command-line tools and scripts, and interacts with cloud storage services to deliver the final, resigned application.

The architecture can be broken down into four primary layers:

1.  **API Layer (Spring Boot):** A Java-based web service that exposes RESTful APIs for clients to submit resigning requests. It handles request validation, security checks, and initiates the signing process.
2.  **Orchestration Layer (Java Services):** The core business logic resides here. This layer manages the entire workflow, calling the appropriate tools and scripts in sequence based on the platform (iOS/Android) and the specific request parameters.
3.  **Execution Layer (Scripts & Tools):** This layer consists of a collection of shell scripts, third-party tools (`apktool`, `zsign`), and custom-compiled native binaries. It performs the low-level tasks of unpacking, modifying, repacking, and signing the application files.
4.  **Infrastructure Layer (Kubernetes, Docker, Jenkins):** The application is designed for a modern, cloud-native environment. It is containerized using Docker, deployed and managed on a Kubernetes cluster, and built and delivered via a Jenkins CI/CD pipeline.

Here is a diagram illustrating the overall architecture:

```mermaid
graph TD
    subgraph "Client"
        A[External System/User]
    end

    subgraph "Application Infrastructure (Kubernetes Cluster)"
        subgraph "build-signature Pod"
            B[Spring Boot Application]
            C[Execution Layer: Scripts & Tools]
            B -- Executes --> C
        end
    end

    subgraph "External Services"
        D[Cloud Storage (S3/OSS)]
        E[Callback URL]
        F[Git Repository]
        G[Docker Registry]
    end

    subgraph "CI/CD Pipeline"
        H[Jenkins]
    end

    A -- API Request --> B
    B -- Downloads App from --> D
    C -- Uploads Resigned App to --> D
    B -- Sends Notification --> E
    H -- Pulls Code from --> F
    H -- Builds & Pushes Image to --> G
    H -- Deploys to --> B
```

---

### **2. Detailed Data Flow**

The application follows a clear, asynchronous data flow for processing requests. The client initiates a task and is later notified via a callback when the process is complete.

#### **2.1. Android Resigning & Repackaging Flow**

The Android process is complex, involving decompilation and optional third-party code hardening.

```mermaid
sequenceDiagram
    participant Client
    participant API (ResignAndbuildController)
    participant Service (ResignAndbuildServiceImpl)
    participant Tools (Scripts/apktool/aapt)
    participant S3 [Cloud Storage (S3/OSS)]
    participant Callback

    Client->>+API: POST /app/resignandbuild (JSON payload)
    API->>API: Verify request signature
    API->>+Service: resignAndroidbuild(signatureVo)
    Service->>+S3: Download original APK
    Service->>+S3: Download signing certificate (.keystore)
    S3-->>-Service: Files downloaded
    Service->>+Tools: 1. Decompile APK (apktool d)
    Tools-->>-Service: Decompiled files
    Service->>+Tools: 2. Modify AndroidManifest.xml, resources, etc.
    Tools-->>-Service: Modifications complete
    Service->>+Tools: 3. Repackage APK (apktool b)
    Tools-->>-Service: New unsigned APK
    Service->>Service: Check for optional hardening (Tianyu/Wangyi)
    alt Optional Hardening
        Service->>+Tools: 4a. Sign the APK (apksigner)
        Tools-->>-Service: Signed APK
        Service->>+Tools: 4b. Apply hardening tool
        Tools-->>-Service: Hardened APK
        Service->>+Tools: 4c. Re-sign the hardened APK (apksigner)
        Tools-->>-Service: Final signed APK
    else No Hardening
        Service->>+Tools: 4. Sign the new APK (apksigner)
        Tools-->>-Service: Final signed APK
    end
    Service->>+Tools: 5. Verify signature
    Tools-->>-Service: Verification successful
    Service->>+S3: Upload final, resigned APK
    S3-->>-Service: Upload complete
    Service->>+Callback: POST (status: success, download_url)
    Callback-->>-Service: OK
    Service-->>-API: Returns immediately (200 OK)
    API-->>-Client: 200 OK
```

#### **2.2. iOS Resigning & Repackaging Flow**

The iOS process focuses on replacing assets and re-signing with a new certificate and provisioning profile using the custom `zsign` tool.

```mermaid
sequenceDiagram
    participant Client
    participant API (ReplaceAndrResignController)
    participant Service (ReplaceAndResignServiceImpl)
    participant Tools (Scripts/unzip/zip/zsign)
    participant S3 [Cloud Storage (S3/OSS)]
    participant Callback

    Client->>+API: POST /replaceandresign/ios (JSON payload)
    API->>+Service: replaceResignIosbuild(resignVO)
    Service->>+S3: Download original IPA
    Service->>+S3: Download resource bundle (.zip)
    Service->>+S3: Download signing assets (.p12, .mobileprovision)
    S3-->>-Service: Files downloaded
    Service->>+Tools: 1. Unzip IPA
    Tools-->>-Service: Unzipped Payload/
    Service->>+Tools: 2. Unzip and replace resources in Payload/*.app
    Tools-->>-Service: Resources replaced
    Service->>+Tools: 3. Modify Info.plist (version, bundle ID, etc.)
    Tools-->>-Service: Info.plist updated
    Service->>+Tools: 4. Zip the Payload/ directory into a new IPA
    Tools-->>-Service: New unsigned IPA
    Service->>+Tools: 5. Re-sign the IPA (zsign)
    Tools-->>-Service: Final signed IPA
    Service->>+S3: Upload final, resigned IPA
    S3-->>-Service: Upload complete
    Service->>+Callback: POST (status: success, download_url)
    Callback-->>-Service: OK
    Service-->>-API: Returns immediately (200 OK)
    API-->>-Client: 200 OK
---

### **3. Additional Architectural Components**

#### **3.1. Test Endpoint**

The `ResignAndbuildController` includes a test endpoint at `/app/test/resignandbuild` that bypasses the request signature verification. This endpoint is likely used for development and testing purposes, but it should be disabled or protected in a production environment to prevent unauthorized access.

#### **3.2. Configuration Management**

The application uses Spring Profiles to manage environment-specific configurations. The active profile is set in the `application.yml` file, and profile-specific settings are defined in `application-{profile}.yml` files (e.g., `application-dev.yml`, `application-prod.yml`). This allows the application to be easily configured for different deployment environments.

#### **3.3. Security and Error Handling**

*   **Request Signature Verification:** The primary security mechanism is the verification of a digital signature on incoming requests to the `/app/resignandbuild` endpoint. This ensures that requests are authentic and have not been tampered with.
*   **Authority Interceptor:** An `AuthorityInterceptor` is configured, but it does not currently implement any authorization logic. This may be a placeholder for future security enhancements.
*   **Global Exception Handler:** A `GlobalExceptionHandler` is in place to catch unhandled exceptions and return standardized error responses to the client. This improves the robustness and predictability of the API.