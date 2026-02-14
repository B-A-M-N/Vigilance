package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
	"time"
)

func main() {
	blenderURL := flag.String("blender", "http://127.0.0.1:22000", "Blender Vision URL")
	vigilanceURL := flag.String("vigilance", "http://127.0.0.1:8080/frame", "Vigilance Frame URL")
	agentID := flag.String("agent", "blender_vision_broadcaster", "Agent ID for the vision")
	interval := flag.Duration("interval", 200*time.Millisecond, "Polling interval")
	flag.Parse()

	log.Printf("🧊 Starting Blender Vision Bridge...")
	log.Printf("   Blender: %s", *blenderURL)
	log.Printf("   Vigilance: %s", *vigilanceURL)

	client := &http.Client{Timeout: 2 * time.Second}
	connected := true

	for {
		frame, err := captureFrame(client, *blenderURL)
		if err != nil {
			if connected {
				log.Printf("⚠️  Blender Vision Offline (Port 22001). Retrying silently...")
				connected = false
			}
			time.Sleep(time.Second)
			continue
		}

		if !connected {
			log.Printf("✅ Blender Vision Restored.")
			connected = true
		}

		payload := map[string]string{
			"agent_id": *agentID,
			"frame":    base64.StdEncoding.EncodeToString(frame),
		}

		if err := sendFrame(client, *vigilanceURL, payload); err != nil {
			log.Printf("❌ Relay failed: %v", err)
		}

		time.Sleep(*interval)
	}
}

func captureFrame(client *http.Client, url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func sendFrame(client *http.Client, url string, payload map[string]string) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}
