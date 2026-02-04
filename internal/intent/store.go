package intent

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
	"vigilance/internal/security"
	"vigilance/pkg/models"
)

const (
	DefaultTTL = 30 * time.Second
	LogFile    = "vigilance.log"
)

type Store struct {
	mu      sync.RWMutex
	state   models.IntentState
	ttl     time.Duration
	logFile *os.File
}

func NewStore() (*Store, error) {
	// AOL: Open in Append mode, create if doesn't exist
	f, err := os.OpenFile(LogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open flight recorder: %w", err)
	}

	s := &Store{
		state: models.IntentState{
			Points:   make([]models.IntentPoint, 0),
			Mappings: make(map[string]string),
		},
		ttl:     DefaultTTL,
		logFile: f,
	}

	// Replay history to restore Mappings and Summary
	s.replayLog()

	// Start the Background TTL-Based Decay (The "Watchdog")
	go s.startCleanupTicker()

	return s, nil
}

// replayLog reads the AOL and reconstructs the in-memory state
func (s *Store) replayLog() {
	f, err := os.Open(LogFile)
	if err != nil {
		if os.IsNotExist(err) {
			return // No log file yet, nothing to replay
		}
		fmt.Printf("Error opening log for replay: %v\n", err)
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	now := time.Now()

	// Temporary storage for points to check TTL at the end
	replayedPoints := make([]models.IntentPoint, 0)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		// We first try to detect if it's a special event or a standard intent point
		var generic map[string]interface{}
		if err := json.Unmarshal(line, &generic); err != nil {
			continue // Skip malformed lines
		}

		if eventType, ok := generic["type"].(string); ok {
			switch eventType {
			case "mapping":
				if src, ok := generic["source_id"].(string); ok {
					if target, ok := generic["target_id"].(string); ok {
						s.state.Mappings[src] = target
					}
				}
			case "summary":
				if content, ok := generic["content"].(string); ok {
					s.state.Summary = content
				}
			}
		} else {
			// It's likely an IntentPoint
			var p models.IntentPoint
			if err := json.Unmarshal(line, &p); err == nil {
				// Only keep if it's within strict TTL window relative to NOW
				// (simulating that the server restart was instant, or we just discard old stuff)
				if now.Sub(p.Timestamp) < s.ttl {
					replayedPoints = append(replayedPoints, p)
				}
			}
		}
	}

	// Update the state with valid points
	s.state.Points = replayedPoints
	s.state.UpdatedAt = now
	fmt.Printf("Replayed %d active points, %d mappings from log\n", len(replayedPoints), len(s.state.Mappings))
}

func (s *Store) Track(point models.IntentPoint) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1. Security Scrubbing (Redaction)
	// Note: We will use the optimized zero-copy scrubber in internal/security
	point.Reasoning = security.Scrub(point.Reasoning)
	point.Label = security.Scrub(point.Label)
	point.Metadata = security.ScrubMap(point.Metadata)

	if point.Timestamp.IsZero() {
		point.Timestamp = time.Now()
	}

	// Resolve Mapping
	if canonical, ok := s.state.Mappings[point.ID]; ok {
		if point.Metadata == nil {
			point.Metadata = make(map[string]any)
		}
		point.Metadata["original_id"] = point.ID
		point.ID = canonical
	}

	// Update Active State (The HUD View)
	found := false
	for i, p := range s.state.Points {
		if p.ID == point.ID && p.AgentID == point.AgentID {
			s.state.Points[i] = point
			found = true
			break
		}
	}
	if !found {
		s.state.Points = append(s.state.Points, point)
	}
	s.state.UpdatedAt = time.Now()

	// 2. Immediate Persistence: The AOL Write
	// We wrap the object in a simple JSON line for easy reconstruction
	entry, err := json.Marshal(point)
	if err == nil {
		s.logFile.Write(append(entry, '\n'))
	}
}

func (s *Store) startCleanupTicker() {
	ticker := time.NewTicker(s.ttl / 2) // Check more frequently than the TTL
	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		
		activePoints := make([]models.IntentPoint, 0)
		for _, p := range s.state.Points {
			// Prune "Stale Gaze"
			if now.Sub(p.Timestamp) < s.ttl {
				activePoints = append(activePoints, p)
			}
		}
		s.state.Points = activePoints
		s.state.UpdatedAt = now
		s.mu.Unlock()
	}
}

func (s *Store) MapID(sourceID, targetID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Mappings[sourceID] = targetID
	
	// Log the mapping event too
	mappingEvent := map[string]string{
		"type":      "mapping",
		"source_id": sourceID,
		"target_id": targetID,
		"timestamp": time.Now().Format(time.RFC3339),
	}
	entry, _ := json.Marshal(mappingEvent)
	s.logFile.Write(append(entry, '\n'))
}

func (s *Store) GetState() models.IntentState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	now := time.Now()
	activePoints := make([]models.IntentPoint, 0)
	for _, p := range s.state.Points {
		// Active visibility decay for the view
		if now.Sub(p.Timestamp) < s.ttl {
			activePoints = append(activePoints, p)
		}
	}
	
	mappingsCopy := make(map[string]string)
	for k, v := range s.state.Mappings {
		mappingsCopy[k] = v
	}

	return models.IntentState{
		Points:    activePoints,
		Mappings:  mappingsCopy,
		Summary:   s.state.Summary,
		UpdatedAt: s.state.UpdatedAt,
	}
}

func (s *Store) SetSummary(summary string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Summary = summary
	// Log summary change
	summaryEvent := map[string]string{
		"type":      "summary",
		"content":   summary,
		"timestamp": time.Now().Format(time.RFC3339),
	}
	entry, _ := json.Marshal(summaryEvent)
	s.logFile.Write(append(entry, '\n'))
}

func (s *Store) GetHistory() []models.LogEntry {
	// For now, we return empty history or read from file if needed.
	// The in-memory history slice was removed in favor of AOL.
	// If the frontend needs history, we might need to keep a small buffer or read the tail of the log.
	// For this specific iteration, we'll return an empty list to satisfy the interface 
	// until a proper log-reader is implemented.
	return []models.LogEntry{}
}

func (s *Store) RemovePoint(id, agentID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	newPoints := make([]models.IntentPoint, 0)
	for _, p := range s.state.Points {
		if p.ID == id && p.AgentID == agentID {
			continue
		}
		newPoints = append(newPoints, p)
	}
	s.state.Points = newPoints
	s.state.UpdatedAt = time.Now()
}

func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Points = make([]models.IntentPoint, 0)
	s.state.Mappings = make(map[string]string)
	s.state.Summary = ""
	s.state.UpdatedAt = time.Now()
}

func (s *Store) SaveSession(path string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	f, err := os.Open(LogFile)
	if err != nil {
		return err
	}
	defer f.Close()

	var history []interface{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var entry interface{}
		if err := json.Unmarshal(scanner.Bytes(), &entry); err == nil {
			history = append(history, entry)
		}
	}

	data, err := json.MarshalIndent(history, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func (s *Store) Close() error {
	return s.logFile.Close()
}
