package mcp

import (
	"os"
	"testing"
	"vigilance/internal/intent"
)

func TestTrackIntentTool(t *testing.T) {
	os.Remove("vigilance.log")
	defer os.Remove("vigilance.log")

	store, _ := intent.NewStore()
	server := NewVigilanceServer(store)

	if server == nil {
		t.Fatal("Failed to initialize Vigilance server")
	}
}