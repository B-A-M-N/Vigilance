package models

import "time"

type FocusLevel float64

type Vector3 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

type IntentPoint struct {
	Timestamp   time.Time      `json:"timestamp"`
	SessionID   string         `json:"session_id"`
	AgentID     string         `json:"agent_id"`
	AgentType   string         `json:"agent_type"`  // "Blender", "Unity", "Code", "Text"
	Environment string         `json:"environment"` // "UnityScene01", "main.go", etc.
	ID          string         `json:"id"`          // Entity ID (mesh name, file path, etc)
	TargetType  string         `json:"target_type"` // "spatial", "buffer"
	File        string         `json:"file,omitempty"`
	Line        int            `json:"line,omitempty"`
	Col         int            `json:"col,omitempty"`
	Label       string         `json:"label"`
	Action      string         `json:"action"` // "inspect", "move", "modify", "read", "generate"
	Reasoning   string         `json:"reasoning"`
	Strength    FocusLevel     `json:"strength"`
	Confidence  float64        `json:"confidence"`
	Position    *Vector3       `json:"position,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

type IntentState struct {
	Points    []IntentPoint     `json:"points"`
	Mappings  map[string]string `json:"mappings"` // id_a -> canonical_id
	Summary   string            `json:"summary"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// LogEntry is a persistent record for replay/analysis
type LogEntry struct {
	IntentPoint
	EntryID string `json:"entry_id"`
}
