#!/bin/sh

# Set PATH to include common locations for system utilities
export PATH="/usr/bin:/bin:/usr/sbin:/sbin:/usr/local/bin:$PATH"

# Debug: Print working directory and arguments
echo "Working directory: $(pwd)"
echo "Arguments: $@"
echo "Looking for apksigner.jar..."

# Find apksigner.jar
APKSIGNER_JAR=""
if [ -f "thrid/android-9/lib/apksigner.jar" ]; then
    APKSIGNER_JAR="thrid/android-9/lib/apksigner.jar"
    echo "Found apksigner.jar at: $APKSIGNER_JAR"
elif [ -f "thrid/wangyi/tool/apksigner.jar" ]; then
    APKSIGNER_JAR="thrid/wangyi/tool/apksigner.jar"
    echo "Found apksigner.jar at: $APKSIGNER_JAR"
else
    echo "Error: apksigner.jar not found in thrid/"
    echo "Checked paths:"
    echo "  - thrid/android-9/lib/apksigner.jar (exists: $(test -f thrid/android-9/lib/apksigner.jar && echo yes || echo no))"
    echo "  - thrid/wangyi/tool/apksigner.jar (exists: $(test -f thrid/wangyi/tool/apksigner.jar && echo yes || echo no))"
    exit 1
fi

echo "$(date '+%Y-%m-%d'):重签开始"
echo "执行重签命令:java -jar $APKSIGNER_JAR sign --ks $2 --ks-key-alias $3 --ks-pass pass:$4 --key-pass pass:$5 --out $6 $7"

java -jar $APKSIGNER_JAR sign --ks $2 --ks-key-alias $3 --ks-pass pass:$4 --key-pass pass:$5 --out $6 $7
exit_code=$?

if [ $exit_code -ne 0 ]; then
    echo "Error: apksigner command failed with exit code $exit_code"
    exit $exit_code
fi

if [ ! -f "$6" ]; then
    echo "Error: Output APK file was not created: $6"
    exit 1
fi

echo "$(date '+%Y-%m-%d'):重签结束"

