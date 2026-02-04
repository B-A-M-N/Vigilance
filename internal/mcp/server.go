package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"vigilance/internal/intent"
	"vigilance/pkg/models"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const VigilanceInstructions = `
# Vigilance Vision Protocol
You are an agent equipped with Real-time Intent Vision. To maintain alignment and security, you MUST:
1. Call 'track_intent' BEFORE performing any environment-altering action.
2. Provide high-fidelity context: agent_id, session_id, agent_type, environment, action, and confidence.
3. DATA MINIMIZATION: Log summarized intent. DO NOT log raw prompts, full file contents, or secrets.
4. REDACTION: The system scrubs PII/Secrets, but you are responsible for not sending them.
`

func NewVigilanceServer(store *intent.Store) *server.MCPServer {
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
		mcp.WithString("agent_type", mcp.Description("Blender, Unity, Code, Text"), mcp.Required()),
		mcp.WithString("environment", mcp.Description("Current scene/file context"), mcp.Required()),
		mcp.WithString("action", mcp.Description("inspect, move, modify, read, generate"), mcp.Required()),
		mcp.WithString("target_type", mcp.Description("spatial, buffer"), mcp.Required()),
		mcp.WithString("label", mcp.Description("Human label"), mcp.Required()),
		mcp.WithString("reasoning", mcp.Description("Detailed reasoning"), mcp.Required()),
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
		if strength < 0 { strength = 0 }
		if strength > 1 { strength = 1 }

		confidence := request.GetFloat("confidence", 1.0)
		if confidence < 0 { confidence = 0 }
		if confidence > 1 { confidence = 1 }

		p := models.IntentPoint{
			ID:          request.GetString("id", ""),
			AgentID:     request.GetString("agent_id", ""),
			SessionID:   request.GetString("session_id", ""),
			AgentType:   request.GetString("agent_type", ""),
			Environment: request.GetString("environment", ""),
			Action:      request.GetString("action", ""),
			TargetType:  request.GetString("target_type", ""),
			File:        request.GetString("file", ""),
			Line:        int(request.GetFloat("line", 0)),
			Col:         int(request.GetFloat("col", 0)),
			Label:       request.GetString("label", ""),
			Reasoning:   request.GetString("reasoning", ""),
			Strength:    models.FocusLevel(strength),
			Confidence:  confidence,
			Metadata:    make(map[string]any),
		}

		// Parse metadata if provided
		if metaStr := request.GetString("metadata", ""); metaStr != "" {
			var meta map[string]any
			if err := json.Unmarshal([]byte(metaStr), &meta); err == nil {
				p.Metadata = meta
			}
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
		}

		log.Printf("[Vigilance] MCP_TRACK [%s] -> %s (%s)", p.AgentID, p.Label, p.Action)
		store.Track(p)
		return mcp.NewToolResultText(fmt.Sprintf("Vigilance: Intent logged for %s", p.Label)), nil
	})

	// Add Map ID Tool
	s.AddTool(mcp.NewTool("map_id",
		mcp.WithDescription("Maps a source ID (e.g., Blender mesh) to a canonical target ID (e.g., Unity GameObject)"),
		mcp.WithString("source_id", mcp.Description("The ID to map from"), mcp.Required()),
		mcp.WithString("target_id", mcp.Description("The canonical ID to map to"), mcp.Required()),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id := request.GetString("id", "")
		aid := request.GetString("agent_id", "")
		store.RemovePoint(id, aid)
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

	// Add Get Active Intents Tool (for Joint Attention awareness)
	s.AddTool(mcp.NewTool("get_active_intents",
		mcp.WithDescription("Returns all currently active intent points from all agents"),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		state := store.GetState()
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

	// Add Reset Bus Tool
	s.AddTool(mcp.NewTool("reset_bus",
		mcp.WithDescription("Wipes all active intent points and mappings from the bus"),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		store.Clear()
		return mcp.NewToolResultText("Vigilance: Bus reset successfully"), nil
	})

	return s
}