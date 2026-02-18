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
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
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
	DefaultTTL          = 30 * time.Second
	LogFile             = "vigilance.log"
	MaxFrameHistory     = 300 // ~30 seconds at 10fps
	defaultAuditHMACKey = "CHANGE_ME_VIGILANCE_DEV_HMAC_KEY"
)

type FrameHistory struct {
	Frames     []string
	Timestamps []int64
	Cursor     int
}

type ThoughtLog struct {
	AppID   string `json:"app_id,omitempty"`
	AgentID string `json:"agent_id"`
	Content string `json:"content"`
	Time    int64  `json:"time"`
	Type    string `json:"type"`
}

type ThoughtHistory struct {
	Logs   []ThoughtLog
	Cursor int
}

type AgentVelocity struct {
	LastAction string
	LastChange time.Time
	Velocity   float64 // Changes per second
}

type Store struct {
	mu             sync.RWMutex
	state          models.IntentState
	active         map[string]models.IntentPoint // Key: AppID + "::" + AgentID + "::" + ID
	agentRegistry  map[string]models.AgentInfo   // Key: AppID + "::" + AgentID, Value: Info
	latestFrames   map[string]string             // Key: AppID + "::" + AgentID, Value: Base64 frame
	frameHistory   map[string]*FrameHistory      // Key: AppID + "::" + AgentID, DVR Buffer
	thoughtHistory *ThoughtHistory               // Global thought ring buffer
	velocities     map[string]*AgentVelocity     // Key: AppID + "::" + AgentID, Anomaly Detection
	emergencyBrake bool                          // Global Kill Switch
	ttl            time.Duration
	logFile        *os.File
	logPath        string
	lastTicks      map[string]int64 // Key: AppID + "::" + AgentID + "::" + SessionID
	auditHead      [32]byte
	auditEntries   uint64
	auditHMACKey   []byte
	auditKeyID     string
	auditInsecure  bool
}

func normalizeAppID(appID string) string {
	trimmed := strings.TrimSpace(appID)
	if trimmed == "" {
		return "default"
	}
	return trimmed
}

func resolveAppIDFromMetadata(metadata map[string]any) string {
	if metadata == nil {
		return ""
	}

	keys := []string{"app_id", "appId", "workspace_id", "workspaceId", "project_id", "projectId", "application", "app", "source_app"}
	for _, key := range keys {
		if raw, ok := metadata[key].(string); ok {
			if trimmed := strings.TrimSpace(raw); trimmed != "" {
				return trimmed
			}
		}
	}

	for _, key := range []string{"context", "source", "origin"} {
		if nested, ok := metadata[key].(map[string]any); ok {
			if v := resolveAppIDFromMetadata(nested); v != "" {
				return v
			}
		}
	}

	return ""
}

func resolveMonotonicTickFromMetadata(metadata map[string]any) int64 {
	if metadata == nil {
		return 0
	}

	read := func(key string) (int64, bool) {
		raw, ok := metadata[key]
		if !ok {
			return 0, false
		}
		switch v := raw.(type) {
		case float64:
			return int64(v), true
		case float32:
			return int64(v), true
		case int:
			return int64(v), true
		case int64:
			return v, true
		case int32:
			return int64(v), true
		case string:
			if n, err := json.Number(strings.TrimSpace(v)).Int64(); err == nil {
				return n, true
			}
		}
		return 0, false
	}

	for _, key := range []string{"monotonic_tick", "monotonicTick", "tick"} {
		if tick, ok := read(key); ok && tick > 0 {
			return tick
		}
	}
	return 0
}

func inferAppIDFallback(sessionID, environment string) string {
	session := strings.TrimSpace(sessionID)
	if session != "" {
		return "session::" + session
	}

	env := strings.TrimSpace(environment)
	if env != "" {
		return "environment::" + env
	}

	return ""
}

func agentScopeKey(appID, agentID string) string {
	return normalizeAppID(appID) + "::" + agentID
}

func pointScopeKey(appID, agentID, id string) string {
	return normalizeAppID(appID) + "::" + agentID + "::" + id
}

func entityScopeKey(appID, id string) string {
	return normalizeAppID(appID) + "::" + id
}

func monotonicScopeKey(appID, agentID, sessionID string) string {
	normalizedSession := strings.TrimSpace(sessionID)
	if normalizedSession == "" {
		normalizedSession = "_"
	}
	return normalizeAppID(appID) + "::" + agentID + "::" + normalizedSession
}

func resolveAuditHMACKey() (key []byte, keyID string, insecure bool) {
	raw := strings.TrimSpace(os.Getenv("VIGILANCE_HMAC_KEY"))
	if raw == "" {
		raw = defaultAuditHMACKey
		insecure = true
	}
	key = []byte(raw)
	sum := sha256.Sum256(key)
	keyID = hex.EncodeToString(sum[:8])
	return key, keyID, insecure
}

func (s *Store) applyAuditChain(entry []byte) {
	payload := append([]byte{}, s.auditHead[:]...)
	payload = append(payload, entry...)
	next := sha256.Sum256(payload)
	s.auditHead = next
	s.auditEntries++
}

func (s *Store) appendAuditEntryLocked(entry []byte) {
	checksum := crc32.ChecksumIEEE(entry)
	line := fmt.Sprintf("%08x %s\n", checksum, string(entry))
	if _, err := s.logFile.Write([]byte(line)); err != nil {
		fmt.Fprintf(os.Stderr, "[Vigilance] CRITICAL: Failed to write to AOL: %v\n", err)
		return
	}
	s.applyAuditChain(entry)
}

func (s *Store) normalizePoint(p *models.IntentPoint) {
	if p == nil {
		return
	}

	if p.AppID == "" {
		p.AppID = resolveAppIDFromMetadata(p.Metadata)
	}
	if p.AppID == "" {
		p.AppID = inferAppIDFallback(p.SessionID, p.Environment)
	}
	p.AppID = normalizeAppID(p.AppID)
	if p.MonotonicTick <= 0 {
		p.MonotonicTick = resolveMonotonicTickFromMetadata(p.Metadata)
	}

	// 1. Alias Resolution
	if p.Action == "" && p.Metadata != nil {
		if act, ok := p.Metadata["cmd"].(string); ok {
			p.Action = act
		}
		if act, ok := p.Metadata["type"].(string); ok {
			p.Action = act
		}
	}

	if p.Reasoning == "" && p.Metadata != nil {
		if res, ok := p.Metadata["msg"].(string); ok {
			p.Reasoning = res
		}
		if res, ok := p.Metadata["thought"].(string); ok {
			p.Reasoning = res
		}
	}

	if p.ID == "" || p.ID == "global" {
		if mid, ok := p.Metadata["id"].(string); ok {
			p.ID = mid
		}
		if mid, ok := p.Metadata["target"].(string); ok {
			p.ID = mid
		}
	}

	// 2. Spatial Normalization from Metadata
	if p.Position == nil && p.Metadata != nil {
		x, xOk := p.Metadata["x"].(float64)
		y, yOk := p.Metadata["y"].(float64)
		if xOk && yOk {
			z, _ := p.Metadata["z"].(float64)
			p.Position = &models.Vector3{X: x, Y: y, Z: z}
		}
	}

	// 3. Vision Detection
	if p.Metadata != nil {
		if _, ok := p.Metadata["frame"].(string); ok {
			s.touchAgent(p.AppID, p.AgentID, "vision")
		}
		if _, ok := p.Metadata["image"].(string); ok {
			s.touchAgent(p.AppID, p.AgentID, "vision")
		}
	}

	if p.ID == "" {
		p.ID = "global"
	}

	if p.Action == "" {
		p.Action = "observe"
	}
}

func NewStore(logPath string) (*Store, error) {
	// AOL: Open in Append mode, create if doesn't exist
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open flight recorder: %w", err)
	}

	auditKey, auditKeyID, auditInsecure := resolveAuditHMACKey()

	s := &Store{
		state: models.IntentState{
			Mappings: make(map[string]string),
		},
		active:        make(map[string]models.IntentPoint),
		agentRegistry: make(map[string]models.AgentInfo),
		latestFrames:  make(map[string]string),
		frameHistory:  make(map[string]*FrameHistory),
		thoughtHistory: &ThoughtHistory{
			Logs:   make([]ThoughtLog, 500), // Last 500 tokens
			Cursor: 0,
		},
		velocities:    make(map[string]*AgentVelocity),
		ttl:           DefaultTTL,
		logFile:       f,
		logPath:       logPath,
		lastTicks:     make(map[string]int64),
		auditHMACKey:  auditKey,
		auditKeyID:    auditKeyID,
		auditInsecure: auditInsecure,
	}

	if s.auditInsecure {
		log.Printf("[Vigilance] WARN: VIGILANCE_HMAC_KEY not set, using insecure development key")
	}

	// Replay history to restore Mappings and Summary
	s.replayLog(logPath)

	// Start the Background TTL-Based Decay (The "Watchdog")
	go s.startCleanupTicker()

	return s, nil
}

// replayLog reads the AOL and reconstructs the in-memory state
func (s *Store) replayLog(logPath string) {
	f, err := os.Open(logPath)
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
				s.applyAuditChain([]byte(line))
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
		s.applyAuditChain([]byte(actualJSON))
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
			agentID, _ := generic["agent_id"].(string)
			content, _ := generic["content"].(string)
			thoughtType, _ := generic["thought_type"].(string)
			appID, _ := generic["app_id"].(string)
			ts, _ := generic["time"].(float64)
			tLog := ThoughtLog{
				AppID:   normalizeAppID(appID),
				AgentID: agentID,
				Content: content,
				Time:    int64(ts),
				Type:    thoughtType,
			}
			s.recordThoughtInRingLocked(tLog)
		}
	} else {
		// It's likely an IntentPoint
		var p models.IntentPoint
		if err := json.Unmarshal(content, &p); err == nil {
			s.normalizePoint(&p)
			if now.Sub(p.Timestamp) < s.ttl {
				s.active[pointScopeKey(p.AppID, p.AgentID, p.ID)] = p
			}
			if p.MonotonicTick > 0 {
				scope := monotonicScopeKey(p.AppID, p.AgentID, p.SessionID)
				if last, ok := s.lastTicks[scope]; !ok || p.MonotonicTick > last {
					s.lastTicks[scope] = p.MonotonicTick
				}
			}
			// Reconstitute Thought History from Log (ring only, no re-persist)
			s.recordThoughtInRingLocked(ThoughtLog{
				AppID:   p.AppID,
				AgentID: p.AgentID,
				Content: fmt.Sprintf("[%s] %s: %s", p.Action, p.Label, p.Reasoning),
				Time:    p.Timestamp.UnixMilli(),
				Type:    "intent_point",
			})
		}
	}
}

func (s *Store) touchAgent(appID, agentID string, capability string) {
	if agentID == "" || agentID == "system" {
		return
	}

	normalizedAppID := normalizeAppID(appID)
	agentKey := agentScopeKey(normalizedAppID, agentID)

	info, ok := s.agentRegistry[agentKey]
	if !ok {
		info = models.AgentInfo{
			AppID:        normalizedAppID,
			AgentID:      agentID,
			Capabilities: []string{},
		}
	}

	info.AppID = normalizedAppID
	info.AgentID = agentID
	info.LastSeen = time.Now()

	if capability != "" {
		exists := false
		for _, c := range info.Capabilities {
			if c == capability {
				exists = true
				break
			}
		}
		if !exists {
			info.Capabilities = append(info.Capabilities, capability)
		}
	}

	s.agentRegistry[agentKey] = info
}

func (s *Store) enforceMonotonicTick(point *models.IntentPoint) {
	if point == nil || point.MonotonicTick <= 0 {
		return
	}

	scope := monotonicScopeKey(point.AppID, point.AgentID, point.SessionID)
	last, ok := s.lastTicks[scope]
	if ok && point.MonotonicTick <= last {
		if point.Metadata == nil {
			point.Metadata = make(map[string]any)
		}
		point.Metadata["ordering_warning"] = "non_monotonic_tick"
		point.Metadata["monotonic_tick_violation"] = map[string]any{
			"scope":    scope,
			"last":     last,
			"incoming": point.MonotonicTick,
		}
		point.MonotonicTick = last + 1
	}

	s.lastTicks[scope] = point.MonotonicTick
}

func (s *Store) Track(point *models.IntentPoint) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Adaptive Ingestion: Normalize incoming points
	s.normalizePoint(point)

	s.touchAgent(point.AppID, point.AgentID, "logic")
	if point.TargetType == "spatial" || point.Position != nil {
		s.touchAgent(point.AppID, point.AgentID, "spatial")
	}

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

	s.enforceMonotonicTick(point)

	// 2. Anomaly Detection: Intent Velocity Analysis
	s.detectAnomalies(point)

	// 3. Shunt to Thought History for Global Sidebar
	s.recordThoughtLocked(ThoughtLog{
		AppID:   point.AppID,
		AgentID: point.AgentID,
		Content: fmt.Sprintf("[%s] %s: %s", point.Action, point.Label, point.Reasoning),
		Time:    point.Timestamp.UnixMilli(),
		Type:    "intent_point",
	})

	// Update Active State (The HUD View)
	key := pointScopeKey(point.AppID, point.AgentID, point.ID)
	s.active[key] = *point
	s.state.UpdatedAt = time.Now()

	// 4. Immediate Persistence: The AOL Write
	entry, err := json.Marshal(point)
	if err == nil {
		s.appendAuditEntryLocked(entry)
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

		for agentKey, info := range s.agentRegistry {
			if now.Sub(info.LastSeen) >= s.ttl*2 { // Agents persist slightly longer than points
				delete(s.agentRegistry, agentKey)
			}
		}

		s.state.UpdatedAt = now
		s.mu.Unlock()
	}
}

func (s *Store) detectAnomalies(p *models.IntentPoint) {
	velocityKey := agentScopeKey(p.AppID, p.AgentID)
	v, ok := s.velocities[velocityKey]
	if !ok {
		v = &AgentVelocity{LastAction: p.Action, LastChange: time.Now()}
		s.velocities[velocityKey] = v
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
				if p.Metadata == nil {
					p.Metadata = make(map[string]any)
				}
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
		if p.Metadata == nil {
			p.Metadata = make(map[string]any)
		}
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

func (s *Store) recordThoughtInRingLocked(log ThoughtLog) {
	appID := normalizeAppID(log.AppID)
	s.touchAgent(appID, log.AgentID, "thoughts")
	log.AppID = appID

	s.thoughtHistory.Logs[s.thoughtHistory.Cursor] = log
	s.thoughtHistory.Cursor = (s.thoughtHistory.Cursor + 1) % len(s.thoughtHistory.Logs)
}

func (s *Store) recordThoughtLocked(log ThoughtLog) {
	s.recordThoughtInRingLocked(log)
	log.AppID = normalizeAppID(log.AppID)

	// 4. Persistence: Log thought to AOL
	thoughtEvent := map[string]any{
		"type":         "thought",
		"app_id":       log.AppID,
		"agent_id":     log.AgentID,
		"content":      log.Content,
		"time":         log.Time,
		"thought_type": log.Type,
	}
	entry, _ := json.Marshal(thoughtEvent)
	s.appendAuditEntryLocked(entry)
}

func (s *Store) RecordThought(log ThoughtLog) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recordThoughtLocked(log)
}

func (s *Store) GetThoughtHistory() []ThoughtLog {
	return s.GetThoughtHistoryForScope("", "")
}

func (s *Store) GetThoughtHistoryForApp(appID string) []ThoughtLog {
	return s.GetThoughtHistoryForScope(appID, "")
}

func (s *Store) GetThoughtHistoryForScope(appID, agentID string) []ThoughtLog {
	s.mu.RLock()
	defer s.mu.RUnlock()

	normalizedAppID := strings.TrimSpace(appID)
	if normalizedAppID != "" {
		normalizedAppID = normalizeAppID(normalizedAppID)
	}
	normalizedAgentID := strings.TrimSpace(agentID)

	history := make([]ThoughtLog, 0, len(s.thoughtHistory.Logs))
	for i := 0; i < len(s.thoughtHistory.Logs); i++ {
		idx := (s.thoughtHistory.Cursor + i) % len(s.thoughtHistory.Logs)
		entry := s.thoughtHistory.Logs[idx]
		if entry.Content == "" {
			continue
		}

		if entry.AppID == "" {
			entry.AppID = "default"
		}
		if normalizedAppID != "" && normalizeAppID(entry.AppID) != normalizedAppID {
			continue
		}
		if normalizedAgentID != "" && entry.AgentID != normalizedAgentID {
			continue
		}

		history = append(history, entry)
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
	s.appendAuditEntryLocked(entry)
}

func (s *Store) GetState() models.IntentState {
	return s.GetStateForApp("")
}

func (s *Store) GetStateForApp(appID string) models.IntentState {
	s.mu.RLock()
	defer s.mu.RUnlock()

	now := time.Now()
	normalizedAppID := strings.TrimSpace(appID)
	if normalizedAppID != "" {
		normalizedAppID = normalizeAppID(normalizedAppID)
	}
	activePoints := make([]models.IntentPoint, 0, len(s.active))
	for _, p := range s.active {
		if now.Sub(p.Timestamp) < s.ttl && (normalizedAppID == "" || p.AppID == normalizedAppID) {
			activePoints = append(activePoints, p)
		}
	}

	activeAgents := make([]models.AgentInfo, 0, len(s.agentRegistry))
	for _, info := range s.agentRegistry {
		if now.Sub(info.LastSeen) < s.ttl*2 && (normalizedAppID == "" || info.AppID == normalizedAppID) {
			activeAgents = append(activeAgents, info)
		}
	}

	mappingsCopy := make(map[string]string)
	for k, v := range s.state.Mappings {
		mappingsCopy[k] = v
	}

	conflicts := s.detectConflicts(activePoints)

	return models.IntentState{
		Points:       activePoints,
		ActiveAgents: activeAgents,
		Mappings:     mappingsCopy,
		Conflicts:    conflicts,
		Summary:      s.state.Summary,
		UpdatedAt:    s.state.UpdatedAt,
	}
}

func (s *Store) detectConflicts(points []models.IntentPoint) []models.Conflict {
	entityMap := make(map[string][]models.IntentPoint)
	for _, p := range points {
		key := entityScopeKey(p.AppID, p.ID)
		entityMap[key] = append(entityMap[key], p)
	}

	var conflicts []models.Conflict
	for _, pts := range entityMap {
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
				AppID:    pts[0].AppID,
				EntityID: pts[0].ID,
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
	s.appendAuditEntryLocked(entry)
}

func (s *Store) GetAuditProof() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()

	headHex := hex.EncodeToString(s.auditHead[:])
	mac := hmac.New(sha256.New, s.auditHMACKey)
	mac.Write(s.auditHead[:])
	signature := hex.EncodeToString(mac.Sum(nil))

	return map[string]any{
		"entries":              s.auditEntries,
		"hash_chain_head":      headHex,
		"merkle_root":          headHex,
		"hmac_sha256":          signature,
		"algorithm":            "sha256_chain+hmac_sha256",
		"hmac_key_id":          s.auditKeyID,
		"insecure_default_key": s.auditInsecure,
	}
}

func (s *Store) GetHistory() []models.LogEntry {
	return s.GetHistoryForScope("", "")
}

func (s *Store) GetHistoryForApp(appID string) []models.LogEntry {
	return s.GetHistoryForScope(appID, "")
}

func (s *Store) GetHistoryForScope(appID, agentID string) []models.LogEntry {
	s.mu.RLock()
	logPath := s.logPath
	s.mu.RUnlock()

	f, err := os.Open(logPath)
	if err != nil {
		return nil
	}
	defer f.Close()

	normalizedAppID := strings.TrimSpace(appID)
	if normalizedAppID != "" {
		normalizedAppID = normalizeAppID(normalizedAppID)
	}
	normalizedAgentID := strings.TrimSpace(agentID)

	history := make([]models.LogEntry, 0)
	scanner := bufio.NewScanner(f)
	const maxCapacity = 1024 * 1024
	buf := make([]byte, 64*1024)
	scanner.Buffer(buf, maxCapacity)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 10 {
			continue
		}

		jsonStr := line
		if strings.Contains(line, " ") {
			jsonStr = line[strings.Index(line, " ")+1:]
		}

		var p models.IntentPoint
		if err := json.Unmarshal([]byte(jsonStr), &p); err != nil {
			continue
		}

		if p.AgentID == "" || p.ID == "" || p.Timestamp.IsZero() {
			continue
		}

		if p.AppID == "" {
			p.AppID = resolveAppIDFromMetadata(p.Metadata)
		}
		if p.AppID == "" {
			p.AppID = inferAppIDFallback(p.SessionID, p.Environment)
		}
		p.AppID = normalizeAppID(p.AppID)

		if normalizedAppID != "" && p.AppID != normalizedAppID {
			continue
		}
		if normalizedAgentID != "" && p.AgentID != normalizedAgentID {
			continue
		}

		history = append(history, models.LogEntry{
			IntentPoint: p,
			EntryID:     fmt.Sprintf("%d", len(history)),
		})
	}

	return history
}

func (s *Store) RemovePoint(id, agentID string) {
	s.RemovePointForApp("", id, agentID)
}

func (s *Store) RemovePointForApp(appID, id, agentID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.active, pointScopeKey(appID, agentID, id))
	s.state.UpdatedAt = time.Now()
}

func (s *Store) SetLatestFrame(agentID, frame string) {
	s.SetLatestFrameForApp("", agentID, frame)
}

func (s *Store) SetLatestFrameForApp(appID, agentID, frame string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	frameKey := agentScopeKey(appID, agentID)
	s.touchAgent(appID, agentID, "vision")
	s.latestFrames[frameKey] = frame

	// Update Circular DVR Buffer
	history, ok := s.frameHistory[frameKey]
	if !ok {
		history = &FrameHistory{
			Frames:     make([]string, MaxFrameHistory),
			Timestamps: make([]int64, MaxFrameHistory),
			Cursor:     0,
		}
		s.frameHistory[frameKey] = history
	}

	history.Frames[history.Cursor] = frame
	history.Timestamps[history.Cursor] = time.Now().UnixMilli()
	history.Cursor = (history.Cursor + 1) % MaxFrameHistory
}

func (s *Store) GetLatestFrame(agentID string) string {
	return s.GetLatestFrameForApp("", agentID)
}

func (s *Store) GetLatestFrameForApp(appID, agentID string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.latestFrames[agentScopeKey(appID, agentID)]
}

func (s *Store) GetFrameHistory(agentID string) ([]string, []int64) {
	return s.GetFrameHistoryForApp("", agentID)
}

func (s *Store) GetFrameHistoryForApp(appID, agentID string) ([]string, []int64) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	history, ok := s.frameHistory[agentScopeKey(appID, agentID)]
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
	logPath := s.logPath
	s.mu.RUnlock()

	f, err := os.Open(logPath)
	if err != nil {
		return err
	}
	defer f.Close()

	var history []interface{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 10 {
			continue
		}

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
