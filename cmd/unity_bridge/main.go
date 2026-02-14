package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"flag"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

func main() {
	unityURL := flag.String("unity", "http://127.0.0.1:8086", "Unity Vision Lane URL (MJPEG Stream)")
	vigilanceURL := flag.String("vigilance", "http://127.0.0.1:8080/frame", "Vigilance Frame URL")
	agentID := flag.String("agent", "unity_vision_broadcaster", "Agent ID for the vision")
	flag.Parse()

	log.Printf("🌉 Starting Unity Vision Bridge (Stream Mode)...")
	log.Printf("   Source:    %s", *unityURL)
	log.Printf("   Relay:     %s", *vigilanceURL)
	log.Printf("   Target ID: %s", *agentID)

	client := &http.Client{}

	for {
		err := runStreamRelay(client, *unityURL, *vigilanceURL, *agentID)
		if err != nil {
			log.Printf("⚠️  Stream Error: %v. Retrying in 2s...", err)
			time.Sleep(2 * time.Second)
		}
	}
}

func runStreamRelay(client *http.Client, sourceURL, targetURL, agentID string) error {
	resp, err := client.Get(sourceURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return (io.EOF)
	}

	contentType := resp.Header.Get("Content-Type")
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return err
	}
	boundary := params["boundary"]
	if boundary == "" {
		// Fallback for some MJPEG implementations
		boundary = "--frame"
	}
	// Strip leading -- if present in boundary param
	boundary = strings.TrimPrefix(boundary, "--")

	mr := multipart.NewReader(resp.Body, boundary)
	for {
		part, err := mr.NextPart()
		if err != nil {
			return err
		}

		frameData, err := io.ReadAll(part)
		if err != nil {
			return err
		}

		if len(frameData) < 100 {
			continue // Skip empty or corrupted frames
		}

		payload := map[string]string{
			"agent_id": agentID,
			"frame":    base64.StdEncoding.EncodeToString(frameData),
		}

		if err := sendFrame(client, targetURL, payload); err != nil {
			log.Printf("❌ Relay failed: %v", err)
		}
	}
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
