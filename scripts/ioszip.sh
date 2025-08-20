#!/bin/sh
set -e

# This script is a POSIX-compliant version of the original ioszip.sh from the Java project.
# It performs the core logic of creating a zip archive from the Payload directory
# and renaming it to an IPA file.

# Arguments:
# $1: apppath      (e.g., /tmp/ios)
# $2: ipaname       (e.g., myapp.ipa)
# $3: ipaname       (e.g., myapp.zip)
# $4: fileName      (e.g., myapp_12345, the directory containing the Payload)
# $5: logpath       (e.g., /logs)

LOG_DIR="$5"
if [ -z "$LOG_DIR" ]; then
    LOG_DIR="."
fi
mkdir -p "$LOG_DIR"
LOGFILE="$LOG_DIR/ioszip_$(date '+%Y-%m-%d').log"

log() {
    echo "$(date '+%Y-%m-%d %H:%M:%S') - $1" >> "$LOGFILE"
}

log "--- Starting IPA Zip ---"
log "Arguments: $1 $2 $3 $4"

echo "$(date '+%Y-%m-%d'):压包开始:" >> $LOGFILE
echo "$1,$2,$3,$4,$5" >> $LOGFILE
cd $1
cd $4
zip -q -r $3 * >> $LOGFILE 2>&1
mv $3 $2

log "Zip successful."
log "--- IPA Zip Finished ---"