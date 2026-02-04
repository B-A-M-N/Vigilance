#!/bin/bash

# Vigilance Ecosystem Orchestrator
# Use this to launch the global intent bus and sync layers

echo "🛡️ Starting Vigilance Global Intent Bus..."
make run &
VIGILANCE_PID=$!

echo "🌉 Waiting for bus to stabilize..."
sleep 2

echo "✅ Ecosystem is LIVE."
echo "------------------------------------------------"
echo "HUD Dashboard: http://localhost:8080"
echo "Simple Hook:   http://localhost:8080/intent"
echo "SSE Stream:    http://localhost:8080/sse"
echo "------------------------------------------------"
echo "To stop everything, press Ctrl+C"

# Keep script running
trap "kill $VIGILANCE_PID; exit" INT
wait
