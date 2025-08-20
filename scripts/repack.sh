#!/bin/sh

# Set PATH to include common locations for system utilities
export PATH="/usr/bin:/bin:/usr/sbin:/sbin:/usr/local/bin:$PATH"

# Parameters: $1=workDir, $2=inputDir, $3=outputApk, $4=logPath
WORK_DIR="$1"
INPUT_DIR="$2"
OUTPUT_APK="$3"
LOG_PATH="$4"

# Determine the correct apktool.jar path for both Docker and local environments
if [ -f "/app/thrid/apktool.jar" ]; then
    # Running in Docker container
    APKTOOL_PATH="/app/thrid/apktool.jar"
else
    # Find apktool.jar relative to the script location
    SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
    PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
    APKTOOL_PATH="$PROJECT_ROOT/thrid/apktool.jar"
fi

echo "$(date '+%Y-%m-%d'):重新打包开始:"

# Set Java memory options for different environments
if [ -f "/.dockerenv" ]; then
    # Running in Docker - repack needs more memory than decompile for smali->dex conversion
    # Use 384MB for repack (still conservative, but more than decompile's 128MB)
    # With max 2 concurrent processes: 2 * 384MB = 768MB + overhead < 2GB container
    JAVA_OPTS="-Xmx384m -Xms64m -XX:+UseG1GC -XX:MaxGCPauseMillis=200 -XX:+UseStringDeduplication -XX:G1HeapRegionSize=8m -XX:MaxMetaspaceSize=96m -XX:+UseCompressedOops"
else
    # Running locally - use more memory if available
    JAVA_OPTS="-Xmx4g -Xms1g -XX:+UseG1GC -XX:MaxGCPauseMillis=200"
fi

echo "Using Java options: $JAVA_OPTS"
echo "重新打包名命令java $JAVA_OPTS -jar $APKTOOL_PATH b $INPUT_DIR -o $OUTPUT_APK"
java $JAVA_OPTS -jar "$APKTOOL_PATH" b "$INPUT_DIR" -o "$OUTPUT_APK" --use-aapt2
exit_code=$?

if [ $exit_code -ne 0 ]; then
    echo "Error: apktool command failed with exit code $exit_code"
    exit $exit_code
fi

if [ ! -f "$OUTPUT_APK" ]; then
    echo "Error: Output APK file was not created: $OUTPUT_APK"
    exit 1
fi

echo "$(date '+%Y-%m-%d'):重新打包结束:"