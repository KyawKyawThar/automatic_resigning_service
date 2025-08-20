#!/bin/bash

# Custom firmware hardening script
# Uses apktool.jar and anxin-jiagu.jar from thrid folder

# Set comprehensive PATH to ensure all system commands are available
export PATH="/usr/bin:/bin:/usr/sbin:/sbin:/usr/local/bin:$PATH"

# Get project root to find files and create absolute paths
SCRIPT_DIR="$(/usr/bin/dirname "${BASH_SOURCE[0]}")"
PROJECT_ROOT="$(/usr/bin/dirname "$SCRIPT_DIR")"

# Ensure PROJECT_ROOT is an absolute path
if [[ ! "$PROJECT_ROOT" = /* ]]; then
    PROJECT_ROOT="$(cd "$PROJECT_ROOT" && pwd)"
fi

# Extract the 14th parameter (log file prefix) and create log file path
LOG_PREFIX="${14}"
if [[ -n "$LOG_PREFIX" ]]; then
    # If LOG_PREFIX is already absolute, use it directly; otherwise make it relative to PROJECT_ROOT
    if [[ "$LOG_PREFIX" = /* ]]; then
        # Already absolute path
        FILE="${LOG_PREFIX}$(date '+%Y%m%d_%H%M%S').log"
    else
        # Relative path, make it relative to PROJECT_ROOT
        FILE="$PROJECT_ROOT/${LOG_PREFIX}$(date '+%Y%m%d_%H%M%S').log"
    fi
    # Ensure the log directory exists
    LOG_DIR="$(dirname "$FILE")"
    mkdir -p "$LOG_DIR"
else
    # Fallback to the main service log file
    FILE="$PROJECT_ROOT/logs/channel-resign-service.log"
    # Ensure logs directory exists
    mkdir -p "$PROJECT_ROOT/logs"
fi

# Log the start
echo "DEBUG: FILE variable is: '$FILE'" >&2
echo "DEBUG: 14th parameter is: '${14}'" >&2
echo "DEBUG: PROJECT_ROOT is: '$PROJECT_ROOT'" >&2
echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] === Custom Hardening Started ===" >> "$FILE"
echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] Working directory: $1" >> "$FILE"
echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] Temp directory: $2" >> "$FILE"
echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] Project root: $PROJECT_ROOT" >> "$FILE"

cd "$1"

# Create the full temp directory structure first
TEMP_BASE_DIR="$PROJECT_ROOT/tmp"
FULL_TEMP_DIR="$TEMP_BASE_DIR/$2"
TOOLS_DIR="$FULL_TEMP_DIR/tools"

echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] Creating temp directory structure: $FULL_TEMP_DIR" >> "$FILE"
/bin/mkdir -p "$TOOLS_DIR" || {
    echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 错误: 无法创建临时目录 $FULL_TEMP_DIR" >> "$FILE"
    exit 1
}

echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 复制 SecurityHardeningTool 工具包 $3 to $4" >> "$FILE"
/bin/cp -r "$3"/* "$TOOLS_DIR/" || echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 警告: 无法复制工具包" >> "$FILE"

echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 复制原APP包 $5 to $6" >> "$FILE"  
/bin/cp "$5" "$6" || echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 警告: 无法复制APK文件" >> "$FILE"

echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] cd $TOOLS_DIR" >> "$FILE"
cd "$TOOLS_DIR" || {
    echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 错误: 无法进入目录 $TOOLS_DIR" >> "$FILE"
    exit 1
}

# Use copied anxin-jiagu.jar from tools directory
ANXIN_JIAGU_JAR="$TOOLS_DIR/anxin-jiagu/anxin-jiagu.jar"

echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 使用 anxin-jiagu.jar 进行自定义加固: $ANXIN_JIAGU_JAR" >> "$FILE"
echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 自定义加固 java -jar -noverify $ANXIN_JIAGU_JAR -apk $6 -key $7 -kp $8 -alias $9 -ap ${10}" >> "$FILE"

# Create the output directory that anxin-jiagu expects (using relative path from tools directory)
/bin/mkdir -p "$TOOLS_DIR/output"
echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 创建输出目录: $TOOLS_DIR/output" >> "$FILE"

# Create symbolic link to anxin-jiagu output directory from tools directory for relative path access
if [ ! -d "$TOOLS_DIR/anxin-jiagu/output" ]; then
    /bin/mkdir -p "$TOOLS_DIR/anxin-jiagu/output"
fi

# Simplified hardening command using copied jar file
if [ -f "$ANXIN_JIAGU_JAR" ]; then
    echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 运行加固命令，工作目录: $TOOLS_DIR" >> "$FILE"
    
    # Set java library path to include our native libraries
    NATIVE_LIB_PATH="$TOOLS_DIR/anxin-jiagu/jiagu/build/intermediates/cmake/release/obj/arm64-v8a"
    export LD_LIBRARY_PATH="$NATIVE_LIB_PATH:$LD_LIBRARY_PATH"
    
    /usr/bin/java -jar -Djava.library.path="$NATIVE_LIB_PATH" -noverify "$ANXIN_JIAGU_JAR" -apk "$6" -key "$7" -kp "$8" -alias "$9" -ap "${10}" >> "$FILE" 2>&1
    
        # Check if output was generated
    if [ -f "$TOOLS_DIR/output/signed.apk" ]; then
        echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 发现加固后的文件: signed.apk" >> "$FILE"
        /bin/cp "$TOOLS_DIR/output/signed.apk" "$OUTPUT_FILE"
        echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 加固文件已复制到: $OUTPUT_FILE" >> "$FILE"
    elif [ -f "$TOOLS_DIR/output/unsigned.apk" ]; then
        echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 发现加固后的文件: unsigned.apk" >> "$FILE"
        /bin/cp "$TOOLS_DIR/output/unsigned.apk" "$OUTPUT_FILE"
        echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 加固文件已复制到: $OUTPUT_FILE" >> "$FILE"
    elif [ -f "$TOOLS_DIR/anxin-jiagu/output/signed.apk" ]; then
        echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 发现加固后的文件: anxin-jiagu/output/signed.apk" >> "$FILE"
        /bin/cp "$TOOLS_DIR/anxin-jiagu/output/signed.apk" "$OUTPUT_FILE"
        echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 加固文件已复制到: $OUTPUT_FILE" >> "$FILE"
    elif [ -f "$TOOLS_DIR/anxin-jiagu/output/unsigned.apk" ]; then
        echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 发现加固后的文件: anxin-jiagu/output/unsigned.apk" >> "$FILE"
        /bin/cp "$TOOLS_DIR/anxin-jiagu/output/unsigned.apk" "$OUTPUT_FILE"
        echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 加固文件已复制到: $OUTPUT_FILE" >> "$FILE"
    else
        echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 错误: 未找到加固后的文件" >> "$FILE"
        echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 检查输出目录内容:" >> "$FILE"
        /bin/ls -la "$TOOLS_DIR/output/" >> "$FILE" 2>&1
        /bin/ls -la "$TOOLS_DIR/anxin-jiagu/output/" >> "$FILE" 2>&1
        exit 1
    fi
else
    echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 错误: anxin-jiagu.jar 未找到在 $ANXIN_JIAGU_JAR" >> "$FILE"
    exit 1
fi

echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 复制加固后的文件 ${11} ${12}" >> "$FILE"

# Check multiple possible locations for the hardened APK
HARDENED_APK_FOUND=false
if [ -f "$TOOLS_DIR/output/unsigned.apk" ]; then
    /bin/cp "$TOOLS_DIR/output/unsigned.apk" "${12}" && HARDENED_APK_FOUND=true
    echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 复制成功: $TOOLS_DIR/output/unsigned.apk -> ${12}" >> "$FILE"
elif [ -f "${11}" ]; then
    /bin/cp "${11}" "${12}" && HARDENED_APK_FOUND=true
    echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 复制成功: ${11} -> ${12}" >> "$FILE"
else
    echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 警告: 无法找到加固后的文件" >> "$FILE"
    echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 查找的位置:" >> "$FILE"
    echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh]   - $TOOLS_DIR/output/unsigned.apk" >> "$FILE"
    echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh]   - ${11}" >> "$FILE"
    /bin/ls -la "$TOOLS_DIR" >> "$FILE" 2>/dev/null
    /bin/ls -la "$TOOLS_DIR/output" >> "$FILE" 2>/dev/null
fi

if [ "$HARDENED_APK_FOUND" = false ]; then
    echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 错误: 加固失败，未生成输出文件" >> "$FILE"
    exit 1
fi

echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] 移除临时的工具目录 $FULL_TEMP_DIR" >> "$FILE"
/bin/rm -rf "$FULL_TEMP_DIR"

echo "$(/bin/date '+%Y-%m-%d %H:%M:%S') [customfirm.sh] === Custom Hardening Completed ===" >> "$FILE"
exit