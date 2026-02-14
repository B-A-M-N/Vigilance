package mcp

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/websocket"
)

func TestHub_OriginSecurity(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	server := httptest.NewServer(hub)
	defer server.Close()

	// 1. Valid Origin (127.0.0.1)
	// Gorilla websocket dialer doesn't set origin by default, so we set it manually
	header := http.Header{}
	header.Add("Origin", "http://127.0.0.1:8080")
	
	url := "ws" + server.URL[4:] // http -> ws
	
	wsValid, _, err := websocket.DefaultDialer.Dial(url, header)
	if err != nil {
		t.Fatalf("Failed to connect with valid origin: %v", err)
	}
	wsValid.Close()

	// 2. Invalid Origin (external site)
	headerInvalid := http.Header{}
	headerInvalid.Add("Origin", "http://evil-site.com")
	
	_, _, err = websocket.DefaultDialer.Dial(url, headerInvalid)
	if err == nil {
		t.Errorf("Expected connection failure with invalid origin, but it succeeded")
	} else {
		// Verify it's a handshake error (403 usually)
		// Gorilla returns "bad handshake" error
		if err.Error() != "websocket: bad handshake" {
			t.Logf("Got expected error: %v", err)
		}
	}
}
