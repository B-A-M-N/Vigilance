package intent

import (
	"os"
	"testing"
)

func TestMapID_Collision(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_collision_*.log")
	defer os.Remove(tempFile.Name())

	s, _ := NewStore(tempFile.Name())
	defer s.Close()

	// 1. Blender maps 'Cube'
	s.MapID("blender:Cube", "UUID-123")
	
	// 2. Unity maps 'Cube'
	s.MapID("unity:Cube", "UUID-456")

	state := s.GetState()
	
	// If we use prefixes, there should be 2 distinct mappings
	if len(state.Mappings) != 2 {
		t.Errorf("Expected 2 mappings with prefixing, got %d", len(state.Mappings))
	}

	if state.Mappings["blender:Cube"] != "UUID-123" {
		t.Errorf("Blender mapping corrupted")
	}
}
