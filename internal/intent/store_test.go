package intent

import (
	"os"
	"testing"
	"time"
	"vigilance/pkg/models"
)

func TestStore_Track(t *testing.T) {
	// Cleanup log
	os.Remove(LogFile)
	defer os.Remove(LogFile)

	s, err := NewStore()
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer s.Close()

	p := models.IntentPoint{
		ID:        "test-1",
		Label:     "Test Object",
		Strength:  0.8,
		Timestamp: time.Now(),
	}

	s.Track(p)
	state := s.GetState()

	if len(state.Points) != 1 {
		t.Errorf("Expected 1 point, got %d", len(state.Points))
	}

	if len(state.Points) > 0 && state.Points[0].ID != "test-1" {
		t.Errorf("Expected ID test-1, got %s", state.Points[0].ID)
	}
}

func TestStore_Decay(t *testing.T) {
	// Cleanup log
	os.Remove(LogFile)
	defer os.Remove(LogFile)

	s, err := NewStore()
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer s.Close()

	p := models.IntentPoint{
		ID:        "old-point",
		Timestamp: time.Now().Add(-1 * time.Hour), // Very old
	}

	s.mu.Lock()
	s.state.Points = append(s.state.Points, p)
	s.mu.Unlock()

	state := s.GetState()
	if len(state.Points) != 0 {
		t.Errorf("Expected 0 points after decay, got %d", len(state.Points))
	}
}

func TestStore_Scrubbing(t *testing.T) {
	os.Remove(LogFile)
	defer os.Remove(LogFile)

	s, err := NewStore()
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer s.Close()

	p := models.IntentPoint{
		ID:        "test-scrub",
		Label:     "Secret API_KEY=1234567890abcdef",
		Reasoning: "Found email user@example.com in logs",
	}

	s.Track(p)
	state := s.GetState()

	if len(state.Points) > 0 {
		if state.Points[0].Label == "Secret API_KEY=1234567890abcdef" {
			t.Errorf("Expected Label to be scrubbed")
		}
		if state.Points[0].Reasoning == "Found email user@example.com in logs" {
			t.Errorf("Expected Reasoning to be scrubbed")
		}
	}
}