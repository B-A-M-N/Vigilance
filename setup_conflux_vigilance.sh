#!/bin/bash

# Vigilance + Conflux Integration Script
# This ensures the global intent bus is online and registered before Conflux starts

VIGILANCE_PORT=8080
SSE_URL="http://127.0.0.1:$VIGILANCE_PORT/sse"

echo "🛡️  Checking Vigilance Bus status..."

# 1. Start Vigilance if not running
if ! lsof -i :$VIGILANCE_PORT > /dev/null; then
    echo "🚀 Starting Vigilance Hub in the background..."
    # We use 'make run' from the Vigilance directory
    # Assuming this script is run from the project root
    nohup make run > /dev/null 2>&1 &
    
    # Wait for startup
    MAX_RETRIES=10
    COUNT=0
    while ! curl -s $SSE_URL > /dev/null; do
        sleep 1
        COUNT=$((COUNT+1))
        if [ $COUNT -ge $MAX_RETRIES ]; then
            echo "❌ Error: Vigilance failed to start."
            exit 1
        fi
    done
    echo "✅ Vigilance Hub is now ONLINE."
else
    echo "✅ Vigilance Hub is already running."
fi

# 2. Register/Update MCP in Gemini CLI
# This ensures the CLI and any agents it spawns can see the tools
echo "🔌 Registering Vigilance MCP tools..."
gemini mcp add --transport sse vigilance "$SSE_URL" --force > /dev/null 2>&1
gemini mcp enable vigilance --session

echo "------------------------------------------------"
echo "✅ VIGILANCE IS READY FOR CONFLUX"
echo "Dashboard: http://127.0.0.1:8080"
echo "------------------------------------------------"
echo "You can now start Conflux. All agents will be automatically registered."
