#!/bin/bash

# ZSign Script for iOS signing
# Usage: ./zsign.sh <p12> <signPassword> <iosdisUrl> <fileName> <logpath>

set -e

FILE="$6$(date '+%Y-%m-%d').log"

echo "$(date '+%Y-%m-%d'):zsign重签开始:" >> $FILE
echo "$1,$2,$3,$4,$5" >> $FILE

echo "/app/zsign -k $1 -p $2 -m $3 -o $4 -z 9 $4" >> $FILE

/app/zsign -k $1 -p $2 -m $3 -o $4 -z 9 $4 >> $FILE

echo $? >> $FILE
echo "ZSign completed: $5" >> $FILE