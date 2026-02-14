#!/bin/bash
# Vigilance: Real-Time AI Intent Observability Hub
# Copyright (C) 2026 B-A-M-N
#
# This software is dual-licensed under the GNU AGPLv3 and a 
# Commercial "Work-or-Pay" Maintenance Agreement.
#
# You may use this file under the terms of the AGPLv3, provided 
# you meet all requirements (including source disclosure).
#
# For commercial use, or to keep your modifications private, 
# you must satisfy the requirements of the Commercial Path 
# as defined in the LICENSE file at the project root.

# Vigilance Capture Utility
# Usage: ./vigilance_capture.sh <agent_id> [optional_target_window_name]

AGENT_ID=${1:-"cli_capture"}
WINDOW_NAME=$2
VIGILANCE_URL=${VIGILANCE_URL:-"http://127.0.0.1:8080"}

# Ensure dependencies
if ! command -v import &> /dev/null; then
    echo "Error: ImageMagick 'import' command not found. Please install it."
    exit 1
fi

TEMP_IMAGE=$(mktemp --suffix=.jpg)

if [ -n "$WINDOW_NAME" ]; then
    echo "Capturing window: $WINDOW_NAME"
    import -window "$WINDOW_NAME" "$TEMP_IMAGE"
else
    echo "Capturing full desktop"
    import -window root "$TEMP_IMAGE"
fi

if [ ! -f "$TEMP_IMAGE" ]; then
    echo "Failed to capture image"
    exit 1
fi

# Base64 encode
B64_DATA=$(base64 -w 0 < "$TEMP_IMAGE")

# Push to Vigilance
curl -s -X POST "$VIGILANCE_URL/frame" 
     -H "Content-Type: application/json" 
     -d "{"agent_id": "$AGENT_ID", "frame": "$B64_DATA"}"

echo "Frame pushed to Vigilance for agent: $AGENT_ID"

# Cleanup
rm "$TEMP_IMAGE"
