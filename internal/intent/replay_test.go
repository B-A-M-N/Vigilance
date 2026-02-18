package intent

import (
	"encoding/json"
	"os"
	"testing"
	"time"
	"vigilance/pkg/models"
)

func TestReplayLog(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_replay_*.log")
	tempPath := tempFile.Name()
	tempFile.Close()
	defer os.Remove(tempPath)

	// 1. Create a dummy log file with mixed content
	f, err := os.Create(tempPath)
	if err != nil {
		t.Fatalf("Failed to create dummy log: %v", err)
	}

	// Active Point (fresh)
	activePoint := models.IntentPoint{
		ID:        "active_1",
		AgentID:   "agent_1",
		Timestamp: time.Now(),
		Label:     "Active Point",
	}
	activeJSON, _ := json.Marshal(activePoint)
	f.Write(append(activeJSON, '\n'))

	// Stale Point (old)
	stalePoint := models.IntentPoint{
		ID:        "stale_1",
		AgentID:   "agent_1",
		Timestamp: time.Now().Add(-1 * time.Hour),
		Label:     "Stale Point",
	}
	staleJSON, _ := json.Marshal(stalePoint)
	f.Write(append(staleJSON, '\n'))

	// Mapping
	mapping := map[string]string{
		"type":      "mapping",
		"source_id": "blender_cube",
		"target_id": "unity_cube",
	}
	mappingJSON, _ := json.Marshal(mapping)
	f.Write(append(mappingJSON, '\n'))

	// Summary
	summary := map[string]string{
		"type":    "summary",
		"content": "Test Mission Summary",
	}
	summaryJSON, _ := json.Marshal(summary)
	f.Write(append(summaryJSON, '\n'))

	// Malformed Line
	f.Write([]byte("THIS IS NOT JSON\n"))
    f.Write([]byte(`{"type": "unknown"}` + "\n"))

	f.Close()

	// 2. Initialize Store (should trigger replayLog)
	store, err := NewStore(tempPath)
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}
	defer store.Close()

	// 3. Verify State
	state := store.GetState()

	// Check Points
	if len(state.Points) != 1 {
		t.Errorf("Expected 1 active point, got %d", len(state.Points))
	} else if len(state.Points) > 0 && state.Points[0].ID != "active_1" {
		t.Errorf("Expected active point ID 'active_1', got '%s'", state.Points[0].ID)
	}

	// Check Mappings
	if target, ok := state.Mappings["blender_cube"]; !ok || target != "unity_cube" {
		t.Errorf("Expected mapping blender_cube -> unity_cube, got %s", target)
	}

	// Check Summary
	if state.Summary != "Test Mission Summary" {
		t.Errorf("Expected summary 'Test Mission Summary', got '%s'", state.Summary)
	}
}