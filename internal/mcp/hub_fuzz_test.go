package mcp

import (
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestHub_SlowClient(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	server := httptest.NewServer(hub)
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http")

	// 1. Connect a slow client
	wsSlow, _, _ := websocket.DefaultDialer.Dial(url, nil)
	// We won't read from wsSlow, so its buffer will fill up.

	// 2. Connect a fast client
	wsFast, _, _ := websocket.DefaultDialer.Dial(url, nil)
	
	const numMessages = 100
	msg := []byte(`{"data": "test"}`)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < numMessages; i++ {
			_, _, err := wsFast.ReadMessage()
			if err != nil {
				return
			}
		}
	}()

	// 3. Broadcast messages
	start := time.Now()
	for i := 0; i < numMessages; i++ {
		hub.Broadcast(msg)
	}
	duration := time.Since(start)

	if duration > 1*time.Second {
		t.Errorf("Hub was blocked by slow client. Duration: %v", duration)
	}

	wsFast.Close()
	wsSlow.Close()
	wg.Wait()
}
