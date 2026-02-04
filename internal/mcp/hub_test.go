package mcp

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestHub(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	server := httptest.NewServer(hub)
	defer server.Close()

	// Convert http to ws
	url := "ws" + strings.TrimPrefix(server.URL, "http")

	// Connect first client
	ws1, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("Failed to connect ws1: %v", err)
	}
	defer ws1.Close()

	// Connect second client
	ws2, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("Failed to connect ws2: %v", err)
	}
	defer ws2.Close()

	// Give time for registration
	time.Sleep(50 * time.Millisecond)

	// Broadcast message
	msg := []byte(`{"frame": "test"}`)
	hub.Broadcast(msg)

	// Read from ws1
	_, p1, err := ws1.ReadMessage()
	if err != nil {
		t.Fatalf("Failed to read from ws1: %v", err)
	}
	if string(p1) != string(msg) {
		t.Errorf("Expected %s, got %s", msg, p1)
	}

	// Read from ws2
	_, p2, err := ws2.ReadMessage()
	if err != nil {
		t.Fatalf("Failed to read from ws2: %v", err)
	}
	if string(p2) != string(msg) {
		t.Errorf("Expected %s, got %s", msg, p2)
	}
}
