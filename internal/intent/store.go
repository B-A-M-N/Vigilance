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
	"log"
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
	MaxFrameHistory = 300 // ~30 seconds at 10fps
)

type FrameHistory struct {
	Frames []string
	Timestamps []int64
	Cursor int
}

type ThoughtLog struct {
	AgentID string `json:"agent_id"`
	Content string `json:"content"`
	Time    int64  `json:"time"`
	Type    string `json:"type"`
}

type ThoughtHistory struct {
	Logs []ThoughtLog
	Cursor int
}

type AgentVelocity struct {
	LastAction string
	LastChange time.Time
	Velocity   float64 // Changes per second
}

type Store struct {
	mu           sync.RWMutex
	state        models.IntentState
	active       map[string]models.IntentPoint // Key: AgentID + ":" + ID
	latestFrames map[string]string            // Key: AgentID, Value: Base64 frame
	frameHistory map[string]*FrameHistory     // Key: AgentID, DVR Buffer
	thoughtHistory *ThoughtHistory            // Global thought ring buffer
	velocities   map[string]*AgentVelocity    // Key: AgentID, Anomaly Detection
	emergencyBrake bool                       // Global Kill Switch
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
		frameHistory: make(map[string]*FrameHistory),
		thoughtHistory: &ThoughtHistory{
			Logs: make([]ThoughtLog, 500), // Last 500 tokens
			Cursor: 0,
		},
		velocities:   make(map[string]*AgentVelocity),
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
		case "thought":
			tLog := ThoughtLog{
				AgentID: generic["agent_id"].(string),
				Content: generic["content"].(string),
				Time:    int64(generic["time"].(float64)),
				Type:    generic["thought_type"].(string),
			}
			// Load into ring buffer (RecordThought handles mutex, but we already have it here)
			s.thoughtHistory.Logs[s.thoughtHistory.Cursor] = tLog
			s.thoughtHistory.Cursor = (s.thoughtHistory.Cursor + 1) % len(s.thoughtHistory.Logs)
		}
	} else {
		// It's likely an IntentPoint
		var p models.IntentPoint
		if err := json.Unmarshal(content, &p); err == nil {
			if now.Sub(p.Timestamp) < s.ttl {
				s.active[p.AgentID+":"+p.ID] = p
			}
			// Reconstitute Thought History from Log
			s.RecordThought(ThoughtLog{
				AgentID: p.AgentID,
				Content: fmt.Sprintf("[%s] %s: %s", p.Action, p.Label, p.Reasoning),
				Time:    p.Timestamp.UnixMilli(),
				Type:    "intent_point",
			})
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

	// 2. Anomaly Detection: Intent Velocity Analysis
	s.detectAnomalies(&point)

	// 3. Shunt to Thought History for Global Sidebar
	s.RecordThought(ThoughtLog{
		AgentID: point.AgentID,
		Content: fmt.Sprintf("[%s] %s: %s", point.Action, point.Label, point.Reasoning),
		Time:    point.Timestamp.UnixMilli(),
		Type:    "intent_point",
	})

	// Update Active State (The HUD View)
	key := point.AgentID + ":" + point.ID
	s.active[key] = point
	s.state.UpdatedAt = time.Now()

	// 3. Immediate Persistence: The AOL Write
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

func (s *Store) detectAnomalies(p *models.IntentPoint) {
	v, ok := s.velocities[p.AgentID]
	if !ok {
		v = &AgentVelocity{LastAction: p.Action, LastChange: time.Now()}
		s.velocities[p.AgentID] = v
		return
	}

	if p.Action != v.LastAction {
		now := time.Now()
		dt := now.Sub(v.LastChange).Seconds()
		if dt > 0 {
			// Instantaneous velocity (changes per second)
			v.Velocity = 1.0 / dt
			
			// HEURISTIC: Destructive Shift Detection
			// If shifting from observation (read/inspect) to destruction (modify/generate) 
			// too fast (< 100ms), trigger alert.
			isObserving := v.LastAction == "read" || v.LastAction == "inspect"
			isModifying := p.Action == "modify" || p.Action == "generate" || p.Action == "move"
			
			if isObserving && isModifying && dt < 0.1 {
				if p.Metadata == nil { p.Metadata = make(map[string]any) }
				p.Metadata["anomaly"] = "high_velocity_destructive_shift"
				p.Metadata["alert"] = "TACTICAL_RED_ALERT"
				p.Confidence = 0.1 // Force low confidence
				fmt.Printf("[Vigilance] 🚨 ANOMALY DETECTED: Rapid destructive shift by %s\n", p.AgentID)
			}
		}
		v.LastAction = p.Action
		v.LastChange = now
	}

	// Auto-Brake: If confidence is extremely low on a destructive action, engage brake
	if p.Confidence < 0.2 && (p.Action == "modify" || p.Action == "generate") {
		s.emergencyBrake = true
		if p.Metadata == nil { p.Metadata = make(map[string]any) }
		p.Metadata["brake_status"] = "ENGAGED"
	}
}

func (s *Store) SetEmergencyBrake(engaged bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.emergencyBrake = engaged
	log.Printf("[Vigilance] EMERGENCY_BRAKE: %v", engaged)
}

func (s *Store) IsBraked() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.emergencyBrake
}

func (s *Store) RecordThought(log ThoughtLog) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.thoughtHistory.Logs[s.thoughtHistory.Cursor] = log
	s.thoughtHistory.Cursor = (s.thoughtHistory.Cursor + 1) % len(s.thoughtHistory.Logs)

	// 4. Persistence: Log thought to AOL
	thoughtEvent := map[string]any{
		"type":     "thought",
		"agent_id": log.AgentID,
		"content":  log.Content,
		"time":     log.Time,
		"thought_type": log.Type,
	}
	entry, _ := json.Marshal(thoughtEvent)
	checksum := crc32.ChecksumIEEE(entry)
	line := fmt.Sprintf("%08x %s\n", checksum, string(entry))
	s.logFile.Write([]byte(line))
}

func (s *Store) GetThoughtHistory() []ThoughtLog {
	s.mu.RLock()
	defer s.mu.RUnlock()

	history := make([]ThoughtLog, 0, len(s.thoughtHistory.Logs))
	for i := 0; i < len(s.thoughtHistory.Logs); i++ {
		idx := (s.thoughtHistory.Cursor + i) % len(s.thoughtHistory.Logs)
		if s.thoughtHistory.Logs[idx].Content != "" {
			history = append(history, s.thoughtHistory.Logs[idx])
		}
	}
	return history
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

	// Update Circular DVR Buffer
	history, ok := s.frameHistory[agentID]
	if !ok {
		history = &FrameHistory{
			Frames:     make([]string, MaxFrameHistory),
			Timestamps: make([]int64, MaxFrameHistory),
			Cursor:     0,
		}
		s.frameHistory[agentID] = history
	}

	history.Frames[history.Cursor] = frame
	history.Timestamps[history.Cursor] = time.Now().UnixMilli()
	history.Cursor = (history.Cursor + 1) % MaxFrameHistory
}

func (s *Store) GetLatestFrame(agentID string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.latestFrames[agentID]
}

func (s *Store) GetFrameHistory(agentID string) ([]string, []int64) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	history, ok := s.frameHistory[agentID]
	if !ok {
		return nil, nil
	}

	// Reconstruct the history in temporal order
	frames := make([]string, 0, MaxFrameHistory)
	timestamps := make([]int64, 0, MaxFrameHistory)

	for i := 0; i < MaxFrameHistory; i++ {
		idx := (history.Cursor + i) % MaxFrameHistory
		if history.Frames[idx] != "" {
			frames = append(frames, history.Frames[idx])
			timestamps = append(timestamps, history.Timestamps[idx])
		}
	}

	return frames, timestamps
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