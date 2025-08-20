#!/bin/bash

# ZSign Script for iOS signing
# Usage: ./zsign.sh <apppath> <p12> <signPassword> <iosdisUrl> <fileName> <logpath>

# Arguments from Go code:
# $1: work dir
# $2: p12 path
# $3: p12 password
# $4: provision path
# $5: input ipa
# $6: output ipa
# $7: log dir

WORK_DIR="$1"
P12_PATH="$2"
P12_PASSWORD="$3"
PROVISION_PATH="$4"
INPUT_IPA_PATH="$5"
OUTPUT_IPA_PATH="$6"
LOG_DIR="$7"

# Create log directory if it doesn't exist
mkdir -p "$LOG_DIR"
LOGFILE="$LOG_DIR/zsign_$(date '+%Y-%m-%d').log"

echo "$(date '+%Y-%m-%d %H:%M:%S'): Starting zsign" > "$LOGFILE"
echo "Work Dir: $WORK_DIR" >> "$LOGFILE"
echo "P12 Path: $P12_PATH" >> "$LOGFILE"
echo "Provision Path: $PROVISION_PATH" >> "$LOGFILE"
echo "Input IPA: $INPUT_IPA_PATH" >> "$LOGFILE"
echo "Output IPA: $OUTPUT_IPA_PATH" >> "$LOGFILE"
echo "Log Dir: $LOG_DIR" >> "$LOGFILE"

# Find zsign binary dynamically
ZSIGN_PATH=""
if [ -f "./ioszsign/zsign" ]; then
    ZSIGN_PATH="./ioszsign/zsign"
elif [ -f "/app/zsign" ]; then
    ZSIGN_PATH="/app/zsign"
else
    echo "ERROR: zsign binary not found in ./ioszsign/ or /app/" | tee -a "$LOGFILE" >&2
    exit 1
fi

# Check if input IPA exists
if [ ! -f "$INPUT_IPA_PATH" ]; then
    echo "ERROR: Input IPA file not found: $INPUT_IPA_PATH" >> "$LOGFILE"
    exit 1
fi

# Check if P12 certificate exists
if [ ! -f "$P12_PATH" ]; then
    echo "ERROR: P12 certificate not found: $P12_PATH" >> "$LOGFILE"
    exit 1
fi

# Check if provision file exists
if [ ! -f "$PROVISION_PATH" ]; then
    echo "ERROR: Provision file not found: $PROVISION_PATH" >> "$LOGFILE"
    exit 1
fi

# Create output directory if it doesn't exist
OUTPUT_DIR=$(dirname "$OUTPUT_IPA_PATH")
mkdir -p "$OUTPUT_DIR"

echo "Using zsign binary at $ZSIGN_PATH" >> "$LOGFILE"
echo "Signing IPA with zsign..." >> "$LOGFILE"

# Execute zsign command and capture output
ZSIGN_OUTPUT=$($ZSIGN_PATH -k "$P12_PATH" -p "$P12_PASSWORD" -m "$PROVISION_PATH" -o "$OUTPUT_IPA_PATH" "$INPUT_IPA_PATH" 2>&1)
ZSIGN_EXIT_CODE=$?

echo "$ZSIGN_OUTPUT" >> "$LOGFILE"

if [ $ZSIGN_EXIT_CODE -ne 0 ]; then
    echo "ZSign failed with exit code $ZSIGN_EXIT_CODE." | tee -a "$LOGFILE" >&2
    echo "Output: $ZSIGN_OUTPUT" | tee -a "$LOGFILE" >&2
    exit 1
fi

echo "ZSign completed successfully." >> "$LOGFILE"
echo "Signed IPA saved to: $OUTPUT_IPA_PATH" >> "$LOGFILE"