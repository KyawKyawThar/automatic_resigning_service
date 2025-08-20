#!/bin/bash

# APK Decompilation Script
# Usage: decompile.sh <work_dir> <apk_file> <output_dir> <log_path>

WORK_DIR="$1"
APK_FILE="$2" 
OUTPUT_DIR="$3"
LOG_PATH="$4"

if [ -z "$WORK_DIR" ] || [ -z "$APK_FILE" ] || [ -z "$OUTPUT_DIR" ]; then
    echo "Usage: $0 <work_dir> <apk_file> <output_dir> <log_path>"
    exit 1
fi

echo "Decompiling $APK_FILE to $OUTPUT_DIR"

# Determine the correct apktool.jar path for both Docker and local environments
if [ -f "/app/thrid/apktool.jar" ]; then
    # Running in Docker container
    APKTOOL_PATH="/app/thrid/apktool.jar"
else
    # Find apktool.jar relative to the script location
    SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
    PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
    APKTOOL_PATH="$PROJECT_ROOT/thrid/apktool.jar"
fi

if [ ! -f "$APKTOOL_PATH" ]; then
    echo "Error: apktool.jar not found at $APKTOOL_PATH"
    exit 1
fi

echo "Using apktool: $APKTOOL_PATH"

# Create output directory if it doesn't exist
/bin/mkdir -p "$OUTPUT_DIR"

# Set Java memory options for different environments
if [ -f "/.dockerenv" ]; then
    # Running in Docker - use extremely conservative memory settings
    # Only 128MB max heap to handle multiple concurrent processes in 2GB container
    JAVA_OPTS="-Xmx128m -Xms32m -XX:+UseG1GC -XX:MaxGCPauseMillis=200 -XX:+UseStringDeduplication -XX:G1HeapRegionSize=4m -XX:MaxMetaspaceSize=64m -XX:+UseCompressedOops"
else
    # Running locally - use more memory if available
    JAVA_OPTS="-Xmx4g -Xms1g -XX:+UseG1GC -XX:MaxGCPauseMillis=200"
fi

echo "Using Java options: $JAVA_OPTS"
echo "Available memory before decompilation:"
if [ -f "/.dockerenv" ]; then
    free -h
    echo "Current Java processes:"
    ps aux | grep java | grep -v grep || echo "No Java processes running"
fi

# Run apktool to decompile
echo "Starting decompilation with command: /usr/bin/java $JAVA_OPTS -jar \"$APKTOOL_PATH\" d \"$APK_FILE\" -o \"$OUTPUT_DIR\" --force-all"
/usr/bin/java $JAVA_OPTS -jar "$APKTOOL_PATH" d "$APK_FILE" -o "$OUTPUT_DIR" --force-all

if [ $? -eq 0 ]; then
    echo "APK decompilation completed successfully"
else
    echo "APK decompilation failed"
    exit 1
fi
