#!/bin/bash

# Parameters: $1=buildtoolpath, $2=apkPath, $3=logPath
BUILDTOOL_PATH="$1"
APK_PATH="$2" 
LOG_PATH="$3"

# Determine the correct apktool.jar path for both Docker and local environments
if [ -f "/app/thrid/apktool.jar" ]; then
    # Running in Docker container
    APKTOOL_PATH="/app/thrid/apktool.jar"
else
    # Find apktool.jar relative to the script location first (for local development)
    SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
    PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
    if [ -f "$PROJECT_ROOT/thrid/apktool.jar" ]; then
        APKTOOL_PATH="$PROJECT_ROOT/thrid/apktool.jar"
    elif [ -n "$BUILDTOOL_PATH" ] && [ -f "$BUILDTOOL_PATH/thrid/apktool.jar" ]; then
        # Use buildtoolpath as fallback
        APKTOOL_PATH="$BUILDTOOL_PATH/thrid/apktool.jar"
    else
        # Default fallback
        APKTOOL_PATH="$PROJECT_ROOT/thrid/apktool.jar"
    fi
fi

# Debug: Log the paths passed from Go service
echo "$(date '+%Y-%m-%d'):DEBUG: BUILDTOOL_PATH=$BUILDTOOL_PATH" >> "$3" 2>&1
echo "$(date '+%Y-%m-%d'):DEBUG: APKTOOL_PATH=$APKTOOL_PATH" >> "$3" 2>&1

FILE="$3"

# Check if apktool.jar exists
if [ ! -f "$APKTOOL_PATH" ]; then
    echo "$(date '+%Y-%m-%d'):Error: apktool.jar not found at $APKTOOL_PATH" >> "$FILE" 2>&1
    exit 1
fi

# Create a temporary directory for verification decompilation
TEMP_VERIFY_DIR=$(mktemp -d -t "apk_verify_XXXXXX")

# Ensure we clean up the temp directory when the script exits
trap "rm -rf '$TEMP_VERIFY_DIR'" EXIT

# Convert relative APK path to absolute path before changing directories
# Debug: Log the original APK path
echo "$(date '+%Y-%m-%d'):DEBUG: Original APK_PATH=$APK_PATH" >> "$FILE" 2>&1

# Store original working directory
ORIGINAL_DIR="$(pwd)"
echo "$(date '+%Y-%m-%d'):DEBUG: Original working directory=$ORIGINAL_DIR" >> "$FILE" 2>&1

# Convert relative path to absolute path BEFORE changing directories
if [[ ! "$APK_PATH" = /* ]]; then
    # If APK_PATH is relative, make it absolute
    if [ -n "$BUILDTOOL_PATH" ] && [ -f "$BUILDTOOL_PATH/$APK_PATH" ]; then
        APK_PATH="$BUILDTOOL_PATH/$APK_PATH"
    elif [ -f "$ORIGINAL_DIR/$APK_PATH" ]; then
        APK_PATH="$ORIGINAL_DIR/$APK_PATH"
    else
        # Try to find the file in current directory
        APK_PATH="$(pwd)/$APK_PATH"
    fi
fi

# Debug: Log the resolved APK path
echo "$(date '+%Y-%m-%d'):DEBUG: Resolved APK_PATH=$APK_PATH" >> "$FILE" 2>&1

# Force absolute path resolution using realpath if available, otherwise manual resolution
if command -v realpath >/dev/null 2>&1; then
    APK_PATH="$(realpath "$APK_PATH" 2>/dev/null)" || {
        echo "$(date '+%Y-%m-%d'):DEBUG: realpath failed, using manual resolution" >> "$FILE" 2>&1
        APK_PATH="$(cd "$(dirname "$APK_PATH")" 2>/dev/null && pwd)/$(basename "$APK_PATH")" 2>/dev/null || APK_PATH="$APK_PATH"
    }
else
    # Manual absolute path resolution
    if [[ ! "$APK_PATH" = /* ]]; then
        APK_PATH="$(cd "$(dirname "$APK_PATH")" 2>/dev/null && pwd)/$(basename "$APK_PATH")" 2>/dev/null || APK_PATH="$ORIGINAL_DIR/$APK_PATH"
    fi
fi

# Debug: Log the final absolute APK path
echo "$(date '+%Y-%m-%d'):DEBUG: Final absolute APK_PATH=$APK_PATH" >> "$FILE" 2>&1

# Verify the APK file exists before trying to process it
if [ ! -f "$APK_PATH" ]; then
    echo "$(date '+%Y-%m-%d'):Error: APK file not found at $APK_PATH" >> "$FILE" 2>&1
    exit 1
fi

# Change to temp directory instead of project root
cd "$TEMP_VERIFY_DIR"
echo "$(date '+%Y-%m-%d'):执行签名检查命令:/usr/bin/java -jar \"$APKTOOL_PATH\" d \"$APK_PATH\":" >> "$FILE" 2>&1
/usr/bin/java -jar "$APKTOOL_PATH" d "$APK_PATH" >> "$FILE" 2>&1
echo "$(date '+%Y-%m-%d'):签名检查结束:" >> "$FILE" 2>&1

# Cleanup is handled by the trap
exit
