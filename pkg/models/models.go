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

package models

import "time"

type FocusLevel float64

type Vector3 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

type IntentPoint struct {
	Timestamp     time.Time      `json:"timestamp"`
	SessionID     string         `json:"session_id"`
	MonotonicTick int64          `json:"monotonic_tick,omitempty"`
	AppID         string         `json:"app_id,omitempty"`
	AgentID       string         `json:"agent_id"`
	AgentType     string         `json:"agent_type"`          // "Blender", "Unity", "Code", "Text"
	Environment   string         `json:"environment"`         // "UnityScene01", "main.go", etc.
	ID            string         `json:"id"`                  // Entity ID (mesh name, file path, etc)
	TargetType    string         `json:"target_type"`         // "spatial", "buffer"
	ParentID      string         `json:"parent_id,omitempty"` // For recursive reasoning
	File          string         `json:"file,omitempty"`
	Line          int            `json:"line,omitempty"`
	Col           int            `json:"col,omitempty"`
	Label         string         `json:"label"`
	Intent        string         `json:"intent,omitempty"` // Alias for label used by some tools
	Action        string         `json:"action"`           // "inspect", "move", "modify", "read", "generate"
	Status        string         `json:"status,omitempty"` // "success", "failure", "pending"
	Media         string         `json:"media,omitempty"`  // Path or URL to media
	Reasoning     string         `json:"reasoning"`
	Strength      FocusLevel     `json:"strength"`
	Confidence    float64        `json:"confidence"`
	Position      *Vector3       `json:"position,omitempty"`
	Metadata      map[string]any `json:"metadata,omitempty"`
}

type Conflict struct {
	AppID    string   `json:"app_id,omitempty"`
	EntityID string   `json:"entity_id"`
	Agents   []string `json:"agents"`
	Actions  []string `json:"actions"`
	Severity string   `json:"severity"` // "high", "medium"
}

type AgentInfo struct {
	AppID        string    `json:"app_id,omitempty"`
	AgentID      string    `json:"agent_id"`
	Capabilities []string  `json:"capabilities"` // "vision", "logic", "spatial", "thoughts"
	LastSeen     time.Time `json:"last_seen"`
}

type IntentState struct {
	Points       []IntentPoint     `json:"points"`
	ActiveAgents []AgentInfo       `json:"active_agents"`
	Mappings     map[string]string `json:"mappings"` // id_a -> canonical_id
	Conflicts    []Conflict        `json:"conflicts"`
	Summary      string            `json:"summary"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// LogEntry is a persistent record for replay/analysis
type LogEntry struct {
	IntentPoint
	EntryID string `json:"entry_id"`
}
