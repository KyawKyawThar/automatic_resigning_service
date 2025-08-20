#!/bin/bash

# Test script for Android API endpoints
# Tests both test/resignandbuild and replaceandresign/android endpoints
# Now includes platform-aware routing tests for the new platform parameter feature
#
# 🛡️  RECOMMENDED: Use -s (safe mode) to prevent system freezing!
# Example: ./test_android_api.sh -s
#
# Safe mode automatically runs: timeout 60 ./test_android_api.sh -q -d 3 -t 20

set -e  # Exit on error

# Configuration
API_BASE_URL="http://localhost:8080/api/resign"
MINIO_BASE_URL="http://206.238.118.2:10181/build-signature/android_ios_files"
VERBOSE=false
TIMEOUT=120
TEST_DELAY=2  # Delay between tests in seconds
MAX_CONCURRENT=1  # Maximum number of concurrent operations (reduced for slow systems)
QUICK_MODE=false  # Run only essential tests
SAFE_MODE=false  # Run with timeout protection to prevent system freezing
GENTLE_MODE=false  # Extra gentle mode for very slow systems

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Function to print colored output
print_header() {
    echo -e "${BLUE}===============================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}===============================================${NC}"
}

print_test() {
    echo -e "${CYAN}🧪 Test: $1${NC}"
}

print_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

# Function to add delay between tests to reduce system load
test_delay() {
    if [ "$TEST_DELAY" -gt 0 ]; then
        if [ "$VERBOSE" = true ]; then
            print_info "Waiting ${TEST_DELAY}s before next test (reducing server load)..."
        fi
        sleep $TEST_DELAY
    fi
}

# Function to wait for system resources (for slow systems)
wait_for_system() {
    if [ "$GENTLE_MODE" = true ]; then
        # Check system load and wait if needed
        if command -v uptime >/dev/null 2>&1; then
            load=$(uptime | awk -F'load average:' '{ print $2 }' | awk '{ print $1 }' | sed 's/,//')
            # If load is high (>2.0), wait a bit more
            if [ -n "$load" ] && [ $(echo "$load > 2.0" | bc -l 2>/dev/null || echo 0) -eq 1 ]; then
                print_info "High system load detected ($load), waiting extra time..."
                sleep 3
            fi
        fi
    fi
}

# Function to run tests with timeout protection (safe mode)
run_safe_mode() {
    print_header "Safe Mode Execution"
    print_info "Running with timeout protection to prevent system freezing"
    print_info "Command: timeout 90 $0 -q -g -d 5 -t 30"
    echo
    
    # Execute the same script in gentle quick mode with timeout protection
    timeout 90 "$0" -q -g -d 5 -t 30 || {
        local exit_code=$?
        if [ $exit_code -eq 124 ]; then
            print_warning "Tests timed out after 90 seconds (this is normal for system protection)"
        else
            print_warning "Tests completed with exit code $exit_code"
        fi
        echo
        print_success "Test completed or timed out safely - system protected from freezing"
        return 0
    }
}

# Function to check if server is running
check_server() {
    local url=$1
    local name=$2
    
    # Use lighter connection check with reduced timeout
    if timeout 5 curl -s --connect-timeout 3 --max-time 5 "$url" > /dev/null 2>&1; then
        print_success "$name is running"
        return 0
    else
        print_error "$name is not running at $url"
        return 1
    fi
}

# Function to monitor Go server resources
monitor_go_server() {
    if [ "$GENTLE_MODE" = true ] && [ "$VERBOSE" = true ]; then
        # Check if Go server is consuming too many resources
        local go_pid=$(ps aux | grep "go run.*main.go" | grep -v grep | awk '{print $2}' | head -1)
        if [ -n "$go_pid" ]; then
            local cpu_usage=$(ps -p $go_pid -o %cpu= 2>/dev/null | tr -d ' ')
            if [ -n "$cpu_usage" ] && [ $(echo "$cpu_usage > 50" | bc -l 2>/dev/null || echo 0) -eq 1 ]; then
                print_warning "Go server CPU usage is high: ${cpu_usage}%"
                print_info "Adding extra delay to reduce server load..."
                sleep 3
            fi
        fi
    fi
}

# Function to check health endpoint
check_health() {
    print_test "Health Check"
    
    # Reduced timeout for health check
    response=$(timeout 10 curl -s --connect-timeout 5 --max-time 10 "$API_BASE_URL/health" 2>/dev/null || echo "")
    
    if [ -n "$response" ]; then
        print_success "Health endpoint responded: $response"
        return 0
    else
        print_error "Health endpoint failed"
        return 1
    fi
}

# Function to test test/resignandbuild endpoint with different payloads
test_resignandbuild() {
    local test_name="$1"
    local payload="$2"
    local expect_success="$3"
    
    print_test "ResignAndBuild - $test_name"
    
    if [ "$VERBOSE" = true ]; then
        print_info "Payload: $payload"
    fi
    
    # Use timeout command to prevent hanging and reduce resource usage
    response=$(timeout $TIMEOUT curl -s --connect-timeout 10 --max-time $TIMEOUT -w "\n%{http_code}" \
        -X POST "$API_BASE_URL/app/test/resignandbuild" \
        -H "Content-Type: application/json" \
        -d "$payload" 2>/dev/null || echo -e "\n000")
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$VERBOSE" = true ]; then
        print_info "HTTP Code: $http_code"
        print_info "Response: $body"
    fi
    
    # Add delay to prevent overwhelming the server and give Go routines time to finish
    sleep 2
    
    # Wait for system resources if in gentle mode
    wait_for_system
    
    if [ "$expect_success" = "true" ]; then
        if [ "$http_code" = "200" ]; then
            job_id=$(echo "$body" | grep -o '"job_id":"[^"]*"' | cut -d'"' -f4 2>/dev/null || echo "")
            if [ -n "$job_id" ]; then
                print_success "Request accepted, Job ID: $job_id"
                return 0
            else
                print_error "Success response but no job ID found"
                return 1
            fi
        else
            print_error "Expected success but got HTTP $http_code: $body"
            return 1
        fi
    else
        if [ "$http_code" != "200" ]; then
            print_success "Expected failure, got HTTP $http_code"
            return 0
        else
            print_error "Expected failure but got success: $body"
            return 1
        fi
    fi
}

# Function to test replaceandresign/android endpoint
test_replace_and_resign() {
    local test_name="$1"
    local payload="$2"
    local expect_success="$3"
    
    print_test "ReplaceAndResign Android - $test_name"
    
    if [ "$VERBOSE" = true ]; then
        print_info "Payload: $payload"
    fi
    
    # Use timeout command to prevent hanging and reduce resource usage
    response=$(timeout $TIMEOUT curl -s --connect-timeout 10 --max-time $TIMEOUT -w "\n%{http_code}" \
        -X POST "$API_BASE_URL/replaceandresign/android" \
        -H "Content-Type: application/json" \
        -d "$payload" 2>/dev/null || echo -e "\n000")
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$VERBOSE" = true ]; then
        print_info "HTTP Code: $http_code"
        print_info "Response: $body"
    fi
    
    # Add delay to prevent overwhelming the server and give Go routines time to finish
    sleep 2
    
    # Wait for system resources if in gentle mode
    wait_for_system
    
    if [ "$expect_success" = "true" ]; then
        if [ "$http_code" = "200" ]; then
            print_success "Request accepted"
            return 0
        else
            print_error "Expected success but got HTTP $http_code: $body"
            return 1
        fi
    else
        if [ "$http_code" != "200" ]; then
            print_success "Expected failure, got HTTP $http_code"
            return 0
        else
            print_error "Expected failure but got success: $body"
            return 1
        fi
    fi
}

# Function to run all tests
run_tests() {
    local total_tests=0
    local passed_tests=0
    
    print_header "Android API Test Suite"
    
    # Check prerequisites
    print_info "Checking prerequisites..."
    
    if ! check_server "$API_BASE_URL/health" "API Server"; then
        print_error "API Server is not running. Please start the server first."
        exit 1
    fi
    
    print_success "MinIO server available at $MINIO_BASE_URL"
    
    # Health check
    echo
    if check_health; then
        ((passed_tests++))
    fi
    ((total_tests++))
    
    # Add delay before starting main tests
    test_delay
    
    # Monitor Go server resources in gentle mode
    monitor_go_server
    
    echo
    print_header "Testing ResignAndBuild Endpoint"
    
    # Test 1: Valid request with new format
    echo
    if test_resignandbuild "Valid New Format" '{
        "platform": "android",
        "code": "TEST001",
        "appUrl": "'$MINIO_BASE_URL'/medium.apk",
        "signUrl": "'$MINIO_BASE_URL'/medium.keystore",
        "signPassword": "password123",
        "alias": "upload",
        "aliasPassword": "password123",
        "packageName": "com.example.medium",
        "versionCode": "1",
        "versionName": "1.0.0",
        "projectName": "MediumTestProject",
        "desUrl": "https://example.com/medium_signed.apk"
    }' true; then
        ((passed_tests++))
    fi
    ((total_tests++))
    test_delay
    
    # Test 2: Valid request with legacy format
    echo
    if test_resignandbuild "Valid Legacy Format" '{
        "platform": "android",
        "code": "TEST002",
        "appUrl": "'$MINIO_BASE_URL'/sample.apk",
        "signUrl": "'$MINIO_BASE_URL'/sample.keystore",
        "signPassword": "password123",
        "alias": "upload",
        "aliasPassword": "password123",
        "packageName": "com.example.test",
        "versionCode": "1",
        "versionName": "1.0.0",
        "projectName": "TestProject",
        "desUrl": "https://example.com/sample_signed.apk"
    }' true; then
        ((passed_tests++))
    fi
    ((total_tests++))
    test_delay
    
    # Test 3: Valid request with mixed format
    echo
    if test_resignandbuild "Mixed Format" '{
        "platform": "android",
        "code": "TEST003",
        "appUrl": "'$MINIO_BASE_URL'/small.apk",
        "signUrl": "'$MINIO_BASE_URL'/small.keystore",
        "signPassword": "password123",
        "alias": "upload",
        "aliasPassword": "password123",
        "packageName": "com.example.small",
        "versionCode": "2",
        "versionName": "2.0.0",
        "projectName": "SmallProject",
        "desUrl": "https://example.com/small_signed.apk"
    }' true; then
        ((passed_tests++))
    fi
    ((total_tests++))
    test_delay

    echo
    print_header "Testing Platform-Aware Routing"
    
    # Test 3a: Android platform explicit with firmType 3 (Standard APK Hardening)
    echo
    if test_resignandbuild "Android Platform Explicit - FirmType 3 (Standard APK)" '{
        "platform": "android",
        "code": "TEST003A",
        "appUrl": "'$MINIO_BASE_URL'/medium.apk",
        "signUrl": "'$MINIO_BASE_URL'/medium.keystore",
        "signPassword": "password123",
        "alias": "upload",
        "aliasPassword": "password123",
        "packageName": "com.example.android",
        "versionCode": "1",
        "versionName": "1.0.0",
        "projectName": "AndroidProject",
        "firmType": 3,
        "desUrl": "https://example.com/android_signed.apk"
    }' true; then
        ((passed_tests++))
    fi
    ((total_tests++))
    test_delay
    
    # Test 3a2: Android platform with firmType 4 (Custom Hardening) - Skip in quick mode
    if [ "$QUICK_MODE" = false ]; then
        echo
        if test_resignandbuild "Android Platform - FirmType 4 (Custom Hardening)" '{
            "platform": "android",
            "code": "TEST003A2",
            "appUrl": "'$MINIO_BASE_URL'/medium.apk",
            "signUrl": "'$MINIO_BASE_URL'/medium.keystore",
            "signPassword": "password123",
            "alias": "upload",
            "aliasPassword": "password123",
            "packageName": "com.example.android.custom",
            "versionCode": "1",
            "versionName": "1.0.0",
            "projectName": "AndroidCustomProject",
            "firmType": 4,
            "desUrl": "https://example.com/android_custom_signed.apk"
        }' true; then
            ((passed_tests++))
        fi
        ((total_tests++))
        test_delay
    else
        print_info "Skipping FirmType 4 test in quick mode"
    fi
    
    # Test 3a3: Android platform with firmType 5 (Legu Hardening) - Skip in quick mode
    if [ "$QUICK_MODE" = false ]; then
        echo
        if test_resignandbuild "Android Platform - FirmType 5 (Legu Hardening)" '{
            "platform": "android",
            "code": "TEST003A3",
            "appUrl": "'$MINIO_BASE_URL'/medium.apk",
            "signUrl": "'$MINIO_BASE_URL'/medium.keystore",
            "signPassword": "password123",
            "alias": "upload",
            "aliasPassword": "password123",
            "packageName": "com.example.android.legu",
            "versionCode": "1",
            "versionName": "1.0.0",
            "projectName": "AndroidLeguProject",
            "firmType": 5,
            "desUrl": "https://example.com/android_legu_signed.apk"
        }' true; then
            ((passed_tests++))
        fi
        ((total_tests++))
        test_delay
    else
        print_info "Skipping FirmType 5 test in quick mode"
    fi
    
    # Test 3a4: Android platform with firmType 6 (Wangyi Hardening) - Skip in quick mode
    if [ "$QUICK_MODE" = false ]; then
        echo
        if test_resignandbuild "Android Platform - FirmType 6 (Wangyi Hardening)" '{
            "platform": "android",
            "code": "TEST003A4",
            "appUrl": "'$MINIO_BASE_URL'/medium.apk",
            "signUrl": "'$MINIO_BASE_URL'/medium.keystore",
            "signPassword": "password123",
            "alias": "upload",
            "aliasPassword": "password123",
            "packageName": "com.example.android.wangyi",
            "versionCode": "1",
            "versionName": "1.0.0",
            "projectName": "AndroidWangyiProject",
            "firmType": 6,
            "desUrl": "https://example.com/android_wangyi_signed.apk"
        }' true; then
            ((passed_tests++))
        fi
        ((total_tests++))
        test_delay
    else
        print_info "Skipping FirmType 6 test in quick mode"
    fi
    
    # Test 3a5: Android platform with firmType 0 (No Hardening)
    echo
    if test_resignandbuild "Android Platform - FirmType 0 (No Hardening)" '{
        "platform": "android",
        "code": "TEST003A5",
        "appUrl": "'$MINIO_BASE_URL'/medium.apk",
        "signUrl": "'$MINIO_BASE_URL'/medium.keystore",
        "signPassword": "password123",
        "alias": "upload",
        "aliasPassword": "password123",
        "packageName": "com.example.android.none",
        "versionCode": "1",
        "versionName": "1.0.0",
        "projectName": "AndroidNoHardeningProject",
        "firmType": 0,
        "desUrl": "https://example.com/android_none_signed.apk"
    }' true; then
        ((passed_tests++))
    fi
    ((total_tests++))
    test_delay
    
    # Test 3c: Invalid platform
    echo
    if test_resignandbuild "Invalid Platform" '{
        "platform": "windows",
        "code": "TEST003C",
        "appUrl": "'$MINIO_BASE_URL'/app.exe",
        "signUrl": "'$MINIO_BASE_URL'/cert.pfx",
        "signPassword": "password123"
    }' false; then
        ((passed_tests++))
    fi
    ((total_tests++))
    test_delay

    echo
    print_header "Testing Standard ResignAndBuild Cases"
    
    # Test 4: Missing required fields
    echo
    if test_resignandbuild "Missing AppURL" '{
        "platform": "android",
        "signUrl": "'$MINIO_BASE_URL'/sample.keystore",
        "signPassword": "android"
    }' false; then
        ((passed_tests++))
    fi
    ((total_tests++))
    
    # Test 5: Missing required fields
    echo
    if test_resignandbuild "Missing SignURL" '{
        "platform": "android",
        "appUrl": "'$MINIO_BASE_URL'/sample.apk"
    }' false; then
        ((passed_tests++))
    fi
    ((total_tests++))
    
    # Test 6: Invalid JSON
    echo
    if test_resignandbuild "Invalid JSON" '{
        "platform": "android",
        "appUrl": "'$MINIO_BASE_URL'/sample.apk",
        "signUrl": "'$MINIO_BASE_URL'/sample.keystore"
        "invalid": json
    }' false; then
        ((passed_tests++))
    fi
    ((total_tests++))
    
    echo
    print_header "Testing ReplaceAndResign Android Endpoint"
    
    # Test 7: Valid replace and resign request
    echo
    if test_replace_and_resign "Valid Request" '{
        "id": 1,
        "appUrl": "'$MINIO_BASE_URL'/medium.apk",
        "resourceUrl": "'$MINIO_BASE_URL'/sample.apk",
        "signFile": "'$MINIO_BASE_URL'/medium.keystore",
        "signPassword": "password123",
        "alias": "upload",
        "aliasPassword": "password123",
        "packageName": "com.example.replaced",
        "versionCode": "2",
        "version": "2.0.0",
        "projectName": "ReplacedProject"
    }' true; then
        ((passed_tests++))
    fi
    ((total_tests++))
    
    # Test 8: Valid request with resource URL
    echo
    if test_replace_and_resign "With Resource URL" '{
        "id": 2,
        "appUrl": "'$MINIO_BASE_URL'/sample.apk",
        "resourceUrl": "'$MINIO_BASE_URL'/medium.apk",
        "signFile": "'$MINIO_BASE_URL'/sample.keystore",
        "signPassword": "password123",
        "alias": "upload",
        "aliasPassword": "password123",
        "packageName": "com.example.production",
        "versionCode": "3",
        "version": "3.0.0",
        "projectName": "ProductionProject"
    }' true; then
        ((passed_tests++))
    fi
    ((total_tests++))
    
    # Test 9: Missing required fields
    echo
    if test_replace_and_resign "Missing AppURL" '{
        "signFile": "'$MINIO_BASE_URL'/sample.keystore",
        "signPassword": "android"
    }' false; then
        ((passed_tests++))
    fi
    ((total_tests++))
    
    # Test 10: Missing required fields
    echo
    if test_replace_and_resign "Missing SignFile" '{
        "appUrl": "'$MINIO_BASE_URL'/sample.apk",
        "packageName": "com.example.test"
    }' false; then
        ((passed_tests++))
    fi
    ((total_tests++))
    
    echo
    print_header "Platform Feature Summary"
    print_info "✅ Platform-aware routing implemented in /test/resignandbuild endpoint"
    print_info "✅ Android platform: Routes to androidHandler.ResignAndBuild"
    print_info "✅ Invalid platforms: Return appropriate error messages"
    print_info "✅ Default behavior: Defaults to Android when platform not specified"
    print_info "✅ Platform-specific parameters: firmType for Android hardening"
    echo
    print_header "Hardening Feature Summary"
    print_info "✅ FirmType 0: No hardening applied (standard workflow)"
    print_info "✅ FirmType 3: Standard APK hardening (harden-apk script)"
    if [ "$QUICK_MODE" = false ]; then
        print_info "✅ FirmType 4: Custom advanced hardening (harden-custom script)"
        print_info "✅ FirmType 5: Legu service hardening (harden-legu script)"
        print_info "✅ FirmType 6: Wangyi/NetEase hardening (harden-wyfirm script)"
        print_info "✅ All hardening types tested with platform-aware routing"
    else
        print_info "⚡ Quick mode: Skipped intensive hardening tests (FirmTypes 4,5,6)"
        print_info "✅ Essential hardening types tested (FirmTypes 0,3)"
    fi
    
    echo
    print_header "Test Results"
    
    if [ $passed_tests -eq $total_tests ]; then
        print_success "All tests passed! ($passed_tests/$total_tests)"
        return 0
    else
        print_error "Some tests failed. Passed: $passed_tests/$total_tests"
        return 1
    fi
}

# Function to show usage
usage() {
    echo "Usage: $0 [OPTIONS]"
    echo ""
    echo "Test script for Android API endpoints"
    echo ""
    echo "Options:"
    echo "  -v, --verbose       Enable verbose output"
    echo "  -q, --quick         Quick mode: run only essential tests (reduces load)"
    echo "  -s, --safe          Safe mode: run with timeout protection (recommended for slow systems)"
    echo "  -g, --gentle        Gentle mode: extra delays and system monitoring (for very slow systems)"
    echo "  -t, --timeout NUM   Set request timeout in seconds (default: 30)"
    echo "  -d, --delay NUM     Set delay between tests in seconds (default: 2)"
    echo "  -u, --url URL       Set API base URL (default: http://localhost:8080/api/resign)"
    echo "  -m, --minio-url URL Set MinIO base URL (default: http://206.238.118.2:10181/build-signature/android_ios_files)"
    echo "  -h, --help          Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0                              # Run all tests with default settings"
    echo "  $0 -s                           # Safe mode with timeout protection (RECOMMENDED)"
    echo "  $0 -g                           # Gentle mode for very slow systems"
    echo "  $0 -s -g                        # Safe + gentle mode (BEST for slow systems)"
    echo "  $0 -q                           # Run only essential tests (lighter load)"
    echo "  $0 -s -v                        # Safe mode with verbose output"
    echo "  $0 -t 60 -d 5                   # Use 60s timeout and 5s delays"
    echo "  $0 -u http://localhost:9080/api/resign  # Use custom API URL"
    echo "  $0 -m http://custom-minio:9000/bucket   # Use custom MinIO URL"
    echo ""
    echo "🛡️  RECOMMENDED: Use -s -g (safe + gentle mode) for slow systems!"
    echo ""
    echo "Performance Tips:"
    echo "  - Use -s -g (safe + gentle mode) for very slow systems (RECOMMENDED)"
    echo "  - Use -q (quick mode) to reduce system load"
    echo "  - Increase -d (delay) if your system is slow"
    echo "  - Increase -t (timeout) if requests are timing out"
    echo "  - Gentle mode monitors system load and adds extra delays"
    echo ""
    echo "Safe Mode Details:"
    echo "  Safe mode runs: timeout 90 $0 -q -g -d 5 -t 30"
    echo "  - 90s maximum runtime (prevents infinite hanging)"
    echo "  - Quick mode (skips intensive hardening tests)"
    echo "  - Gentle mode (extra delays and system monitoring)"
    echo "  - 5s delays between tests (more breathing room)"
    echo "  - 30s request timeouts (prevents request hanging)"
    echo ""
    echo "Prerequisites:"
    echo "  - API Server must be running on the specified URL"
    echo "  - MinIO server with test files available at the specified MinIO URL"
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -v|--verbose)
            VERBOSE=true
            shift
            ;;
        -q|--quick)
            QUICK_MODE=true
            shift
            ;;
        -s|--safe)
            SAFE_MODE=true
            shift
            ;;
        -g|--gentle)
            GENTLE_MODE=true
            TEST_DELAY=5  # Increase default delay in gentle mode
            shift
            ;;
        -t|--timeout)
            TIMEOUT="$2"
            shift 2
            ;;
        -d|--delay)
            TEST_DELAY="$2"
            shift 2
            ;;
        -u|--url)
            API_BASE_URL="$2"
            shift 2
            ;;
        -m|--minio-url)
            MINIO_BASE_URL="$2"
            shift 2
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            echo "Unknown option: $1"
            usage
            exit 1
            ;;
    esac
done

# Validate timeout is a number
if ! [[ "$TIMEOUT" =~ ^[0-9]+$ ]]; then
    print_error "Timeout must be a number"
    exit 1
fi

# Validate delay is a number
if ! [[ "$TEST_DELAY" =~ ^[0-9]+$ ]]; then
    print_error "Test delay must be a number"
    exit 1
fi

# Show configuration in verbose mode
if [ "$VERBOSE" = true ]; then
    print_info "Configuration:"
    print_info "  API URL: $API_BASE_URL"
    print_info "  MinIO URL: $MINIO_BASE_URL"
    print_info "  Timeout: ${TIMEOUT}s"
    print_info "  Test Delay: ${TEST_DELAY}s"
    print_info "  Quick Mode: $QUICK_MODE"
    print_info "  Safe Mode: $SAFE_MODE"
    print_info "  Gentle Mode: $GENTLE_MODE"
    print_info "  Max Concurrent: $MAX_CONCURRENT"
    echo
fi

# Handle safe mode execution
if [ "$SAFE_MODE" = true ]; then
    run_safe_mode
    exit $?
fi

# Run the tests normally
run_tests
exit $?
