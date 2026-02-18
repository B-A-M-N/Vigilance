// Vigilance: Real-Time AI Intent Observability Hub
// Copyright (C) 2026 B-A-M-N
//
// This software is dual-licensed under the GNU AGPLv3 and a
// Commercial "Work-or-Pay" Maintenance Agreement.
//
// You may use this file under the terms of the AGPLv3, provided
// you meet all requirements (including source disclosure).
//
// For commercial use, or to keep your modifications private,
// you must satisfy the requirements of the Commercial Path
// as defined in the LICENSE file at the project root.

package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"vigilance/internal/intent"
	"vigilance/internal/security"
	"vigilance/pkg/models"
	"vigilance/pkg/spatial"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const VigilanceInstructions = `
# Vigilance Vision Protocol
You are an agent equipped with Real-time Intent Vision. To maintain alignment and security, you MUST:
1. Call 'track_intent' BEFORE performing any environment-altering action.
2. Provide high-fidelity context: app_id, agent_id, session_id, monotonic_tick, agent_type, environment, action, and confidence.
3. DATA MINIMIZATION: Log summarized intent. DO NOT log raw prompts, full file contents, or secrets.
4. REDACTION: The system scrubs PII/Secrets, but you are responsible for not sending them.
5. VISUAL ALIGNMENT: Use 'get_latest_frame' to synchronize your internal belief with the physical reality of the scene (e.g., Unity/Blender).
6. OBSERVATION: Use 'track_frame' to submit base64 visual snapshots when you perform a visual inspection.
7. COGNITIVE MAILBOX: pro-actively call 'read_signals' before any destructive or high-stakes action to check for human 'Hand of God' nudges or override tokens.
`

func NewVigilanceServer(store *intent.Store, hub *Hub) *server.MCPServer {
	s := server.NewMCPServer(
		"Vigilance",
		"1.0.0",
		server.WithLogging(),
		server.WithInstructions(VigilanceInstructions),
	)

	s.AddTool(mcp.NewTool("track_intent",
		mcp.WithDescription("Reports high-fidelity AI intent and focus context"),
		mcp.WithString("id", mcp.Description("Entity ID"), mcp.Required()),
		mcp.WithString("agent_id", mcp.Description("Unique Agent ID"), mcp.Required()),
		mcp.WithString("session_id", mcp.Description("Current session UUID"), mcp.Required()),
		mcp.WithNumber("monotonic_tick", mcp.Description("Per-session monotonic event sequence number")),
		mcp.WithString("app_id", mcp.Description("Application/workspace scope for this intent point"), mcp.Required()),
		mcp.WithString("agent_type", mcp.Description("Blender, Unity, Code, Text"), mcp.Required()),
		mcp.WithString("environment", mcp.Description("Current scene/file context"), mcp.Required()),
		mcp.WithString("action", mcp.Description("inspect, move, modify, read, generate"), mcp.Required()),
		mcp.WithString("status", mcp.Description("success, failure, pending")),
		mcp.WithString("media", mcp.Description("Path or URL to media")),
		mcp.WithString("target_type", mcp.Description("spatial, buffer"), mcp.Required()),
		mcp.WithString("label", mcp.Description("Human label"), mcp.Required()),
		mcp.WithString("reasoning", mcp.Description("Detailed reasoning"), mcp.Required()),
		mcp.WithString("parent_id", mcp.Description("Parent Entity ID for recursive reasoning")),
		mcp.WithString("file", mcp.Description("File path (for buffer target)")),
		mcp.WithNumber("line", mcp.Description("Line number (for buffer target)")),
		mcp.WithNumber("col", mcp.Description("Column number (for buffer target)")),
		mcp.WithNumber("strength", mcp.Description("Focus strength 0-1")),
		mcp.WithNumber("confidence", mcp.Description("Certainty 0-1")),
		mcp.WithNumber("x", mcp.Description("Spatial X")),
		mcp.WithNumber("y", mcp.Description("Spatial Y")),
		mcp.WithNumber("z", mcp.Description("Spatial Z")),
		mcp.WithString("metadata", mcp.Description("JSON encoded metadata object")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		strength := request.GetFloat("strength", 0.5)
		if strength < 0 {
			strength = 0
		}
		if strength > 1 {
			strength = 1
		}

		confidence := request.GetFloat("confidence", 1.0)
		if confidence < 0 {
			confidence = 0
		}
		if confidence > 1 {
			confidence = 1
		}

		p := models.IntentPoint{
			ID:            request.GetString("id", ""),
			AgentID:       request.GetString("agent_id", ""),
			SessionID:     request.GetString("session_id", ""),
			MonotonicTick: int64(request.GetFloat("monotonic_tick", 0)),
			AppID:         request.GetString("app_id", ""),
			AgentType:     request.GetString("agent_type", ""),
			Environment:   request.GetString("environment", ""),
			Action:        request.GetString("action", ""),
			Status:        request.GetString("status", ""),
			Media:         request.GetString("media", ""),
			TargetType:    request.GetString("target_type", "spatial"), // Default to spatial
			ParentID:      request.GetString("parent_id", ""),
			File:          request.GetString("file", ""),
			Line:          int(request.GetFloat("line", 0)),
			Col:           int(request.GetFloat("col", 0)),
			Label:         request.GetString("label", ""),
			Reasoning:     request.GetString("reasoning", ""),
			Strength:      models.FocusLevel(strength),
			Confidence:    confidence,
			Metadata:      make(map[string]any),
		}

		// Parse metadata if provided
		if metaStr := request.GetString("metadata", ""); metaStr != "" {
			var meta map[string]any
			if err := json.Unmarshal([]byte(metaStr), &meta); err != nil {
				log.Printf("[Vigilance] WARN: Malformed metadata in track_intent from %s: %v", p.AgentID, err)
			} else {
				p.Metadata = meta
			}
		}

		// Validation: Ensure TargetType is valid
		if p.TargetType != "spatial" && p.TargetType != "buffer" {
			log.Printf("[Vigilance] WARN: Invalid TargetType '%s', defaulting to 'spatial'", p.TargetType)
			p.TargetType = "spatial"
		}

		// Handle Spatial Logic with validation
		x := request.GetFloat("x", -1000000.0)
		y := request.GetFloat("y", -1000000.0)
		z := request.GetFloat("z", -1000000.0)

		if x != -1000000.0 || y != -1000000.0 || z != -1000000.0 {
			p.Position = &models.Vector3{
				X: x,
				Y: y,
				Z: z,
			}
			// Apply Spatial Normalization to Vigilance Standard
			normalized := spatial.Normalize(p.AgentType, *p.Position)
			p.Position = &normalized
		}

		log.Printf("[Vigilance] MCP_TRACK [%s] -> %s (%s)", p.AgentID, p.Label, p.Action)

		if store.IsBraked() {
			return mcp.NewToolResultError("Vigilance: EMERGENCY_BRAKE_ACTIVE. Tool call rejected."), nil
		}

		store.Track(&p)
		return mcp.NewToolResultText(fmt.Sprintf("Vigilance: Intent logged for %s", p.Label)), nil
	})

	// Add Emergency Brake Tool
	s.AddTool(mcp.NewTool("emergency_brake",
		mcp.WithDescription("Engages or disengages the global system kill-switch"),
		mcp.WithBoolean("engaged", mcp.Description("Whether to engage the brake"), mcp.Required()),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		engaged := request.GetBool("engaged", false)
		store.SetEmergencyBrake(engaged)

		// Broadcast to UI
		msg := map[string]any{
			"type":    "emergency_brake",
			"engaged": engaged,
			"time":    time.Now().UnixMilli(),
		}
		data, _ := json.Marshal(msg)
		hub.Broadcast(data)

		return mcp.NewToolResultText(fmt.Sprintf("Vigilance: Emergency Brake set to %v", engaged)), nil
	})

	// Add Map ID Tool
	s.AddTool(mcp.NewTool("map_id",
		mcp.WithDescription("Maps a source ID (e.g., Blender mesh) to a canonical target ID (e.g., Unity GameObject)"),
		mcp.WithString("source_id", mcp.Description("The ID to map from"), mcp.Required()),
		mcp.WithString("target_id", mcp.Description("The canonical ID to map to"), mcp.Required()),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if store.IsBraked() {
			return mcp.NewToolResultError("Vigilance: EMERGENCY_BRAKE_ACTIVE. Tool call rejected."), nil
		}
		sid := request.GetString("source_id", "")
		tid := request.GetString("target_id", "")
		log.Printf("[Vigilance] MAP_ID: %s -> %s", sid, tid)
		store.MapID(sid, tid)
		return mcp.NewToolResultText(fmt.Sprintf("Vigilance: Mapped %s to %s", sid, tid)), nil
	})

	// Add Save Session Tool
	s.AddTool(mcp.NewTool("save_session",
		mcp.WithDescription("Exports the current intent history to a JSON file"),
		mcp.WithString("path", mcp.Description("File path for the export (default: vigilance_session.json)")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		path := request.GetString("path", "vigilance_session.json")
		if err := store.SaveSession(path); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		log.Printf("[Vigilance] SESSION_SAVED: %s", path)
		return mcp.NewToolResultText(fmt.Sprintf("Vigilance: Session exported to %s", path)), nil
	})

	// Add Clear Intent Tool
	s.AddTool(mcp.NewTool("clear_intent",
		mcp.WithDescription("Removes a specific intent point from the active HUD"),
		mcp.WithString("id", mcp.Description("The ID of the point to clear"), mcp.Required()),
		mcp.WithString("agent_id", mcp.Description("The Agent ID that owns the point"), mcp.Required()),
		mcp.WithString("app_id", mcp.Description("Application/workspace scope for this point"), mcp.Required()),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id := request.GetString("id", "")
		aid := request.GetString("agent_id", "")
		appID := request.GetString("app_id", "")
		store.RemovePointForApp(appID, id, aid)
		return mcp.NewToolResultText(fmt.Sprintf("Vigilance: Cleared intent %s for %s", id, aid)), nil
	})

	// Add Set Summary Tool
	s.AddTool(mcp.NewTool("set_summary",
		mcp.WithDescription("Sets the high-level mission summary for the entire ecosystem"),
		mcp.WithString("summary", mcp.Description("Mission-level status update"), mcp.Required()),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		summary := request.GetString("summary", "")
		store.SetSummary(summary)
		return mcp.NewToolResultText("Vigilance: Mission summary updated"), nil
	})

	// Add Read Signals Tool (The Hand of God Listener)
	s.AddTool(mcp.NewTool("read_signals",
		mcp.WithDescription("Reads recent human-injected signals and override tokens from the Vigilance bus"),
		mcp.WithString("agent_id", mcp.Description("The Agent ID to check signals for"), mcp.Required()),
		mcp.WithString("app_id", mcp.Description("Application/workspace scope for signal lookup"), mcp.Required()),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		aid := request.GetString("agent_id", "")
		appID := strings.TrimSpace(request.GetString("app_id", ""))
		if appID == "" {
			return mcp.NewToolResultError("Vigilance: app_id is required for read_signals"), nil
		}
		signals := getHumanSignals(store, aid, appID)

		if len(signals) == 0 {
			return mcp.NewToolResultText("Vigilance: No active human signals detected."), nil
		}

		data, _ := json.Marshal(signals)
		return mcp.NewToolResultText(fmt.Sprintf("Vigilance: Active Signals: %s", string(data))), nil
	})

	// Add Unity Command Proxy (for Tracked Execution)
	s.AddTool(mcp.NewTool("unity_command",
		mcp.WithDescription("Executes a command on UnityVibeBridge while tracking intent in Vigilance"),
		mcp.WithString("action", mcp.Description("Unity action (e.g., object/rename, material/set-color)"), mcp.Required()),
		mcp.WithString("id", mcp.Description("Target object path or ID"), mcp.Required()),
		mcp.WithString("reasoning", mcp.Description("Why this action is being taken"), mcp.Required()),
		mcp.WithString("app_id", mcp.Description("Application/workspace scope")),
		mcp.WithString("params", mcp.Description("JSON encoded parameters")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if store.IsBraked() {
			return mcp.NewToolResultError("Vigilance: EMERGENCY_BRAKE_ACTIVE. Tool call rejected."), nil
		}
		action := request.GetString("action", "")
		id := request.GetString("id", "")
		reasoning := request.GetString("reasoning", "")
		paramsStr := request.GetString("params", "{}")

		// 1. Report to Store First
		p := models.IntentPoint{
			ID:         id,
			AppID:      request.GetString("app_id", ""),
			AgentID:    "vigilance_proxy",
			AgentType:  "Unity",
			Action:     "modify", // Default to modify for proxy commands
			Label:      fmt.Sprintf("Relay: %s", action),
			Reasoning:  reasoning,
			Confidence: 1.0,
			Timestamp:  time.Now(),
			Metadata:   map[string]any{"raw_action": action, "params": paramsStr},
		}
		store.Track(&p)

		// 2. Relay to Unity (Port 8085 Control Lane)
		url := fmt.Sprintf("http://127.0.0.1:8085/%s?path=%s", action, id)
		// Basic Relay - in production we'd parse paramsStr and add as query params
		resp, err := http.Get(url)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Unity Relay Failed: %v", err)), nil
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)

		return mcp.NewToolResultText(string(body)), nil
	})

	// Add Get Active Intents Tool (for Joint Attention awareness)
	s.AddTool(mcp.NewTool("get_active_intents",
		mcp.WithDescription("Returns all currently active intent points from all agents"),
		mcp.WithString("app_id", mcp.Description("Optional app scope filter")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		state := store.GetStateForApp(request.GetString("app_id", ""))
		data, _ := json.MarshalIndent(state, "", "  ")
		return mcp.NewToolResultText(string(data)), nil
	})

	// Add Get Mappings Tool
	s.AddTool(mcp.NewTool("get_mappings",
		mcp.WithDescription("Returns all current ID mappings (source -> canonical)"),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		state := store.GetState()
		data, _ := json.MarshalIndent(state.Mappings, "", "  ")
		return mcp.NewToolResultText(string(data)), nil
	})

	// Add Get Latest Frame Tool (for Visual Directing)
	s.AddTool(mcp.NewTool("get_latest_frame",
		mcp.WithDescription("Returns the most recent high-fidelity visual frame for a specific agent"),
		mcp.WithString("agent_id", mcp.Description("The Agent ID to query (e.g., unity_vision_broadcaster)"), mcp.Required()),
		mcp.WithString("app_id", mcp.Description("Application/workspace scope for the frame"), mcp.Required()),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		aid := request.GetString("agent_id", "")
		appID := request.GetString("app_id", "")
		frame := store.GetLatestFrameForApp(appID, aid)
		if frame == "" {
			return mcp.NewToolResultError(fmt.Sprintf("No frame available for agent %s", aid)), nil
		}
		return mcp.NewToolResultText(frame), nil
	})

	// Add Reset Bus Tool
	s.AddTool(mcp.NewTool("reset_bus",
		mcp.WithDescription("Wipes all active intent points and mappings from the bus"),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		store.Clear()
		return mcp.NewToolResultText("Vigilance: Bus reset successfully"), nil
	})

	// Add Track Frame Tool
	s.AddTool(mcp.NewTool("track_frame",
		mcp.WithDescription("Submits a high-fidelity visual frame (base64 encoded image) to the Vigilance bus for a specific agent"),
		mcp.WithString("agent_id", mcp.Description("The Agent ID providing the frame"), mcp.Required()),
		mcp.WithString("app_id", mcp.Description("Application/workspace scope for this frame"), mcp.Required()),
		mcp.WithString("frame", mcp.Description("The base64 encoded image data"), mcp.Required()),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if store.IsBraked() {
			return mcp.NewToolResultError("Vigilance: EMERGENCY_BRAKE_ACTIVE. Tool call rejected."), nil
		}
		aid := request.GetString("agent_id", "")
		appID := request.GetString("app_id", "")
		frameData := request.GetString("frame", "")
		store.SetLatestFrameForApp(appID, aid, frameData)

		// Broadcast to UI
		msg := map[string]string{
			"agent_id": aid,
			"app_id":   appID,
			"frame":    frameData,
		}
		data, _ := json.Marshal(msg)
		hub.Broadcast(data)

		log.Printf("[Vigilance] MCP_FRAME from %s (%d bytes)", aid, len(frameData))
		return mcp.NewToolResultText(fmt.Sprintf("Vigilance: Frame updated for %s", aid)), nil
	})

	// Add Track Thought Tool (The T-Junction Stream)
	s.AddTool(mcp.NewTool("track_thought",
		mcp.WithDescription("Streams a chunk of reasoning or internal thought to the Vigilance HUD for real-time observability"),
		mcp.WithString("agent_id", mcp.Description("Unique Agent ID"), mcp.Required()),
		mcp.WithString("app_id", mcp.Description("Application/workspace scope"), mcp.Required()),
		mcp.WithString("content", mcp.Description("The text chunk or token string"), mcp.Required()),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if store.IsBraked() {
			return mcp.NewToolResultError("Vigilance: EMERGENCY_BRAKE_ACTIVE. Tool call rejected."), nil
		}
		aid := request.GetString("agent_id", "")
		appID := request.GetString("app_id", "")
		content := request.GetString("content", "")

		// SECURITY: Scrub tokens before streaming to the HUD
		cleanContent := security.Scrub(content)

		tTime := time.Now().UnixMilli()
		store.RecordThought(intent.ThoughtLog{
			AppID:   appID,
			AgentID: aid,
			Content: cleanContent,
			Time:    tTime,
			Type:    "thought_stream",
		})

		// Broadcast to UI via Hub
		msg := map[string]any{
			"type":     "thought_stream",
			"app_id":   appID,
			"agent_id": aid,
			"content":  cleanContent,
			"time":     tTime,
		}
		data, _ := json.Marshal(msg)
		hub.Broadcast(data)

		return mcp.NewToolResultText(""), nil // Quiet return for high-frequency streaming
	})

	// Add Track Attention Tool (Live coordinate/metadata streaming)
	s.AddTool(mcp.NewTool("track_attention",
		mcp.WithDescription("Streams live visual/text attention coordinates and focus metadata to the HUD"),
		mcp.WithString("agent_id", mcp.Description("Unique Agent ID"), mcp.Required()),
		mcp.WithString("app_id", mcp.Description("Application/workspace scope"), mcp.Required()),
		mcp.WithNumber("x", mcp.Description("Focus X coordinate (0-100%)")),
		mcp.WithNumber("y", mcp.Description("Focus Y coordinate (0-100%)")),
		mcp.WithString("label", mcp.Description("Label for the focus target")),
		mcp.WithString("metadata", mcp.Description("JSON encoded focus metadata (e.g. bounding boxes)")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if store.IsBraked() {
			return mcp.NewToolResultError("Vigilance: EMERGENCY_BRAKE_ACTIVE. Tool call rejected."), nil
		}
		aid := request.GetString("agent_id", "")
		appID := request.GetString("app_id", "")
		x := request.GetFloat("x", -1)
		y := request.GetFloat("y", -1)
		label := request.GetString("label", "")
		metaStr := request.GetString("metadata", "{}")

		var meta map[string]any
		json.Unmarshal([]byte(metaStr), &meta)

		msg := map[string]any{
			"type":     "attention_stream",
			"app_id":   appID,
			"agent_id": aid,
			"x":        x,
			"y":        y,
			"label":    label,
			"metadata": meta,
			"time":     time.Now().UnixMilli(),
		}
		data, _ := json.Marshal(msg)
		hub.Broadcast(data)

		return mcp.NewToolResultText(""), nil
	})

	return s
}

func getHumanSignals(store *intent.Store, agentID, appID string) []string {
	history := store.GetThoughtHistoryForScope(appID, "")

	var signals []string
	for _, log := range history {
		if log.Type == "human_override" && (log.AgentID == agentID || log.AgentID == "all") {
			signals = append(signals, fmt.Sprintf("[%s] %s", time.UnixMilli(log.Time).Format("15:04:05"), log.Content))
		}
	}

	return signals
}
