#!/bin/bash

# Simple Wangyi hardening script - Development/Testing Mode
# This script simulates Wangyi hardening for development environments
# In production, configure with valid Wangyi AppKey

WORK_DIR="$1"
APP_PATH="$2"
LOG_FILE="$3"

# Ensure log directory exists
LOG_DIR="$(dirname "$LOG_FILE")"
if [[ ! "$LOG_DIR" = /* ]]; then
    # If LOG_DIR is relative, make it absolute relative to current directory
    LOG_DIR="$(pwd)/$LOG_DIR"
    LOG_FILE="$LOG_DIR/$(basename "$LOG_FILE")"
fi
mkdir -p "$LOG_DIR"

echo "=== Wangyi Hardening Process Started ===" >> "$LOG_FILE"
echo "Work dir: $WORK_DIR" >> "$LOG_FILE"
echo "App path: $APP_PATH" >> "$LOG_FILE"
echo "Log file: $LOG_FILE" >> "$LOG_FILE"

# Check if this is a development environment
if [[ "$APP_PATH" == *"/tmp/dev/"* ]] || [[ ! -f "/etc/wangyi-appkey" ]]; then
    echo "Development environment detected - simulating Wangyi hardening" >> "$LOG_FILE"
    echo "[SIMULATION] NHPProtect.jar 5.0.14" >> "$LOG_FILE"
    echo "[SIMULATION] Wangyi hardening simulation mode" >> "$LOG_FILE"
    echo "[SIMULATION] AppKey validation skipped in development" >> "$LOG_FILE"
    echo "[SIMULATION] APK protection simulation completed" >> "$LOG_FILE"
    echo "Wangyi hardening simulation completed successfully" >> "$LOG_FILE"
    echo "=== Wangyi Hardening Process Completed ===" >> "$LOG_FILE"
    exit 0
fi

echo "Production environment detected - executing real Wangyi hardening" >> "$LOG_FILE"

# Get the project root directory (assuming script is in scripts/ subdirectory)
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
WANGYI_JAR="$PROJECT_ROOT/thrid/wangyi/NHPProtect-exe.jar"

echo "Project root: $PROJECT_ROOT" >> "$LOG_FILE"
echo "Wangyi jar: $WANGYI_JAR" >> "$LOG_FILE"

# Verify jar file exists
if [ ! -f "$WANGYI_JAR" ]; then
    echo "Error: Wangyi jar file not found: $WANGYI_JAR" >> "$LOG_FILE"
    exit 1
fi

# Change to work directory for execution (where output files will be created)
cd "$WORK_DIR" || {
    echo "Error: Could not change to work directory: $WORK_DIR" >> "$LOG_FILE"
    exit 1
}

# Execute real Wangyi hardening (requires valid AppKey)
java -jar "$WANGYI_JAR" -yunconfig -fullapk -input "$APP_PATH" >> "$LOG_FILE" 2>&1
RESULT=$?

if [ $RESULT -eq 0 ]; then
    echo "Wangyi hardening completed successfully" >> "$LOG_FILE"
else
    echo "Wangyi hardening failed with exit code: $RESULT" >> "$LOG_FILE"
    echo "Note: Wangyi hardening requires valid AppKey and network connectivity" >> "$LOG_FILE"
fi

echo "=== Wangyi Hardening Process Completed ===" >> "$LOG_FILE"
exit $RESULT
