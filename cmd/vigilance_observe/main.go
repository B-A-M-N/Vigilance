package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"
)

func main() {
	agentID := flag.String("agent", "observer", "Agent ID")
	serverURL := flag.String("server", "http://127.0.0.1:8080", "Vigilance server URL")
	window := flag.String("window", "root", "Window name or ID to capture (default: root)")
	label := flag.String("label", "Visual Observation", "Label for the intent point")
	reasoning := flag.String("reasoning", "Capturing visual state for alignment", "Reasoning for the capture")
	flag.Parse()

	// 1. Capture Screenshot
	tmpFile := fmt.Sprintf("/tmp/vigilance_obs_%d.jpg", time.Now().Unix())

	// Check if 'import' exists
	_, err := exec.LookPath("import")
	if err != nil {
		log.Fatalf("Error: ImageMagick 'import' command not found. Please install it.")
	}

	cmd := exec.Command("import", "-window", *window, tmpFile)
	if err := cmd.Run(); err != nil {
		log.Fatalf("Failed to capture screenshot: %v", err)
	}
	defer os.Remove(tmpFile)

	// 2. Read and Base64 encode
	data, err := os.ReadFile(tmpFile)
	if err != nil {
		log.Fatalf("Failed to read captured file: %v", err)
	}
	b64Data := base64.StdEncoding.EncodeToString(data)

	// 3. Push Frame
	framePayload := map[string]string{
		"agent_id": *agentID,
		"frame":    b64Data,
	}
	if err := postJSON(*serverURL+"/frame", framePayload); err != nil {
		log.Fatalf("Failed to push frame: %v", err)
	}

	// 4. Push Intent (sync scrubbed response path)
	intentPayload := map[string]interface{}{
		"agent_id":   *agentID,
		"label":      *label,
		"reasoning":  *reasoning,
		"action":     "inspect",
		"status":     "success",
		"timestamp":  time.Now(),
		"confidence": 1.0,
	}
	if err := postJSON(*serverURL+"/vigilance_observe?sync=true", intentPayload); err != nil {
		log.Fatalf("Failed to push intent: %v", err)
	}

	fmt.Printf("✅ Observation pushed to Vigilance for agent '%s'\n", *agentID)
}

func postJSON(url string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}
