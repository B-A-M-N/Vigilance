package mcp

import (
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
		return true // Allow all origins for the local Command Center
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

	// High-Fidelity Vision Streaming (MJPEG)
	frameSubs map[string]map[chan []byte]bool
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte, 256), // Buffered to prevent blocking broadcasters
		register:   make(chan *Client),
		unregister: make(chan *Client),
		frameSubs:  make(map[string]map[chan []byte]bool),
	}
}

func (h *Hub) SubscribeFrames(agentID string) chan []byte {
	h.mu.Lock()
	defer h.mu.Unlock()

	ch := make(chan []byte, 10) // Buffer a few frames
	if h.frameSubs[agentID] == nil {
		h.frameSubs[agentID] = make(map[chan []byte]bool)
	}
	h.frameSubs[agentID][ch] = true
	log.Printf("[Vigilance] Subscribed to vision stream: %s", agentID)
	return ch
}

func (h *Hub) UnsubscribeFrames(agentID string, ch chan []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if subs, ok := h.frameSubs[agentID]; ok {
		delete(subs, ch)
		if len(subs) == 0 {
			delete(h.frameSubs, agentID)
		}
	}
	close(ch)
	log.Printf("[Vigilance] Unsubscribed from vision stream: %s", agentID)
}

func (h *Hub) BroadcastFrame(agentID string, frame []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if subs, ok := h.frameSubs[agentID]; ok {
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