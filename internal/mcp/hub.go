package mcp

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	maxMessageSize = 2 * 1024 * 1024 // 2MB for high-fidelity frames
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		// Allow localhost and 127.0.0.1
		return strings.Contains(origin, "localhost") || strings.Contains(origin, "127.0.0.1")
	},
}

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

func (c *Client) writePump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				return
			}
		}
	}
}

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mu         sync.Mutex

	// Event-Driven Agent Discovery
	agentRegistry map[string]time.Time

	// High-Fidelity Vision Streaming (MJPEG)
	frameSubs map[string]map[chan []byte]bool
}

func normalizeAppID(appID string) string {
	trimmed := strings.TrimSpace(appID)
	if trimmed == "" {
		return "default"
	}
	return trimmed
}

func scopeKey(appID, agentID string) string {
	return normalizeAppID(appID) + "::" + agentID
}

func splitScopeKey(key string) (string, string) {
	parts := strings.SplitN(key, "::", 2)
	if len(parts) != 2 {
		return "default", key
	}
	return parts[0], parts[1]
}

func NewHub() *Hub {
	return &Hub{
		clients:       make(map[*Client]bool),
		broadcast:     make(chan []byte, 256), // Buffered to prevent blocking broadcasters
		register:      make(chan *Client),
		unregister:    make(chan *Client),
		agentRegistry: make(map[string]time.Time),
		frameSubs:     make(map[string]map[chan []byte]bool),
	}
}

func (h *Hub) TouchAgent(agentID string, capability string) {
	h.TouchAgentForApp("", agentID, capability)
}

func (h *Hub) TouchAgentForApp(appID, agentID string, capability string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if agentID == "" || agentID == "system" {
		return
	}

	normalizedAppID := normalizeAppID(appID)
	registryKey := scopeKey(normalizedAppID, agentID)
	lastSeen, exists := h.agentRegistry[registryKey]
	h.agentRegistry[registryKey] = time.Now()

	if !exists {
		for existingKey := range h.agentRegistry {
			existingAppID, existingID := splitScopeKey(existingKey)
			if existingAppID != normalizedAppID || existingID == agentID {
				continue
			}
			if strings.EqualFold(existingID, agentID) {
				log.Printf("[Vigilance] Agent ID case collision detected: existing=%q new=%q (kept distinct by design)", existingID, agentID)
				warn := map[string]any{
					"type":              "agent_case_collision_warning",
					"app_id":            normalizedAppID,
					"agent_id":          agentID,
					"existing_agent_id": existingID,
					"time":              time.Now().UnixMilli(),
				}
				warnData, _ := json.Marshal(warn)
				h.broadcast <- warnData
				break
			}
		}

		log.Printf("[Vigilance] New Agent Discovered via Hub: %s", agentID)
		// Broadcast registration event to frontend
		msg := map[string]any{
			"type":       "agent_registered",
			"app_id":     normalizedAppID,
			"agent_id":   agentID,
			"capability": capability,
			"time":       time.Now().UnixMilli(),
		}
		data, _ := json.Marshal(msg)
		h.broadcast <- data
	} else if capability != "" {
		// Potential capability upgrade?
		// Note: Hub doesn't store full capability list (Store does),
		// but we can broadcast it for UI reactivity.
		msg := map[string]any{
			"type":       "capability_upgraded",
			"app_id":     normalizedAppID,
			"agent_id":   agentID,
			"capability": capability,
			"time":       time.Now().UnixMilli(),
		}
		data, _ := json.Marshal(msg)

		// Throttle upgrade events if seen too recently
		if time.Since(lastSeen) > 5*time.Second {
			h.broadcast <- data
		}
	}
}

func (h *Hub) SubscribeFrames(agentID string) chan []byte {
	return h.SubscribeFramesForApp("", agentID)
}

func (h *Hub) SubscribeFramesForApp(appID, agentID string) chan []byte {
	h.mu.Lock()
	defer h.mu.Unlock()

	ch := make(chan []byte, 10) // Buffer a few frames
	frameKey := scopeKey(appID, agentID)
	if h.frameSubs[frameKey] == nil {
		h.frameSubs[frameKey] = make(map[chan []byte]bool)
	}
	h.frameSubs[frameKey][ch] = true
	log.Printf("[Vigilance] Subscribed to vision stream: %s", frameKey)
	return ch
}

func (h *Hub) UnsubscribeFrames(agentID string, ch chan []byte) {
	h.UnsubscribeFramesForApp("", agentID, ch)
}

func (h *Hub) UnsubscribeFramesForApp(appID, agentID string, ch chan []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	frameKey := scopeKey(appID, agentID)
	if subs, ok := h.frameSubs[frameKey]; ok {
		delete(subs, ch)
		if len(subs) == 0 {
			delete(h.frameSubs, frameKey)
		}
	}
	close(ch)
	log.Printf("[Vigilance] Unsubscribed from vision stream: %s", frameKey)
}

func (h *Hub) BroadcastFrame(agentID string, frame []byte) {
	h.BroadcastFrameForApp("", agentID, frame)
}

func (h *Hub) BroadcastFrameForApp(appID, agentID string, frame []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if subs, ok := h.frameSubs[scopeKey(appID, agentID)]; ok {
		for ch := range subs {
			select {
			case ch <- frame:
			default:
				// Slow consumer, skip frame
			}
		}
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("[Vigilance] WS Client Connected")
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
			log.Printf("[Vigilance] WS Client Disconnected")
		case message := <-h.broadcast:
			h.mu.Lock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					// Drop message if buffer full to avoid blocking others
					log.Printf("[Vigilance] WS Client Slow: dropping frame")
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) Broadcast(msg []byte) {
	select {
	case h.broadcast <- msg:
	default:
		log.Printf("[Vigilance] Hub broadcast buffer full: dropping frame")
	}
}

func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[Vigilance] WS Upgrade Error: %v", err)
		return
	}
	client := &Client{hub: h, conn: conn, send: make(chan []byte, 64)}
	h.register <- client
	go client.writePump()
}
