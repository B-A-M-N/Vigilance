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
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"sync"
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
	startTime        time.Time
	globalStore      *intent.Store
	dashboardOpenMu  sync.Mutex
	dashboardOpened  bool
	dashboardOpening bool
)

func shouldAutoOpenDashboard() bool {
	raw := strings.TrimSpace(strings.ToLower(os.Getenv("VIGILANCE_AUTO_OPEN")))
	if raw == "" {
		return true
	}
	switch raw {
	case "0", "false", "off", "no":
		return false
	default:
		return true
	}
}

func openURLInBrowser(url string) error {
	var commands [][]string
	switch runtime.GOOS {
	case "windows":
		commands = [][]string{{"cmd", "/c", "start", "", url}}
	case "darwin":
		commands = [][]string{{"open", url}}
	default:
		commands = [][]string{{"xdg-open", url}, {"gio", "open", url}}
	}

	var lastErr error
	for _, parts := range commands {
		cmd := exec.Command(parts[0], parts[1:]...)
		if err := cmd.Start(); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("no browser launcher available")
	}
	return lastErr
}

func maybeAutoOpenDashboard(baseURL string) {
	if !shouldAutoOpenDashboard() {
		return
	}

	dashboardOpenMu.Lock()
	if dashboardOpened || dashboardOpening {
		dashboardOpenMu.Unlock()
		return
	}
	dashboardOpening = true
	dashboardOpenMu.Unlock()

	go func() {
		err := openURLInBrowser(baseURL)

		dashboardOpenMu.Lock()
		defer dashboardOpenMu.Unlock()
		if err != nil {
			dashboardOpening = false
			log.Printf("[Vigilance] Dashboard auto-open skipped: %v", err)
			return
		}
		dashboardOpening = false
		dashboardOpened = true
		log.Printf("[Vigilance] Dashboard auto-opened: %s", baseURL)
	}()
}

// WireTap: Clones MCP traffic and redirects it to the real-time Hub (T-Junction)
func wireTap(hub *mcp.Hub, next http.Handler, dashboardURL string) http.Handler {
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

		// AUTOMATIC AGENT DISCOVERY: Parse AgentID from MCP traffic
		detectedAgent := "system"
		detectedAppID := ""
		var mcpReq struct {
			Method string `json:"method"`
			Params struct {
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		if err := json.Unmarshal(body, &mcpReq); err == nil {
			if mcpReq.Method == "initialize" {
				maybeAutoOpenDashboard(dashboardURL)
			}
			if aid, ok := mcpReq.Params.Arguments["agent_id"].(string); ok {
				detectedAgent = aid
				if appID, ok := mcpReq.Params.Arguments["app_id"].(string); ok {
					detectedAppID = appID
				}
				hub.TouchAgentForApp(detectedAppID, aid, "logic")
			}
		}

		tLog := intent.ThoughtLog{
			AppID:   detectedAppID,
			AgentID: detectedAgent,
			Content: cleanPayload,
			Time:    time.Now().UnixMilli(),
			Type:    "wire_tap",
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

func shouldSyncResponse(r *http.Request, forced bool) bool {
	if forced {
		return true
	}
	raw := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("sync")))
	if raw == "1" || raw == "true" || raw == "yes" || raw == "on" {
		return true
	}
	prefer := strings.ToLower(r.Header.Get("Prefer"))
	return strings.Contains(prefer, "return=representation")
}

func parseMonotonicTick(raw map[string]any) int64 {
	read := func(key string) (int64, bool) {
		val, ok := raw[key]
		if !ok {
			return 0, false
		}
		switch v := val.(type) {
		case float64:
			return int64(v), true
		case float32:
			return int64(v), true
		case int:
			return int64(v), true
		case int64:
			return v, true
		case int32:
			return int64(v), true
		case json.Number:
			if n, err := v.Int64(); err == nil {
				return n, true
			}
		case string:
			if n, err := json.Number(strings.TrimSpace(v)).Int64(); err == nil {
				return n, true
			}
		}
		return 0, false
	}

	for _, key := range []string{"monotonic_tick", "monotonicTick", "tick"} {
		if v, ok := read(key); ok && v > 0 {
			return v
		}
	}
	return 0
}

func readFirstString(raw map[string]any, keys ...string) string {
	for _, key := range keys {
		val, ok := raw[key]
		if !ok {
			continue
		}
		if s, ok := val.(string); ok {
			trimmed := strings.TrimSpace(s)
			if trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}

func readFirstFloat(raw map[string]any, keys ...string) (float64, bool) {
	for _, key := range keys {
		val, ok := raw[key]
		if !ok {
			continue
		}
		switch v := val.(type) {
		case float64:
			return v, true
		case float32:
			return float64(v), true
		case int:
			return float64(v), true
		case int64:
			return float64(v), true
		case int32:
			return float64(v), true
		case json.Number:
			if n, err := v.Float64(); err == nil {
				return n, true
			}
		case string:
			if n, err := json.Number(strings.TrimSpace(v)).Float64(); err == nil {
				return n, true
			}
		}
	}
	return 0, false
}

func parseEventTimestamp(raw map[string]any) time.Time {
	if ts := readFirstString(raw, "timestamp", "time", "ts"); ts != "" {
		if parsed, err := time.Parse(time.RFC3339Nano, ts); err == nil {
			return parsed
		}
		if parsed, err := time.Parse(time.RFC3339, ts); err == nil {
			return parsed
		}
		if numeric, err := json.Number(ts).Int64(); err == nil {
			if numeric > 999999999999 {
				return time.UnixMilli(numeric)
			}
			return time.Unix(numeric, 0)
		}
	}

	if n, ok := readFirstFloat(raw, "timestamp", "time", "ts"); ok {
		epoch := int64(n)
		if epoch > 999999999999 {
			return time.UnixMilli(epoch)
		}
		if epoch > 0 {
			return time.Unix(epoch, 0)
		}
	}

	return time.Now()
}

func writeScrubbedResponse(w http.ResponseWriter, source string, point models.IntentPoint, proof map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(map[string]any{
		"status":      "SCRUBBED",
		"source":      source,
		"intent":      point,
		"audit_proof": proof,
	})
}

func main() {
	startTime = time.Now()
	port := flag.Int("port", 8080, "Port for the Vigilance SSE server")
	flag.Parse()

	store, err := intent.NewStore(intent.LogFile)
	if err != nil {
		log.Fatalf("Failed to initialize intent store: %v", err)
	}
	globalStore = store
	hub := mcp.NewHub()
	go hub.Run()
	s := mcp.NewVigilanceServer(store, hub)

	baseURL := fmt.Sprintf("http://127.0.0.1:%d", *port)
	sseServer := server.NewSSEServer(s, server.WithBaseURL(baseURL))
	streamableServer := server.NewStreamableHTTPServer(s, server.WithEndpointPath("/mcp"))

	mux := http.NewServeMux()
	mux.Handle("/sse", sseServer.SSEHandler())
	mux.Handle("/message", wireTap(hub, sseServer.MessageHandler(), baseURL))
	mux.Handle("/mcp", wireTap(hub, streamableServer, baseURL))
	mux.Handle("/ws", hub)

	// High-Fidelity MJPEG Vision Stream (The "Fast-Snapshot" Route)
	mux.HandleFunc("/stream/", func(w http.ResponseWriter, r *http.Request) {
		agentID := strings.TrimPrefix(r.URL.Path, "/stream/")
		if agentID == "" {
			http.Error(w, "Agent ID required", http.StatusBadRequest)
			return
		}
		appID := strings.TrimSpace(r.URL.Query().Get("app_id"))

		// Use MJPEG content type
		w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=frame")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		ch := hub.SubscribeFramesForApp(appID, agentID)
		defer hub.UnsubscribeFramesForApp(appID, agentID, ch)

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
			appID, _ := frame["app_id"].(string)
			hub.TouchAgentForApp(appID, agentID, "vision")
			if frameData, ok := frame["frame"].(string); ok {
				store.SetLatestFrameForApp(appID, agentID, frameData)

				// Broadcast raw bytes to MJPEG listeners
				if raw, err := base64.StdEncoding.DecodeString(frameData); err == nil {
					hub.BroadcastFrameForApp(appID, agentID, raw)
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
		appID := strings.TrimSpace(r.URL.Query().Get("app_id"))
		state := store.GetStateForApp(appID)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(state)
	})

	// Basic Stats
	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		history := store.GetHistory()
		appID := strings.TrimSpace(r.URL.Query().Get("app_id"))
		state := store.GetStateForApp(appID)

		stats := map[string]any{
			"active_points":  len(state.Points),
			"total_history":  len(history),
			"mapping_count":  len(state.Mappings),
			"uptime_seconds": time.Since(startTime).Seconds(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(stats)
	})

	// Cryptographic Audit Proof API
	mux.HandleFunc("/audit_proof", func(w http.ResponseWriter, r *http.Request) {
		proof := store.GetAuditProof()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(proof)
	})

	// Persistent History for Replay/Analysis
	mux.HandleFunc("/history", func(w http.ResponseWriter, r *http.Request) {
		appID := strings.TrimSpace(r.URL.Query().Get("app_id"))
		agentID := strings.TrimSpace(r.URL.Query().Get("agent_id"))
		history := store.GetHistoryForScope(appID, agentID)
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
		appID := strings.TrimSpace(r.URL.Query().Get("app_id"))
		frames, timestamps := store.GetFrameHistoryForApp(appID, agentID)

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(map[string]any{
			"app_id":     appID,
			"agent_id":   agentID,
			"frames":     frames,
			"timestamps": timestamps,
		})
	})

	// DVR Thought History API
	mux.HandleFunc("/thought_history", func(w http.ResponseWriter, r *http.Request) {
		appID := strings.TrimSpace(r.URL.Query().Get("app_id"))
		agentID := strings.TrimSpace(r.URL.Query().Get("agent_id"))
		history := store.GetThoughtHistoryForScope(appID, agentID)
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
		if p.Timestamp.IsZero() {
			p.Timestamp = time.Now()
		}

		store.Track(&p)

		// Broadcast for instant registration in HUD
		msg := map[string]any{
			"type":           "intent_point",
			"app_id":         p.AppID,
			"agent_id":       p.AgentID,
			"content":        fmt.Sprintf("[%s] %s: %s", p.Action, p.Label, p.Reasoning),
			"id":             p.ID,
			"action":         p.Action,
			"label":          p.Label,
			"reasoning":      p.Reasoning,
			"confidence":     p.Confidence,
			"file":           p.File,
			"line":           p.Line,
			"monotonic_tick": p.MonotonicTick,
			"session_id":     p.SessionID,
			"environment":    p.Environment,
			"metadata":       p.Metadata,
			"time":           p.Timestamp.UnixMilli(),
		}
		data, _ := json.Marshal(msg)
		hub.Broadcast(data)
		hub.TouchAgentForApp(p.AppID, p.AgentID, "logic")

		if shouldSyncResponse(r, false) {
			writeScrubbedResponse(w, "track", p, store.GetAuditProof())
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})

	// Hand of God: Human Override / Token Injection
	mux.HandleFunc("/inject", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			AppID   string `json:"app_id"`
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
			AppID:   payload.AppID,
			AgentID: payload.AgentID,
			Content: cleanToken,
			Time:    time.Now().UnixMilli(),
			Type:    "human_override",
		}
		store.RecordThought(tLog)

		msg := map[string]any{
			"type":     "human_override",
			"app_id":   payload.AppID,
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

	// Universal Ingest: Best-effort mapping for minimal emitters
	handleIngest := func(w http.ResponseWriter, r *http.Request, forceSync bool) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var raw map[string]any
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Required minimum: agent_id
		agentID, _ := raw["agent_id"].(string)
		if agentID == "" {
			// Try fallback
			if aid, ok := raw["id"].(string); ok {
				agentID = aid
			}
			if agentID == "" {
				http.Error(w, "Missing agent_id or id", http.StatusBadRequest)
				return
			}
		}

		p := models.IntentPoint{
			AgentID:       agentID,
			SessionID:     readFirstString(raw, "session_id", "sessionId", "run_id", "runId", "workflow_run_id"),
			MonotonicTick: parseMonotonicTick(raw),
			AppID: strings.TrimSpace(func() string {
				if v, ok := raw["app_id"].(string); ok {
					return v
				}
				if v, ok := raw["appId"].(string); ok {
					return v
				}
				if v, ok := raw["workspace_id"].(string); ok {
					return v
				}
				if v, ok := raw["workspaceId"].(string); ok {
					return v
				}
				if v, ok := raw["project_id"].(string); ok {
					return v
				}
				if v, ok := raw["projectId"].(string); ok {
					return v
				}
				if v, ok := raw["application"].(string); ok {
					return v
				}
				if v, ok := raw["app"].(string); ok {
					return v
				}
				if v, ok := raw["source_app"].(string); ok {
					return v
				}
				return ""
			}()),
			ID:          readFirstString(raw, "entity_id", "event_id", "step_id", "node_id", "target_id", "target", "id"),
			TargetType:  readFirstString(raw, "target_type"),
			AgentType:   readFirstString(raw, "agent_type", "agentType", "source", "origin", "system"),
			Environment: readFirstString(raw, "environment", "env", "workspace", "project", "repo", "cwd"),
			Action:      readFirstString(raw, "action", "event", "event_type", "eventType", "kind", "type"),
			Status:      readFirstString(raw, "status", "state", "phase"),
			Label:       readFirstString(raw, "label", "intent", "title", "name", "step"),
			Reasoning:   readFirstString(raw, "reasoning", "rationale", "message", "content", "thought"),
			Timestamp:   parseEventTimestamp(raw),
			Metadata:    raw,
		}
		if confidence, ok := readFirstFloat(raw, "confidence", "score"); ok {
			p.Confidence = confidence
		}
		if p.ID == "" {
			p.ID = "global"
		}

		// This will normalize the point based on metadata before tracking
		store.Track(&p)

		// VISION ROUTING: If frame data exists in raw payload, route to vision bus
		if frameData, ok := raw["frame"].(string); ok {
			store.SetLatestFrameForApp(p.AppID, agentID, frameData)
			if rawBytes, err := base64.StdEncoding.DecodeString(frameData); err == nil {
				hub.BroadcastFrameForApp(p.AppID, agentID, rawBytes)
			}
			hub.TouchAgentForApp(p.AppID, agentID, "vision")
		} else if frameData, ok := raw["image"].(string); ok {
			store.SetLatestFrameForApp(p.AppID, agentID, frameData)
			if rawBytes, err := base64.StdEncoding.DecodeString(frameData); err == nil {
				hub.BroadcastFrameForApp(p.AppID, agentID, rawBytes)
			}
			hub.TouchAgentForApp(p.AppID, agentID, "vision")
		}

		// Broadcast the full intent point for the frontend
		msg := map[string]any{
			"type":           "intent_point",
			"app_id":         p.AppID,
			"agent_id":       p.AgentID,
			"id":             p.ID,
			"action":         p.Action,
			"label":          p.Label,
			"reasoning":      p.Reasoning,
			"content":        fmt.Sprintf("[%s] %s: %s", p.Action, p.Label, p.Reasoning),
			"monotonic_tick": p.MonotonicTick,
			"session_id":     p.SessionID,
			"environment":    p.Environment,
			"metadata":       p.Metadata,
			"time":           p.Timestamp.UnixMilli(),
		}
		data, _ := json.Marshal(msg)
		hub.Broadcast(data)
		hub.TouchAgentForApp(p.AppID, p.AgentID, "logic")

		source := "ingest"
		if forceSync {
			source = "vigilance_observe"
		}
		if shouldSyncResponse(r, forceSync) {
			writeScrubbedResponse(w, source, p, store.GetAuditProof())
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}
	mux.HandleFunc("/ingest", func(w http.ResponseWriter, r *http.Request) {
		handleIngest(w, r, false)
	})
	mux.HandleFunc("/vigilance_observe", func(w http.ResponseWriter, r *http.Request) {
		handleIngest(w, r, true)
	})

	fmt.Printf("\n⚡ VIGILANCE HIGH-FIDELITY BUS ONLINE\n")
	fmt.Printf("------------------------------------------------\n")
	fmt.Printf("🖥️  DASHBOARD:      %s/\n", baseURL)
	fmt.Printf("📝 DIRECT_TRACK:   %s/track (POST)\n", baseURL)
	fmt.Printf("🛡️  OBSERVE_SYNC:  %s/vigilance_observe (POST)\n", baseURL)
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
