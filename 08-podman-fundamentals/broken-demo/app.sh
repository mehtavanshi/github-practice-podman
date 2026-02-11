#!/bin/sh

echo "Starting log processor..."

if [ ! -f /data/app-logs.json ]; then
  echo "ERROR: Log file not found at /data/app-logs.json"
  exit 1
fi

echo "Log file found!"
cat /data/app-logs.json
