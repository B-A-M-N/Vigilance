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

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"vigilance"
	"vigilance/internal/intent"
	"vigilance/internal/mcp"
	"vigilance/internal/security"
	"vigilance/pkg/models"

	"github.com/mark3labs/mcp-go/server"
)

var (
	startTime time.Time
	globalStore *intent.Store
)

// WireTap: Clones MCP traffic and redirects it to the real-time Hub (T-Junction)
func wireTap(hub *mcp.Hub, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			next.ServeHTTP(w, r)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		r.Body = io.NopCloser(bytes.NewBuffer(body))

		// Broadcast raw data to the High-Fidelity Hub
		// This allows observers (Unity/Blender) to "see" the AI's thoughts as they flow
		// SECURITY: Scrub the payload before broadcasting
		cleanPayload := security.Scrub(string(body))
		
		tLog := intent.ThoughtLog{
			AgentID:   "system", // Wiretap represents the raw protocol
			Content:   cleanPayload,
			Time:      time.Now().UnixMilli(),
			Type:      "wire_tap",
		}
		if globalStore != nil {
			globalStore.RecordThought(tLog)
		}

		msg := map[string]any{
			"type":      "wire_tap",
			"direction": "agent -> bus",
			"payload":   cleanPayload,
			"time":      tLog.Time,
		}
		data, _ := json.Marshal(msg)
		hub.Broadcast(data)

		next.ServeHTTP(w, r)
	})
}

func main() {
	startTime = time.Now()
	port := flag.Int("port", 8080, "Port for the Vigilance SSE server")
	flag.Parse()

		store, err := intent.NewStore()
		if err != nil {
			log.Fatalf("Failed to initialize intent store: %v", err)
		}
		globalStore = store
		hub := mcp.NewHub()
		go hub.Run()
		s := mcp.NewVigilanceServer(store, hub)
	
		baseURL := fmt.Sprintf("http://127.0.0.1:%d", *port)
	                sseServer := server.NewSSEServer(s, server.WithBaseURL(baseURL))

	mux := http.NewServeMux()
	mux.Handle("/sse", sseServer.SSEHandler())
	mux.Handle("/message", wireTap(hub, sseServer.MessageHandler()))
	mux.Handle("/ws", hub)

	// High-Fidelity MJPEG Vision Stream (The "Fast-Snapshot" Route)
	mux.HandleFunc("/stream/", func(w http.ResponseWriter, r *http.Request) {
		agentID := strings.TrimPrefix(r.URL.Path, "/stream/")
		if agentID == "" {
			http.Error(w, "Agent ID required", http.StatusBadRequest)
			return
		}

		// Use MJPEG content type
		w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=frame")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		ch := hub.SubscribeFrames(agentID)
		defer hub.UnsubscribeFrames(agentID, ch)

		for frame := range ch {
			fmt.Fprintf(w, "--frame\r\n")
			fmt.Fprintf(w, "Content-Type: image/jpeg\r\n")
			fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(frame))
			if _, err := w.Write(frame); err != nil {
				return
			}
			fmt.Fprintf(w, "\r\n")
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
	})

	        // High-Fidelity Frame Write API
	        mux.HandleFunc("/frame", func(w http.ResponseWriter, r *http.Request) {
	                if r.Method != http.MethodPost {
	                        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	                        return
	                }
	                var frame map[string]interface{}
	                if err := json.NewDecoder(r.Body).Decode(&frame); err != nil {
	                        http.Error(w, err.Error(), http.StatusBadRequest)
	                        return
	                }
	
	                // Store in the Bus for AI Querying
	                if agentID, ok := frame["agent_id"].(string); ok {
	                        if frameData, ok := frame["frame"].(string); ok {
	                                store.SetLatestFrame(agentID, frameData)

									// Broadcast raw bytes to MJPEG listeners
									if raw, err := base64.StdEncoding.DecodeString(frameData); err == nil {
										hub.BroadcastFrame(agentID, raw)
									}
	                        }
	                }
	
	                data, _ := json.Marshal(frame)
	                hub.Broadcast(data)
	                w.WriteHeader(http.StatusAccepted)
	        })
		// Serve React Build
	distFS, err := fs.Sub(vigilance.StaticAssets, "frontend/dist")
	if err != nil {
		log.Fatalf("Failed to create sub FS: %v", err)
	}
	mux.Handle("/", http.FileServer(http.FS(distFS)))

	// Real-time State
	mux.HandleFunc("/intent", func(w http.ResponseWriter, r *http.Request) {
		state := store.GetState()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(state)
	})

	// Basic Stats
	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		history := store.GetHistory()
		state := store.GetState()
		
		stats := map[string]any{
			"active_points":    len(state.Points),
			"total_history":    len(history),
			"mapping_count":    len(state.Mappings),
			"uptime_seconds":   time.Since(startTime).Seconds(),
		}
		
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(stats)
	})

	// Persistent History for Replay/Analysis
	mux.HandleFunc("/history", func(w http.ResponseWriter, r *http.Request) {
		history := store.GetHistory()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(history)
	})

	// DVR Frame History API
	mux.HandleFunc("/frame_history", func(w http.ResponseWriter, r *http.Request) {
		agentID := r.URL.Query().Get("agent_id")
		if agentID == "" {
			http.Error(w, "agent_id required", http.StatusBadRequest)
			return
		}
		frames, timestamps := store.GetFrameHistory(agentID)
		
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(map[string]any{
			"agent_id": agentID,
			"frames":   frames,
			"timestamps": timestamps,
		})
	})

	// DVR Thought History API
	mux.HandleFunc("/thought_history", func(w http.ResponseWriter, r *http.Request) {
		history := store.GetThoughtHistory()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(history)
	})

	// High-Fidelity Direct Write API
	mux.HandleFunc("/track", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var p models.IntentPoint
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if p.Timestamp.IsZero() { p.Timestamp = time.Now() }
		
		store.Track(p)
		w.WriteHeader(http.StatusAccepted)
	})

	// Hand of God: Human Override / Token Injection
	mux.HandleFunc("/inject", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			AgentID string `json:"agent_id"`
			Token   string `json:"token"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Security Hardening: Scrub the injected token
		cleanToken := security.Scrub(payload.Token)
		
		tLog := intent.ThoughtLog{
			AgentID: payload.AgentID,
			Content: cleanToken,
			Time:    time.Now().UnixMilli(),
			Type:    "human_override",
		}
		store.RecordThought(tLog)

		msg := map[string]any{
			"type":     "human_override",
			"agent_id": payload.AgentID,
			"content":  cleanToken,
			"time":     tLog.Time,
		}
		data, _ := json.Marshal(msg)
		hub.Broadcast(data)

		log.Printf("[Vigilance] HUMAN_INJECT [%s]: %s", payload.AgentID, cleanToken)
		w.WriteHeader(http.StatusAccepted)
	})

	// Global Emergency Brake
	mux.HandleFunc("/brake", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			Engaged bool `json:"engaged"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		store.SetEmergencyBrake(payload.Engaged)
		
		// Relay to Engine Control Lane (Port 8085)
		url := fmt.Sprintf("http://127.0.0.1:8085/system/brake?engaged=%v", payload.Engaged)
		go func() {
			resp, err := http.Get(url)
			if err == nil {
				resp.Body.Close()
			}
		}()

		msg := map[string]any{
			"type":    "emergency_brake",
			"engaged": payload.Engaged,
			"time":    time.Now().UnixMilli(),
		}
		data, _ := json.Marshal(msg)
		hub.Broadcast(data)
		w.WriteHeader(http.StatusAccepted)
	})

	// Remote Highlight Bridge (HUD -> Engine)
	mux.HandleFunc("/highlight", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			TargetID string `json:"target_id"`
			AgentID  string `json:"agent_id"`
			Active   bool   `json:"active"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Relay to Engine (Logic Lane Port 8085)
		url := fmt.Sprintf("http://127.0.0.1:8085/object/highlight?path=%s&active=%v", payload.TargetID, payload.Active)
		
		go func() {
			resp, err := http.Get(url)
			if err == nil {
				resp.Body.Close()
			}
		}()

		w.WriteHeader(http.StatusAccepted)
	})

	fmt.Printf("\n⚡ VIGILANCE HIGH-FIDELITY BUS ONLINE\n")
	fmt.Printf("------------------------------------------------\n")
	fmt.Printf("🖥️  DASHBOARD:      %s/\n", baseURL)
	fmt.Printf("📝 DIRECT_TRACK:   %s/track (POST)\n", baseURL)
	fmt.Printf("📜 REPLAY_STREAM:  %s/history (GET)\n", baseURL)
	fmt.Printf("------------------------------------------------\n")

	loggingMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/intent" {
			log.Printf("[Vigilance] %s %s", r.Method, r.URL.Path)
		}
		mux.ServeHTTP(w, r)
	})

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", *port),
		Handler: loggingMux,
	}

	// Handle graceful shutdown
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Vigilance server failed: %v", err)
		}
	}()

	// Remote Highlight Bridge (HUD -> Engine)
	mux.HandleFunc("/highlight", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			TargetID string `json:"target_id"`
			AgentID  string `json:"agent_id"`
			Active   bool   `json:"active"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Relay to Engine (Logic Lane Port 8085)
		url := fmt.Sprintf("http://127.0.0.1:8085/object/highlight?path=%s&active=%v", payload.TargetID, payload.Active)
		
		go func() {
			resp, err := http.Get(url)
			if err == nil {
				resp.Body.Close()
			}
		}()

		w.WriteHeader(http.StatusAccepted)
	})

	fmt.Printf("\n⚡ VIGILANCE HIGH-FIDELITY BUS ONLINE\n")
	fmt.Printf("------------------------------------------------\n")
	fmt.Printf("🖥️  DASHBOARD:      %s/\n", baseURL)
	fmt.Printf("📝 DIRECT_TRACK:   %s/track (POST)\n", baseURL)
	fmt.Printf("📜 REPLAY_STREAM:  %s/history (GET)\n", baseURL)
	fmt.Printf("------------------------------------------------\n")

	// Wait for interrupt signal
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	fmt.Printf("\n🛑 SHUTTING DOWN VIGILANCE...\n")
	store.SaveSession("vigilance_shutdown_backup.json")
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
}