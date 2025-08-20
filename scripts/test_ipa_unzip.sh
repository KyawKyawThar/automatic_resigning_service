#!/bin/bash

# This script runs the tests for the IPA unzip functionality.

echo "Running IPA Unzip tests..."
go test -v ./pkg/ipa/...