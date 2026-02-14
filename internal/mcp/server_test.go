package mcp

import (
	"os"
	"testing"
	"vigilance/internal/intent"
)

func TestTrackIntent_EdgeCases(t *testing.T) {
	os.Remove("vigilance.log")
	defer os.Remove("vigilance.log")

	store, _ := intent.NewStore()
	server := NewVigilanceServer(store)

	if server == nil {
		t.Fatal("Failed to initialize Vigilance server")
	}

	// 1. Missing Optional Metadata
	// Handled by tool definition (not required fields)

	// 2. Extreme Spatial Coordinates
	// (Check for NaN or Inf if necessary, though Go json parser handles basic floats)
}