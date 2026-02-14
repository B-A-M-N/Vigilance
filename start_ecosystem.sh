#!/bin/bash

# Vigilance Ecosystem Orchestrator
# Use this to launch the global intent bus and sync layers

echo "🛡️ Starting Vigilance Global Intent Bus..."
make run &
VIGILANCE_PID=$!

echo "🌉 Waiting for bus to stabilize..."
sleep 2

echo "🎥 Starting Unity Vision Bridge..."
make bridge &
BRIDGE_PID=$!

echo "🧊 Starting Blender Vision Bridge..."
make blender_bridge &
BLENDER_PID=$!

echo "✅ Ecosystem is LIVE."
echo "------------------------------------------------"
echo "HUD Dashboard: http://127.0.0.1:8080"
echo "Simple Hook:   http://127.0.0.1:8080/intent"
echo "SSE Stream:    http://127.0.0.1:8080/sse"
echo "------------------------------------------------"
echo "To stop everything, press Ctrl+C"

# Keep script running
trap "kill $VIGILANCE_PID $BRIDGE_PID $BLENDER_PID; exit" INT
wait
