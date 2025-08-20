# Project: `build-signature` - Migration from Java to Go

**Goal:** Migrate the existing Java-based application resigning service to a modern, idiomatic Go application. This plan outlines the phases, tasks, and technical considerations for the migration.
The estimated duration for this project is five weeks.

---

### **1. High-Level Migration Strategy**

The migration will be conducted in a phased approach to minimize risk and allow for iterative development and testing. The core strategy is to first replicate the existing system's behavior by creating a Go-based API and orchestration layer that calls the *same underlying shell scripts* and command-line tools. This isolates the web service migration from the complex, low-level signing logic.

Once the Go service is stable and feature-complete, we can progressively refactor the execution layer, replacing shell scripts with native Go code where it makes sense.

### **2. Proposed Go Architecture**

The new Go application will mirror the layered architecture of the original service but will leverage Go's strengths in concurrency and performance.

```text
+------------------------+
|  Clients               |
| - External System/User |----(REST API)---->+
| - Internal gRPC Client |----(gRPC API)---->|
+------------------------+                   |
                                             v
+---------------------------------------------------------------------------------+
|                           build-signature-go Pod                                |
|---------------------------------------------------------------------------------|
|                                                                                 |
|  +---------------------------------------------------------------------------+  |
|  | Go Web Service (Gin for REST, gRPC for RPC)                               |  |
|  |                                                                           |  |
|  | o Spawns Goroutine for async processing                                   |  |
|  | o Downloads App from [Cloud Storage]                                      |  |
|  | o Sends notification to [Callback URL]                                    |  |
|  +---------------------------------------------------------------------------+  |
|                                      |                                          |
|                                      | Executes Scripts via os/exec             |
|                                      v                                          |
|  +---------------------------------------------------------------------------+  |
|  | Execution Layer (Scripts & Tools)                                         |  |
|  |                                                                           |  |
|  | o Uploads Resigned App to [Cloud Storage]                                 |  |
|  +---------------------------------------------------------------------------+  |
|                                                                                 |
+---------------------------------------------------------------------------------+


+------------------------+
| CI/CD Pipeline         |
| (Jenkins/GitHub)       |
|------------------------|
| o Pulls from [Git Repo]|
| o Builds & Pushes to   |
|   [Docker Registry]    |
| o Deploys to           |
|   [build-signature-go] |
+------------------------+
```
---

### **3. Project Phases & Task Breakdown**

This project is broken down into four main phases.

#### **Phase 1: Code Analysis & Planning (Sprint 1)**

*Goal: Analyze the existing Go codebase to understand its structure and capabilities, and refine the implementation plan.*

| Task ID | Task Description | Assigned To | Status |
|---|---|---|---|
| `P1-T1` | **Analyze `internal/config`:** Document how Viper and Apollo are used for configuration. | Roo | Done |
| `P1-T2` | **Analyze `internal/router`:** Map the existing Gin router setup. | Roo | Done |
| `P1-T3` | **Analyze `internal/handler` and `internal/service`:** Determine if any business logic placeholders exist. | Roo | Done |
| `P1-T4` | **Analyze `internal/repo`:** Review the Redis setup. GORM is not used as there is no database interaction. | Roo | Done |
| `P1-T5` | **Analyze `internal/pkg/kafka`:** Understand the current Kafka producer/consumer setup. | Roo | Done |
| `P1-T6` | **Create/Update `Dockerfile`:** Design a multi-stage Dockerfile for the Go service that compiles the binary and copies necessary assets (scripts, tools).  | Roo | To Do |
| `P1-T7` | **Update CI/CD Pipeline:** Adapt the `Jenkinsfile` or create a new pipeline for building and deploying the Go service container. | Roo | To Do |

#### **Phase 2: Core Logic & Script Orchestration (Sprints 2-3)**

*Goal: Implement the business logic to orchestrate the existing shell scripts and tools, replicating the core functionality of the Java service.*

| Task ID | Task Description | Assigned To | Status |
|---|---|---|---|
| `P2-T1` | **Implement the Kafka-based asynchronous processing model.** The API handler should publish a job to a Kafka topic. A separate consumer will then execute the signing workflow. | | Done |
| `P2-T2` | Implement the S3/OSS file handling logic using the AWS SDK for Go. Create functions to download/upload application packages and certificates. | | To Do |
| `P2-T3` | Implement the orchestration logic for the **Android signing flow**. This involves calling `decompile.sh`, `repack.sh`, `rebuild.sh`, etc., using `os/exec` and passing the correct arguments. | | To Do |
| `P2-T4` | Implement the orchestration logic for the **iOS signing flow**. This involves calling `iosunzip.sh`, `ioszip.sh`, and `zsign.sh`. | | To Do |
| `P2-T5` | Implement the callback mechanism to notify client systems upon completion (success or failure). | | Done |
| `P2-T6` | Add comprehensive error handling and logging for the entire workflow, capturing output from the shell scripts. | | Done |
| `P2-T7` | Conduct integration testing to ensure the Go service produces the exact same resigned artifacts as the Java service.  | | To Do |

#### **Phase 3: Hardening & Third-Party Tools (Sprint 4)**

*Goal: Integrate the optional application hardening tools for the Android flow.*

| Task ID | Task Description | Assigned To | Status |
|---|---|---|---|
| `P3-T1` | **Refactor and Implement the Workflow Consumer:** Create a new, robust Kafka consumer that correctly processes the job step-by-step, calling the appropriate method in `workflow_service.go` for each stage. | | Done |
| `P3-T2` | **Update Domain Model for Hardening:** Add new hardening steps (`harden-custom`, `harden-legu`, `harden-wyfirm`) to the `WorkflowSteps` array in `internal/domain/resign.go`. Define constants for `FirmType` to represent each hardening option. | | To Do |
| `P3-T3` | **Implement Hardening Logic in Workflow Service:** Add new functions to `internal/service/workflow_service.go` to execute the `customfirm.sh`, `legu.sh`, and `wyfirm.sh` scripts using `os/exec`. Ensure all necessary parameters from the Java implementation are passed correctly. | | To Do |
| `P3-T4` | **Implement Conditional Routing in the Consumer:** Update the new workflow consumer to check the `FirmType` from the `ResignJob` data after the 'modify' step. Based on the value, it will publish the job to the corresponding new hardening topic (e.g., `resign-harden-custom`) or to the `resign-build` topic if no hardening is required. | | To Do |
| `P3-T5` | **Implement gRPC Interface:** Develop and expose a gRPC interface for internal, high-performance communication, running alongside the REST API. | | To Do |
| `P3-T6` | **Write Integration Tests:** Create tests that cover the different hardening paths in the workflow. Add tests for the gRPC interface to ensure it functions correctly. | | To Do |

#### **Phase 3.5: iOS Hardening & Third-Party Tools (Sprint 4)**

*Goal: Integrate the optional application hardening tools for the iOS flow.*

| Task ID | Task Description | Assigned To | Status |
|---|---|---|---|
| `P3.5-T1` | **Implement iOS Hardening Logic:** Add new functions to `internal/service/workflow_service.go` to execute the `resignIpaPublic.sh` script using `os/exec`. | | Removed - Not in Java version |
| `P3.5-T2` | **Implement Conditional Routing for iOS:** Update the workflow consumer to check for an iOS hardening request and route it to the appropriate service. | | To Do |
| `P3.5-T3` | **Write Integration Tests for iOS Hardening:** Create tests that cover the iOS hardening path in the workflow. | | To Do |

#### **Phase 4: Deployment & Go-Live (Sprint 5)**

*Goal: Deploy the new service to production and decommission the old Java service.*

| Task ID | Task Description | Assigned To | Status |
|---|---|---|---|
| `P4-T1` | Update the Kubernetes `deployment.yaml` and `service.yaml` for the new Go application.  | | To Do |
| `P4-T2` | Plan and execute the cutover from the Java service to the Go service.  | | To Do |
| `P4-T3` | Monitor the production environment closely after deployment.| |To Do |
| `P4-T4` | Decommission and archive the old Java `build-signature` project. |  | To Do |

---



### **4. Analysis Details (Phase 1)**

*   **`P1-T1: internal/config`**: The configuration is handled in a layered approach. `Viper` is used to read a local YAML file (e.g., `dev.yaml`), which provides default settings and the initial Apollo configuration. The `apollo` package then connects to the Apollo server to fetch and apply dynamic, environment-specific configurations. This allows for easy local development while maintaining centralized configuration management for deployed environments.

*   **`P1-T2: internal/router`**: The `ApiRouter` function in this package sets up all the HTTP routes using the `Gin` web framework. It defines the API endpoints, associates them with handler functions, and configures middleware like CORS and panic recovery.

*   **`P1-T3: internal/handler` and `internal/service`**: The `handler` package is responsible for parsing incoming HTTP requests, validating the data, and calling the appropriate service methods. The `service` package contains the core business logic. For example, the `resign_service.go` will contain the logic to orchestrate the shell scripts for the resigning process.

*   **`P1-T4: internal/repo`**: The `redis` sub-package handles the connection to a Redis server. It provides a simple client that can be used for caching or other purposes. As determined previously, there is no relational database interaction, so no GORM or other SQL-related code is present.

*   **`P1-T5: internal/pkg/kafka`**: This package contains a comprehensive Kafka integration using the `sarama` library. It includes:
    *   A generic producer for sending messages.
    *   A `workflow_consumer` that processes jobs through a series of steps (download, decompile, etc.).
    *   A `result_consumer` that handles the results of the jobs and triggers callbacks.
    *   This setup enables a robust, event-driven architecture for handling the long-running resigning tasks.

*   **`P1-T6: Dockerfile`**: A new multi-stage `Dockerfile` should be created for the Go application.
    *   **Build Stage:** Starts with a `golang` base image, copies the source code, and builds a statically linked binary.
    *   **Final Stage:** Starts with a minimal base image (like `alpine` or `scratch`), copies the compiled binary from the build stage, and also copies all the necessary shell scripts and third-party tools (`apktool.jar`, `zsign`, etc.) into the final image. This will create a small, efficient, and self-contained container.

*   **`P1-T7: Jenkinsfile`**: The existing `Jenkinsfile` needs to be adapted for the Go build process.
    *   The "代码编译" (Code Compilation) stage will be replaced with a `go build` command.
    *   The "构建镜像" (Build Image) stage will use the new `Dockerfile` for the Go application.
    *   The rest of the pipeline (pulling code, pushing to the registry, deploying to Kubernetes) can remain largely the same, with updated image names and tags.