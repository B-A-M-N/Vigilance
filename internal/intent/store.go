// Vigilance: Real-Time AI Intent Observability Hub
// Copyright (C) 2026 B-A-M-N
//
// This software is dual-licensed under the GNU AGPLv3 and a 
// Commercial "Work-or-Pay" Maintenance Agreement.
//
// You may use this file under the terms of the AGPLv3, provided 
// you meet all requirements (including source disclosure).
//
// For commercial use, or to keep your modifications private, 
// you must satisfy the requirements of the Commercial Path 
// as defined in the LICENSE file at the project root.

package intent

import (
	"bufio"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"os"
	"strings"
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
	mu           sync.RWMutex
	state        models.IntentState
	active       map[string]models.IntentPoint // Key: AgentID + ":" + ID
	latestFrames map[string]string            // Key: AgentID, Value: Base64 frame
	ttl          time.Duration
	logFile      *os.File
}

func NewStore() (*Store, error) {
	// AOL: Open in Append mode, create if doesn't exist
	f, err := os.OpenFile(LogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open flight recorder: %w", err)
	}

	s := &Store{
		state: models.IntentState{
			Mappings: make(map[string]string),
		},
		active:       make(map[string]models.IntentPoint),
		latestFrames: make(map[string]string),
		ttl:          DefaultTTL,
		logFile:      f,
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
	// Increase buffer size to handle large intent packets (up to 1MB)
	const maxCapacity = 1024 * 1024
	buf := make([]byte, 64*1024)
	scanner.Buffer(buf, maxCapacity)
	
	now := time.Now()

	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 10 {
			continue
		}

		// Format: [8-hex-checksum] [space] [json]
		parts := strings.SplitN(line, " ", 2)
		if len(parts) != 2 || len(parts[0]) != 8 {
			// Legacy raw JSON format
			var generic map[string]interface{}
			if err := json.Unmarshal([]byte(line), &generic); err == nil {
				s.processLogEntry(generic, []byte(line), now)
			}
			continue
		}

		// Verify Checksum
		checksumStr := parts[0]
		actualJSON := parts[1]
		
		var checksum uint32
		_, err := fmt.Sscanf(checksumStr, "%08x", &checksum)
		if err != nil {
			continue
		}

		if crc32.ChecksumIEEE([]byte(actualJSON)) != checksum {
			fmt.Printf("[Vigilance] AOL CORRUPTION DETECTED: skipping line\n")
			continue
		}

		var generic map[string]interface{}
		if err := json.Unmarshal([]byte(actualJSON), &generic); err != nil {
			continue 
		}
		s.processLogEntry(generic, []byte(actualJSON), now)
	}

	fmt.Printf("Replayed %d active points, %d mappings from log\n", len(s.active), len(s.state.Mappings))
}

func (s *Store) processLogEntry(generic map[string]interface{}, content []byte, now time.Time) {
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
		if err := json.Unmarshal(content, &p); err == nil {
			if now.Sub(p.Timestamp) < s.ttl {
				s.active[p.AgentID+":"+p.ID] = p
			}
		}
	}
}

func (s *Store) Track(point models.IntentPoint) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Handle Intent/Label alias
	if point.Label == "" && point.Intent != "" {
		point.Label = point.Intent
	}

	// 1. Security Scrubbing (Redaction)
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
	key := point.AgentID + ":" + point.ID
	s.active[key] = point
	s.state.UpdatedAt = time.Now()

	// 2. Immediate Persistence: The AOL Write
	entry, err := json.Marshal(point)
	if err == nil {
		checksum := crc32.ChecksumIEEE(entry)
		line := fmt.Sprintf("%08x %s\n", checksum, string(entry))
		_, err = s.logFile.Write([]byte(line))
		if err != nil {
			fmt.Fprintf(os.Stderr, "[Vigilance] CRITICAL: Failed to write to AOL: %v\n", err)
			// We continue to update in-memory state so the HUD stays live,
			// but we've warned about the persistence failure.
		}
	}
}

func (s *Store) startCleanupTicker() {
	ticker := time.NewTicker(s.ttl / 2)
	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		
		for key, p := range s.active {
			if now.Sub(p.Timestamp) >= s.ttl {
				delete(s.active, key)
			}
		}
		s.state.UpdatedAt = now
		s.mu.Unlock()
	}
}

func (s *Store) MapID(sourceID, targetID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Mappings[sourceID] = targetID
	
	mappingEvent := map[string]string{
		"type":      "mapping",
		"source_id": sourceID,
		"target_id": targetID,
		"timestamp": time.Now().Format(time.RFC3339),
	}
	entry, _ := json.Marshal(mappingEvent)
	checksum := crc32.ChecksumIEEE(entry)
	line := fmt.Sprintf("%08x %s\n", checksum, string(entry))
	s.logFile.Write([]byte(line))
}

func (s *Store) GetState() models.IntentState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	now := time.Now()
	activePoints := make([]models.IntentPoint, 0, len(s.active))
	for _, p := range s.active {
		if now.Sub(p.Timestamp) < s.ttl {
			activePoints = append(activePoints, p)
		}
	}
	
	mappingsCopy := make(map[string]string)
	for k, v := range s.state.Mappings {
		mappingsCopy[k] = v
	}

	conflicts := s.detectConflicts(activePoints)

	return models.IntentState{
		Points:    activePoints,
		Mappings:  mappingsCopy,
		Conflicts: conflicts,
		Summary:   s.state.Summary,
		UpdatedAt: s.state.UpdatedAt,
	}
}

func (s *Store) detectConflicts(points []models.IntentPoint) []models.Conflict {
	entityMap := make(map[string][]models.IntentPoint)
	for _, p := range points {
		entityMap[p.ID] = append(entityMap[p.ID], p)
	}

	var conflicts []models.Conflict
	for id, pts := range entityMap {
		if len(pts) < 2 {
			continue
		}

		// Multiple agents on same entity
		agents := make([]string, 0)
		actions := make([]string, 0)
		hasWrite := false
		
		for _, p := range pts {
			agents = append(agents, p.AgentID)
			actions = append(actions, p.Action)
			if p.Action == "modify" || p.Action == "generate" || p.Action == "move" {
				hasWrite = true
			}
		}

		// If at least one is a write action, it's a potential conflict
		if hasWrite {
			severity := "medium"
			// If multiple are write actions, it's high severity
			writeCount := 0
			for _, a := range actions {
				if a == "modify" || a == "generate" || a == "move" {
					writeCount++
				}
			}
			if writeCount > 1 {
				severity = "high"
			}

			conflicts = append(conflicts, models.Conflict{
				EntityID: id,
				Agents:   agents,
				Actions:  actions,
				Severity: severity,
			})
		}
	}
	return conflicts
}

func (s *Store) SetSummary(summary string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Summary = summary
	summaryEvent := map[string]string{
		"type":      "summary",
		"content":   summary,
		"timestamp": time.Now().Format(time.RFC3339),
	}
	entry, _ := json.Marshal(summaryEvent)
	checksum := crc32.ChecksumIEEE(entry)
	line := fmt.Sprintf("%08x %s\n", checksum, string(entry))
	s.logFile.Write([]byte(line))
}

func (s *Store) GetHistory() []models.LogEntry {
	return []models.LogEntry{}
}

func (s *Store) RemovePoint(id, agentID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.active, agentID+":"+id)
	s.state.UpdatedAt = time.Now()
}

func (s *Store) SetLatestFrame(agentID, frame string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.latestFrames[agentID] = frame
}

func (s *Store) GetLatestFrame(agentID string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.latestFrames[agentID]
}

func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.active = make(map[string]models.IntentPoint)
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
		line := scanner.Text()
		if len(line) < 10 { continue }
		
		jsonStr := line
		if strings.Contains(line, " ") {
			jsonStr = line[strings.Index(line, " ")+1:]
		}

		var entry interface{}
		if err := json.Unmarshal([]byte(jsonStr), &entry); err == nil {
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