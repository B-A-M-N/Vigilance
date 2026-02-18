package intent

import (
	"encoding/json"
	"fmt"
	"hash/crc32"
	"os"
	"testing"
	"time"
	"vigilance/pkg/models"
)

func TestReplayLogWithIntegrity(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_integrity_*.log")
	tempPath := tempFile.Name()
	tempFile.Close() // Close so we can reopen for writing or use NewStore
	defer os.Remove(tempPath)

	// 1. Create a dummy log file with checksummed content
	f, err := os.Create(tempPath)
	if err != nil {
		t.Fatalf("Failed to create dummy log: %v", err)
	}

	writeLine := func(data interface{}) {
		b, _ := json.Marshal(data)
		checksum := crc32.ChecksumIEEE(b)
		f.Write([]byte(fmt.Sprintf("%08x %s\n", checksum, string(b))))
	}

	// Active Point (fresh)
	activePoint := models.IntentPoint{
		ID:        "active_1",
		AgentID:   "agent_1",
		Timestamp: time.Now(),
		Label:     "Active Point",
	}
	writeLine(activePoint)

	// Corrupted Line (invalid checksum)
	f.Write([]byte("deadbeef " + `{"id":"corrupt"}` + "\n"))

	// Mapping
	mapping := map[string]string{
		"type":      "mapping",
		"source_id": "blender_cube",
		"target_id": "unity_cube",
	}
	writeLine(mapping)

	f.Close()

	// 2. Initialize Store
	store, err := NewStore(tempPath)
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}
	defer store.Close()

	// 3. Verify State
	state := store.GetState()

	// Check Points (Corrupt line should be skipped)
	if len(state.Points) != 1 {
		t.Errorf("Expected 1 active point, got %d", len(state.Points))
	}

	// Check Mappings
	if target, ok := state.Mappings["blender_cube"]; !ok || target != "unity_cube" {
		t.Errorf("Expected mapping blender_cube -> unity_cube, got %s", target)
	}
}