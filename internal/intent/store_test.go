package intent

import (
	"fmt"
	"os"
	"sync"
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

func TestStore_StressLoad(t *testing.T) {
	os.Remove(LogFile)
	defer os.Remove(LogFile)

	s, err := NewStore()
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer s.Close()

	const numAgents = 100
	const intentsPerAgent = 10
	var wg sync.WaitGroup
	wg.Add(numAgents)

	for i := 0; i < numAgents; i++ {
		go func(agentID int) {
			defer wg.Done()
			aid := fmt.Sprintf("agent-%d", agentID)
			for j := 0; j < intentsPerAgent; j++ {
				s.Track(models.IntentPoint{
					ID:      fmt.Sprintf("obj-%d", j),
					AgentID: aid,
					Label:   "Stress Test",
				})
			}
		}(i)
	}

	wg.Wait()
	state := s.GetState()
	// Each agent should have 1 active point (the last one tracked for that ID/AgentID combo)
	// But our Track logic: if p.ID == point.ID && p.AgentID == point.AgentID, it updates.
	// So each agent has intents for obj-0 to obj-9.
	// That means 100 agents * 10 unique objects = 1000 points.
	if len(state.Points) != numAgents*intentsPerAgent {
		t.Errorf("Expected %d points, got %d", numAgents*intentsPerAgent, len(state.Points))
	}
}