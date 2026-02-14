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

func BenchmarkReplayLog_Massive(b *testing.B) {
	os.Remove("bench_vigilance.log")
	defer os.Remove("bench_vigilance.log")

	f, err := os.Create("bench_vigilance.log")
	if err != nil {
		b.Fatal(err)
	}

	writeLine := func(data interface{}) {
		b_data, _ := json.Marshal(data)
		checksum := crc32.ChecksumIEEE(b_data)
		f.Write([]byte(fmt.Sprintf("%08x %s\n", checksum, string(b_data))))
	}

	// 1. Generate a large log file (approx 100,000 entries)
	const numEntries = 100000
	now := time.Now()
	for i := 0; i < numEntries; i++ {
		p := models.IntentPoint{
			ID:        fmt.Sprintf("obj-%d", i%1000),
			AgentID:   fmt.Sprintf("agent-%d", i%10),
			Timestamp: now.Add(-time.Duration(i) * time.Second),
			Label:     "Benchmark Point",
		}
		writeLine(p)
	}
	f.Close()

	// 2. Measure Replay Time
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Create a mock store shell to trigger replay
		s := &Store{
			state: models.IntentState{
				Mappings: make(map[string]string),
			},
			active:  make(map[string]models.IntentPoint),
			ttl:     DefaultTTL,
		}
		
		// Use bench file
		os.Rename("bench_vigilance.log", LogFile)
		s.replayLog()
        os.Rename(LogFile, "bench_vigilance.log")
	}
}