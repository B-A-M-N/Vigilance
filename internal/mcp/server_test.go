package mcp

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
	"vigilance/internal/intent"
)

func TestTrackIntent_EdgeCases(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_*.log")
	defer os.Remove(tempFile.Name())

	store, _ := intent.NewStore(tempFile.Name())
	hub := NewHub()
	server := NewVigilanceServer(store, hub)

	if server == nil {
		t.Fatal("Failed to initialize Vigilance server")
	}

	// 1. Missing Optional Metadata
	// Handled by tool definition (not required fields)

	// 2. Extreme Spatial Coordinates
	// (Check for NaN or Inf if necessary, though Go json parser handles basic floats)
}

func TestGetHumanSignals_AppScoped(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_signals_*.log")
	defer os.Remove(tempFile.Name())

	store, err := intent.NewStore(tempFile.Name())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer store.Close()

	now := time.Now().UnixMilli()
	store.RecordThought(intent.ThoughtLog{AppID: "app-a", AgentID: "all", Content: "broadcast-app-a", Time: now, Type: "human_override"})
	store.RecordThought(intent.ThoughtLog{AppID: "app-a", AgentID: "agent-1", Content: "direct-app-a", Time: now + 1, Type: "human_override"})
	store.RecordThought(intent.ThoughtLog{AppID: "app-b", AgentID: "all", Content: "broadcast-app-b", Time: now + 2, Type: "human_override"})
	store.RecordThought(intent.ThoughtLog{AppID: "app-b", AgentID: "agent-1", Content: "direct-app-b", Time: now + 3, Type: "human_override"})
	store.RecordThought(intent.ThoughtLog{AppID: "app-a", AgentID: "agent-2", Content: "other-agent", Time: now + 4, Type: "human_override"})

	appASignals := getHumanSignals(store, "agent-1", "app-a")
	joinedAppA := strings.Join(appASignals, " | ")
	if !strings.Contains(joinedAppA, "broadcast-app-a") || !strings.Contains(joinedAppA, "direct-app-a") {
		t.Fatalf("expected app-a signals for agent-1, got: %q", joinedAppA)
	}
	if strings.Contains(joinedAppA, "app-b") {
		t.Fatalf("unexpected cross-app signal in app-a scope: %q", joinedAppA)
	}

	globalSignals := getHumanSignals(store, "agent-1", "")
	joinedGlobal := strings.Join(globalSignals, " | ")
	if !strings.Contains(joinedGlobal, "broadcast-app-a") ||
		!strings.Contains(joinedGlobal, "direct-app-a") ||
		!strings.Contains(joinedGlobal, "broadcast-app-b") ||
		!strings.Contains(joinedGlobal, "direct-app-b") {
		t.Fatalf("expected global scope to include all relevant app signals, got: %q", joinedGlobal)
	}
	if strings.Contains(joinedGlobal, "other-agent") {
		t.Fatalf("unexpected signal for different agent in global scope: %q", joinedGlobal)
	}
}

func TestReadSignals_RequiresAppID_APILevel(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_read_signals_*.log")
	defer os.Remove(tempFile.Name())

	store, err := intent.NewStore(tempFile.Name())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer store.Close()

	hub := NewHub()
	srv := NewVigilanceServer(store, hub)

	_ = srv.HandleMessage(context.Background(), []byte(`{
		"jsonrpc":"2.0",
		"id":1,
		"method":"initialize",
		"params":{
			"protocolVersion":"2025-03-26",
			"capabilities":{},
			"clientInfo":{"name":"test","version":"0"}
		}
	}`))

	resp := srv.HandleMessage(context.Background(), []byte(`{
		"jsonrpc":"2.0",
		"id":2,
		"method":"tools/call",
		"params":{
			"name":"read_signals",
			"arguments":{"agent_id":"agent-1"}
		}
		}`))

	encoded, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}

	if !strings.Contains(string(encoded), "app_id is required for read_signals") {
		t.Fatalf("expected app_id enforcement error, got: %s", string(encoded))
	}
}
