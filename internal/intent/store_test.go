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
	tempFile, _ := os.CreateTemp("", "vigilance_test_*.log")
	defer os.Remove(tempFile.Name())

	s, err := NewStore(tempFile.Name())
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

	s.Track(&p)
	state := s.GetState()

	if len(state.Points) != 1 {
		t.Errorf("Expected 1 point, got %d", len(state.Points))
	}

	if len(state.Points) > 0 && state.Points[0].ID != "test-1" {
		t.Errorf("Expected ID test-1, got %s", state.Points[0].ID)
	}
}

func TestStore_Decay(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_*.log")
	defer os.Remove(tempFile.Name())

	s, err := NewStore(tempFile.Name())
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
	tempFile, _ := os.CreateTemp("", "vigilance_test_*.log")
	defer os.Remove(tempFile.Name())

	s, err := NewStore(tempFile.Name())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer s.Close()

	p := models.IntentPoint{
		ID:        "test-scrub",
		Label:     "Secret API_KEY=1234567890abcdef",
		Reasoning: "Found email user@example.com in logs",
	}

	s.Track(&p)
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
	tempFile, _ := os.CreateTemp("", "vigilance_test_*.log")
	defer os.Remove(tempFile.Name())

	s, err := NewStore(tempFile.Name())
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
				s.Track(&models.IntentPoint{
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

func TestStore_GetThoughtHistoryForScope_IsolatedByApp(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_*.log")
	defer os.Remove(tempFile.Name())

	s, err := NewStore(tempFile.Name())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer s.Close()

	s.RecordThought(ThoughtLog{AppID: "app-alpha", AgentID: "agent-1", Content: "alpha", Time: time.Now().UnixMilli(), Type: "thought_stream"})
	s.RecordThought(ThoughtLog{AppID: "app-beta", AgentID: "agent-1", Content: "beta", Time: time.Now().UnixMilli(), Type: "thought_stream"})
	s.RecordThought(ThoughtLog{AppID: "app-alpha", AgentID: "agent-2", Content: "alpha-2", Time: time.Now().UnixMilli(), Type: "thought_stream"})

	alpha := s.GetThoughtHistoryForScope("app-alpha", "")
	if len(alpha) != 2 {
		t.Fatalf("expected 2 app-alpha thought logs, got %d", len(alpha))
	}
	for _, entry := range alpha {
		if entry.AppID != "app-alpha" {
			t.Fatalf("unexpected app in scoped history: %s", entry.AppID)
		}
	}

	alphaAgent2 := s.GetThoughtHistoryForScope("app-alpha", "agent-2")
	if len(alphaAgent2) != 1 || alphaAgent2[0].AgentID != "agent-2" {
		t.Fatalf("expected one scoped thought for agent-2 in app-alpha, got %+v", alphaAgent2)
	}
}

func TestStore_GetHistoryForScope_IsolatedByApp(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_*.log")
	defer os.Remove(tempFile.Name())

	s, err := NewStore(tempFile.Name())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer s.Close()

	s.Track(&models.IntentPoint{
		AppID:     "app-alpha",
		AgentID:   "agent-1",
		ID:        "entity-1",
		Action:    "inspect",
		Label:     "alpha-entity",
		Reasoning: "alpha",
		Timestamp: time.Now(),
	})
	s.Track(&models.IntentPoint{
		AppID:     "app-beta",
		AgentID:   "agent-1",
		ID:        "entity-1",
		Action:    "inspect",
		Label:     "beta-entity",
		Reasoning: "beta",
		Timestamp: time.Now(),
	})

	alpha := s.GetHistoryForScope("app-alpha", "")
	if len(alpha) == 0 {
		t.Fatal("expected non-empty history for app-alpha")
	}
	for _, entry := range alpha {
		if entry.AppID != "app-alpha" {
			t.Fatalf("expected app-alpha history only, got app %s", entry.AppID)
		}
	}
}

func TestStore_MonotonicTickSoftEnforcement(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_*.log")
	defer os.Remove(tempFile.Name())

	s, err := NewStore(tempFile.Name())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer s.Close()

	first := models.IntentPoint{
		AppID:         "app-alpha",
		AgentID:       "agent-1",
		SessionID:     "sess-1",
		ID:            "entity-1",
		Action:        "inspect",
		Label:         "first",
		Reasoning:     "first",
		MonotonicTick: 10,
		Timestamp:     time.Now(),
	}
	s.Track(&first)

	second := models.IntentPoint{
		AppID:         "app-alpha",
		AgentID:       "agent-1",
		SessionID:     "sess-1",
		ID:            "entity-1",
		Action:        "inspect",
		Label:         "second",
		Reasoning:     "second",
		MonotonicTick: 9,
		Timestamp:     time.Now(),
	}
	s.Track(&second)

	if second.MonotonicTick != 11 {
		t.Fatalf("expected monotonic tick to auto-increment to 11, got %d", second.MonotonicTick)
	}
	if second.Metadata == nil {
		t.Fatalf("expected metadata warnings for non-monotonic tick")
	}
	if second.Metadata["ordering_warning"] != "non_monotonic_tick" {
		t.Fatalf("expected ordering warning, got %+v", second.Metadata)
	}
}

func TestStore_AuditProofAdvances(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_*.log")
	defer os.Remove(tempFile.Name())

	s, err := NewStore(tempFile.Name())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer s.Close()

	before := s.GetAuditProof()
	beforeEntries, _ := before["entries"].(uint64)
	beforeHead, _ := before["hash_chain_head"].(string)

	s.Track(&models.IntentPoint{
		AppID:     "app-alpha",
		AgentID:   "agent-1",
		ID:        "entity-1",
		Action:    "inspect",
		Label:     "proof",
		Reasoning: "proof",
		Timestamp: time.Now(),
	})

	after := s.GetAuditProof()
	afterEntries, _ := after["entries"].(uint64)
	afterHead, _ := after["hash_chain_head"].(string)
	sig, _ := after["hmac_sha256"].(string)

	if afterEntries <= beforeEntries {
		t.Fatalf("expected audit entries to increase, before=%d after=%d", beforeEntries, afterEntries)
	}
	if afterHead == "" || afterHead == beforeHead {
		t.Fatalf("expected hash chain head to update, before=%q after=%q", beforeHead, afterHead)
	}
	if len(sig) != 64 {
		t.Fatalf("expected sha256 hmac signature, got %q", sig)
	}
}
