#!/bin/sh
set -e

# This script is a POSIX-compliant version of the original iosunzip.sh from the Java project.
# It performs the core logic of renaming the IPA to a ZIP, creating a destination
# directory, and unzipping the archive into it.

# Arguments:
# $1: apppath      (e.g., /tmp/ios)
# $2: ipaname       (e.g., myapp.ipa)
# $3: zipname       (e.g., myapp.zip)
# $4: unzipDirName  (e.g., myapp_12345, the directory to create and unzip into)
# $5: logpath       (e.g., /logs)

LOG_DIR="$5"
if [ -z "$LOG_DIR" ]; then
    LOG_DIR="."
fi
mkdir -p "$LOG_DIR"
LOGFILE="$LOG_DIR/iosunzip_$(date '+%Y-%m-%d').log"

log() {
    echo "$(date '+%Y-%m-%d %H:%M:%S') - $1" >> "$LOGFILE"
}

log "--- Starting IPA Unzip ---"
log "Arguments: $1 $2 $3 $4 $5"

# Navigate to the working directory
cd "$1"
log "Changed directory to $1"

# Rename the .ipa to .zip for unzipping
log "Renaming '$2' to '$3'"
mv "$2" "$3"

# Create the destination directory
log "Creating directory '$4'"
mkdir -p "$4"

# Unzip the archive into the destination directory
log "Unzipping '$3' into '$4'"
unzip -o "$3" -d "$4" >> "$LOGFILE" 2>&1

if [ $? -ne 0 ]; then
    log "Error: Failed to unzip '$3'"
    exit 1
fi

log "Unzip successful."
log "--- IPA Unzip Finished ---"
