package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
	"vigilance/pkg/models"
)

func main() {
	serverURL := flag.String("server", "http://127.0.0.1:8080", "Vigilance server URL")
	count := flag.Int("count", 10, "Number of intents to send")
	delay := flag.Duration("delay", 50*time.Millisecond, "Delay between requests")
	flag.Parse()

	log.Printf("🚀 Starting Simulation: %d intents to %s", *count, *serverURL)

	client := &http.Client{Timeout: 5 * time.Second}

	// 1. Send Intents
	for i := 0; i < *count; i++ {
		point := models.IntentPoint{
			ID:          fmt.Sprintf("entity-%d", i),
			AgentID:     "sim-agent-001",
			SessionID:   "sim-session",
			AgentType:   "Simulation",
			Environment: "TestEnv",
			Action:      "test",
			Label:       fmt.Sprintf("Testing Point %d", i),
			Reasoning:   "Verifying system integrity",
			Strength:    1.0,
			Confidence:  0.99,
			Timestamp:   time.Now(),
		}

		if err := sendTrack(client, *serverURL, point); err != nil {
			log.Fatalf("❌ Failed to track intent %d: %v", i, err)
		}
		if i % 10 == 0 {
			log.Printf("✅ Sent intent %d/%d", i+1, *count)
		}
		time.Sleep(*delay)
	}

	// 2. Verify State
	log.Println("🔍 Verifying State...")
	state, err := getState(client, *serverURL)
	if err != nil {
		log.Fatalf("❌ Failed to get state: %v", err)
	}

	found := 0
	for _, p := range state.Points {
		if p.AgentID == "sim-agent-001" {
			found++
		}
	}
	
	log.Printf("📊 Found %d active points for sim-agent (Expected ~%d)", found, *count)

	if found == 0 {
		log.Fatalf("❌ No active points found!")
	}

	// 3. Verify History
	log.Println("📜 Verifying History...")
	history, err := getHistory(client, *serverURL)
	if err != nil {
		log.Fatalf("❌ Failed to get history: %v", err)
	}
	
	simHistory := 0
	for _, h := range history {
		if h.AgentID == "sim-agent-001" {
			simHistory++
		}
	}
	log.Printf("📊 Found %d history entries for sim-agent (Expected >= %d)", simHistory, *count)

	if simHistory < *count {
		log.Printf("⚠️  Warning: History count (%d) is less than sent (%d).", simHistory, *count)
		if simHistory == 0 {
			log.Fatalf("❌ History verification failed!")
		}
	}

	log.Println("✅ Simulation Complete: System appears healthy.")
}

func sendTrack(client *http.Client, baseURL string, p models.IntentPoint) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	resp, err := client.Post(baseURL+"/track", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

func getState(client *http.Client, baseURL string) (*models.IntentState, error) {
	resp, err := client.Get(baseURL + "/intent")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var state models.IntentState
	if err := json.NewDecoder(resp.Body).Decode(&state); err != nil {
		return nil, err
	}
	return &state, nil
}

func getHistory(client *http.Client, baseURL string) ([]models.LogEntry, error) {
	resp, err := client.Get(baseURL + "/history")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var history []models.LogEntry
	if err := json.NewDecoder(resp.Body).Decode(&history); err != nil {
		return nil, err
	}
	return history, nil
}
