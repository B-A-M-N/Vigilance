package intent

import (
	"os"
	"testing"
	"vigilance/pkg/models"
)

func TestStore_ChaosDiskFull(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_chaos_*.log")
	defer os.Remove(tempFile.Name())

	s, err := NewStore(tempFile.Name())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	
	// Simulate disk full or closed file
	s.logFile.Close() 

	p := models.IntentPoint{
		ID:    "chaos-1",
		Label: "Chaos Test",
	}

	// This should not crash, but should log to stderr
	s.Track(&p)

	// In-memory state should still be updated
	state := s.GetState()
	found := false
	for _, pt := range state.Points {
		if pt.ID == "chaos-1" {
			found = true
			break
		}
	}
	
	if !found {
		t.Errorf("In-memory state was not updated during AOL failure")
	}
    
    // We don't close again in defer because we closed it manually
}
