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
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"vigilance"
	"vigilance/internal/intent"
	"vigilance/internal/mcp"
	"vigilance/pkg/models"

	"github.com/mark3labs/mcp-go/server"
)

var startTime time.Time

func main() {
	startTime = time.Now()
	port := flag.Int("port", 8080, "Port for the Vigilance SSE server")
	flag.Parse()

		store, err := intent.NewStore()
		if err != nil {
			log.Fatalf("Failed to initialize intent store: %v", err)
		}
		hub := mcp.NewHub()
		go hub.Run()
		s := mcp.NewVigilanceServer(store, hub)
	
		baseURL := fmt.Sprintf("http://127.0.0.1:%d", *port)
	                sseServer := server.NewSSEServer(s, server.WithBaseURL(baseURL))

	mux := http.NewServeMux()
	mux.Handle("/sse", sseServer.SSEHandler())
	mux.Handle("/message", sseServer.MessageHandler())
	mux.Handle("/ws", hub)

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