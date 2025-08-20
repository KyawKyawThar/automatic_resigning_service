#!/bin/bash

# APK Modification Script
# Usage: modify.sh <decompiled_dir> <package_name> <version_code> <version_name> <channel_code> <project_name>

DECOMPILED_DIR="$1"
PACKAGE_NAME="$2"
VERSION_CODE="$3"
VERSION_NAME="$4"
CHANNEL_CODE="$5"
PROJECT_NAME="$6"

if [ -z "$DECOMPILED_DIR" ] || [ -z "$CHANNEL_CODE" ]; then
    echo "Usage: $0 <decompiled_dir> <package_name> <version_code> <version_name> <channel_code> <project_name>"
    exit 1
fi

echo "Starting APK modification for: $DECOMPILED_DIR"
echo "Channel code: $CHANNEL_CODE"
echo "Package name: $PACKAGE_NAME"
echo "Version code: $VERSION_CODE"
echo "Version name: $VERSION_NAME"
echo "Project name: $PROJECT_NAME"
echo "Timestamp: $(/bin/date)"

# Check if decompiled directory exists
if [ ! -d "$DECOMPILED_DIR" ]; then
    echo "Error: Decompiled directory not found: $DECOMPILED_DIR"
    exit 1
fi

# Find AndroidManifest.xml
MANIFEST_FILE="$DECOMPILED_DIR/AndroidManifest.xml"
if [ ! -f "$MANIFEST_FILE" ]; then
    echo "Error: AndroidManifest.xml not found in $DECOMPILED_DIR"
    exit 1
fi

echo "Found AndroidManifest.xml: $MANIFEST_FILE"

# Backup original manifest
cp "$MANIFEST_FILE" "$MANIFEST_FILE.backup"
echo "Created backup: $MANIFEST_FILE.backup"

# Modify package name if provided
if [ -n "$PACKAGE_NAME" ] && [ "$PACKAGE_NAME" != "" ]; then
    echo "WARNING: Package name modification can cause blank screen issues!"
    echo "Modifying package name to: $PACKAGE_NAME"
    echo "Original package name was: $(grep -o 'package="[^"]*"' "$MANIFEST_FILE")"
    sed -i.tmp "s/package=\"[^\"]*\"/package=\"$PACKAGE_NAME\"/g" "$MANIFEST_FILE"
    rm -f "$MANIFEST_FILE.tmp"
else
    echo "Package name not modified (recommended for stability)"
    echo "Current package name: $(grep -o 'package="[^"]*"' "$MANIFEST_FILE")"
fi

# Modify version code if provided
if [ -n "$VERSION_CODE" ] && [ "$VERSION_CODE" != "" ]; then
    echo "Modifying version code to: $VERSION_CODE"
    if grep -q "android:versionCode" "$MANIFEST_FILE"; then
        sed -i.tmp "s/android:versionCode=\"[^\"]*\"/android:versionCode=\"$VERSION_CODE\"/g" "$MANIFEST_FILE"
        rm -f "$MANIFEST_FILE.tmp"
    else
        echo "Note: android:versionCode attribute not found in manifest, adding it"
        sed -i.tmp "s/<manifest\([^>]*\)>/<manifest\1 android:versionCode=\"$VERSION_CODE\">/g" "$MANIFEST_FILE"
        rm -f "$MANIFEST_FILE.tmp"
    fi
fi

# Modify version name if provided
if [ -n "$VERSION_NAME" ] && [ "$VERSION_NAME" != "" ]; then
    echo "Modifying version name to: $VERSION_NAME"
    if grep -q "android:versionName" "$MANIFEST_FILE"; then
        sed -i.tmp "s/android:versionName=\"[^\"]*\"/android:versionName=\"$VERSION_NAME\"/g" "$MANIFEST_FILE"
        rm -f "$MANIFEST_FILE.tmp"
    else
        echo "Note: android:versionName attribute not found in manifest, adding it"
        sed -i.tmp "s/<manifest\([^>]*\)>/<manifest\1 android:versionName=\"$VERSION_NAME\">/g" "$MANIFEST_FILE"
        rm -f "$MANIFEST_FILE.tmp"
    fi
fi

# Add channel metadata if not exists, or update existing
echo "Adding/updating channel metadata: $CHANNEL_CODE"
if grep -q "android:name=\"CHANNEL\"" "$MANIFEST_FILE"; then
    # Update existing channel metadata
    sed -i.tmp "s/android:name=\"CHANNEL\"[^>]*android:value=\"[^\"]*\"/android:name=\"CHANNEL\" android:value=\"$CHANNEL_CODE\"/g" "$MANIFEST_FILE"
    rm -f "$MANIFEST_FILE.tmp"
else
    # Add channel metadata before closing application tag
    sed -i.tmp "s|</application>|        <meta-data android:name=\"CHANNEL\" android:value=\"$CHANNEL_CODE\" />\n    </application>|g" "$MANIFEST_FILE"
    rm -f "$MANIFEST_FILE.tmp"
fi

# Add project name metadata if provided
if [ -n "$PROJECT_NAME" ] && [ "$PROJECT_NAME" != "" ]; then
    echo "Adding/updating project name metadata: $PROJECT_NAME"
    if grep -q "android:name=\"PROJECT_NAME\"" "$MANIFEST_FILE"; then
        # Update existing project name metadata
        sed -i.tmp "s/android:name=\"PROJECT_NAME\"[^>]*android:value=\"[^\"]*\"/android:name=\"PROJECT_NAME\" android:value=\"$PROJECT_NAME\"/g" "$MANIFEST_FILE"
        rm -f "$MANIFEST_FILE.tmp"
    else
        # Add project name metadata before closing application tag
        sed -i.tmp "s|</application>|        <meta-data android:name=\"PROJECT_NAME\" android:value=\"$PROJECT_NAME\" />\n    </application>|g" "$MANIFEST_FILE"
        rm -f "$MANIFEST_FILE.tmp"
    fi
fi

# Verify the modifications
echo "Verifying modifications..."
if [ -n "$PACKAGE_NAME" ] && [ "$PACKAGE_NAME" != "" ]; then
    if grep -q "package=\"$PACKAGE_NAME\"" "$MANIFEST_FILE"; then
        echo "✓ Package name successfully updated to: $PACKAGE_NAME"
    else
        echo "✗ Failed to update package name"
    fi
fi

if [ -n "$VERSION_CODE" ] && [ "$VERSION_CODE" != "" ]; then
    if grep -q "android:versionCode=\"$VERSION_CODE\"" "$MANIFEST_FILE"; then
        echo "✓ Version code successfully updated to: $VERSION_CODE"
    else
        echo "Note: Version code attribute was not present in original manifest"
    fi
fi

if [ -n "$VERSION_NAME" ] && [ "$VERSION_NAME" != "" ]; then
    if grep -q "android:versionName=\"$VERSION_NAME\"" "$MANIFEST_FILE"; then
        echo "✓ Version name successfully updated to: $VERSION_NAME"
    else
        echo "Note: Version name attribute was not present in original manifest"
    fi
fi

if grep -q "android:name=\"CHANNEL\".*android:value=\"$CHANNEL_CODE\"" "$MANIFEST_FILE"; then
    echo "✓ Channel metadata successfully updated to: $CHANNEL_CODE"
else
    echo "✗ Failed to update channel metadata"
fi

echo "APK modification completed successfully"
exit 0
