package intent

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"
	"vigilance/pkg/models"
)

func TestStore_MemoryPressure(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_memory_*.log")
	defer os.Remove(tempFile.Name())

	s, err := NewStore(tempFile.Name())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer s.Close()

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	initialAlloc := ms.Alloc

	const iterations = 50000
	const numAgents = 100
	var wg sync.WaitGroup
	wg.Add(numAgents)

	for i := 0; i < numAgents; i++ {
		go func(agentID int) {
			defer wg.Done()
			aid := fmt.Sprintf("agent-%d", agentID)
			for j := 0; j < iterations/numAgents; j++ {
				s.Track(&models.IntentPoint{
					ID:        fmt.Sprintf("obj-%d", j%100), // High churn on 100 objects
					AgentID:   aid,
					Timestamp: time.Now(),
					Label:     "Memory Pressure Test",
					Reasoning: "Continuous intent updates to pressure the garbage collector and heap",
				})
			}
		}(i)
	}

	wg.Wait()

	// Give GC a moment to run
	runtime.GC()
	runtime.ReadMemStats(&ms)
	finalAlloc := ms.Alloc

	t.Logf("Initial Alloc: %d KB", initialAlloc/1024)
	t.Logf("Final Alloc (after GC): %d KB", finalAlloc/1024)
	
	// The store active map should only have numAgents * 100 entries max.
	// History/AOL is on disk.
	if finalAlloc > initialAlloc && (finalAlloc-initialAlloc) > 20*1024*1024 {
		t.Errorf("Significant memory growth detected: %d KB", (finalAlloc-initialAlloc)/1024)
	}
}
