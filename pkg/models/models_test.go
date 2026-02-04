package models

import (
	"encoding/json"
	"testing"
)

func TestIntentPoint_JSON(t *testing.T) {
	p := IntentPoint{
		ID:         "test-id",
		TargetType: "buffer",
		File:       "main.go",
		Line:       42,
		Col:        10,
	}

	data, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("Failed to marshal IntentPoint: %v", err)
	}

	var p2 IntentPoint
	if err := json.Unmarshal(data, &p2); err != nil {
		t.Fatalf("Failed to unmarshal IntentPoint: %v", err)
	}

	if p2.TargetType != "buffer" {
		t.Errorf("Expected TargetType buffer, got %s", p2.TargetType)
	}
	if p2.File != "main.go" {
		t.Errorf("Expected File main.go, got %s", p2.File)
	}
	if p2.Line != 42 {
		t.Errorf("Expected Line 42, got %d", p2.Line)
	}
	if p2.Col != 10 {
		t.Errorf("Expected Col 10, got %d", p2.Col)
	}
}
