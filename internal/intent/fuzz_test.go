package intent

import (
	"fmt"
	"math/rand"
	"os"
	"sync"
	"testing"
	"time"
	"vigilance/pkg/models"
)

func TestStore_Fuzz(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_fuzz_*.log")
	defer os.Remove(tempFile.Name())

	s, err := NewStore(tempFile.Name())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer s.Close()

	const numAgents = 500
	const opsPerAgent = 50
	
	var wg sync.WaitGroup
	wg.Add(numAgents)

	actions := []string{"inspect", "modify", "read", "move", "generate", "conflict"}
	
	for i := 0; i < numAgents; i++ {
		go func(agentID int) {
			defer wg.Done()
			aid := fmt.Sprintf("fuzz-agent-%d", agentID)
			
			for j := 0; j < opsPerAgent; j++ {
				op := rand.Intn(10)
				switch {
				case op < 7: // 70% Track
					s.Track(&models.IntentPoint{
						ID:          fmt.Sprintf("obj-%d", rand.Intn(100)),
						AgentID:     aid,
						Label:       fmt.Sprintf("Fuzz Obj %d", rand.Intn(1000)),
						Action:      actions[rand.Intn(len(actions))],
						Reasoning:   "Fuzzing the bus with random data to check for deadlocks",
						Confidence:  rand.Float64(),
						Timestamp:   time.Now(),
					})
				case op < 8: // 10% MapID
					s.MapID(fmt.Sprintf("src-%d", rand.Intn(50)), fmt.Sprintf("target-%d", rand.Intn(50)))
				case op < 9: // 10% SetSummary
					s.SetSummary(fmt.Sprintf("Mission Update %d", rand.Intn(100)))
				default: // 10% GetState
					s.GetState()
				}
				
				if rand.Intn(10) == 0 {
					time.Sleep(time.Duration(rand.Intn(5)) * time.Millisecond)
				}
			}
		}(i)
	}

	wg.Wait()
	
	state := s.GetState()
	t.Logf("Fuzz complete. Active points: %d, Mappings: %d", len(state.Points), len(state.Mappings))
}
