package intent

import (
	"os"
	"testing"
	"vigilance/pkg/models"
)

func TestStore_ConflictDetection(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_conflict_*.log")
	defer os.Remove(tempFile.Name())

	s, _ := NewStore(tempFile.Name())
	defer s.Close()

	// 1. Agent 1 is reading Cube
	s.Track(&models.IntentPoint{
		ID:      "Cube",
		AgentID: "agent-1",
		Action:  "read",
	})

	// 2. Agent 2 is modifying Cube (Medium Conflict)
	s.Track(&models.IntentPoint{
		ID:      "Cube",
		AgentID: "agent-2",
		Action:  "modify",
	})

	state := s.GetState()
	if len(state.Conflicts) != 1 {
		t.Errorf("Expected 1 conflict, got %d", len(state.Conflicts))
	} else if state.Conflicts[0].Severity != "medium" {
		t.Errorf("Expected medium severity, got %s", state.Conflicts[0].Severity)
	}

	// 3. Agent 3 is also modifying Cube (High Conflict)
	s.Track(&models.IntentPoint{
		ID:      "Cube",
		AgentID: "agent-3",
		Action:  "modify",
	})

	state = s.GetState()
	if len(state.Conflicts) != 1 {
		t.Errorf("Expected 1 conflict group, got %d", len(state.Conflicts))
	} else if state.Conflicts[0].Severity != "high" {
		t.Errorf("Expected high severity, got %s", state.Conflicts[0].Severity)
	}
}
