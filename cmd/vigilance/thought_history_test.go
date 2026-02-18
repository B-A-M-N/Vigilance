package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"vigilance/internal/intent"
	"vigilance/pkg/models"
)

func TestThoughtHistoryEndpoint_AppIsolation(t *testing.T) {
	tempFile, _ := os.CreateTemp("", "vigilance_test_*.log")
	defer os.Remove(tempFile.Name())

	store, err := intent.NewStore(tempFile.Name())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer store.Close()

	store.RecordThought(intent.ThoughtLog{AppID: "app-a", AgentID: "agent-1", Content: "a-1", Time: time.Now().UnixMilli(), Type: "thought_stream"})
	store.RecordThought(intent.ThoughtLog{AppID: "app-b", AgentID: "agent-2", Content: "b-2", Time: time.Now().UnixMilli(), Type: "thought_stream"})
	store.RecordThought(intent.ThoughtLog{AppID: "app-a", AgentID: "agent-2", Content: "a-2", Time: time.Now().UnixMilli(), Type: "thought_stream"})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		appID := r.URL.Query().Get("app_id")
		agentID := r.URL.Query().Get("agent_id")
		history := store.GetThoughtHistoryForScope(appID, agentID)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(history)
	})

	req := httptest.NewRequest(http.MethodGet, "/thought_history?app_id=app-a", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var appA []intent.ThoughtLog
	if err := json.Unmarshal(rec.Body.Bytes(), &appA); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(appA) != 2 {
		t.Fatalf("expected 2 app-a logs, got %d", len(appA))
	}
	for _, log := range appA {
		if log.AppID != "app-a" {
			t.Fatalf("unexpected app in response: %s", log.AppID)
		}
	}

	req = httptest.NewRequest(http.MethodGet, "/thought_history?app_id=app-a&agent_id=agent-2", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var appAAgent2 []intent.ThoughtLog
	if err := json.Unmarshal(rec.Body.Bytes(), &appAAgent2); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(appAAgent2) != 1 || appAAgent2[0].AgentID != "agent-2" {
		t.Fatalf("expected one app-a/agent-2 log, got %+v", appAAgent2)
	}
}

func TestParseMonotonicTick(t *testing.T) {
	tests := []struct {
		name string
		raw  map[string]any
		want int64
	}{
		{name: "snake_case", raw: map[string]any{"monotonic_tick": 42.0}, want: 42},
		{name: "camel_case", raw: map[string]any{"monotonicTick": 7}, want: 7},
		{name: "string", raw: map[string]any{"tick": "19"}, want: 19},
		{name: "missing", raw: map[string]any{"x": 1}, want: 0},
	}
	for _, tt := range tests {
		if got := parseMonotonicTick(tt.raw); got != tt.want {
			t.Fatalf("%s: expected %d, got %d", tt.name, tt.want, got)
		}
	}
}

func TestShouldSyncResponse(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/ingest?sync=true", nil)
	if !shouldSyncResponse(req, false) {
		t.Fatal("expected sync=true query to enable sync response")
	}

	req = httptest.NewRequest(http.MethodPost, "/ingest", nil)
	req.Header.Set("Prefer", "respond-async, return=representation")
	if !shouldSyncResponse(req, false) {
		t.Fatal("expected Prefer return=representation to enable sync response")
	}

	req = httptest.NewRequest(http.MethodPost, "/ingest", nil)
	if shouldSyncResponse(req, false) {
		t.Fatal("expected default request to remain async")
	}

	if !shouldSyncResponse(req, true) {
		t.Fatal("expected forced sync mode to always return true")
	}

	rec := httptest.NewRecorder()
	writeScrubbedResponse(rec, "ingest", models.IntentPoint{AgentID: "a"}, map[string]any{"entries": uint64(1)})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 status, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "\"SCRUBBED\"") {
		t.Fatalf("expected SCRUBBED payload, got %s", rec.Body.String())
	}
}

func TestParseEventTimestamp(t *testing.T) {
	now := time.Now().UnixMilli()
	raw := map[string]any{"ts": float64(now)}
	got := parseEventTimestamp(raw)
	if got.UnixMilli() != now {
		t.Fatalf("expected unix milli %d, got %d", now, got.UnixMilli())
	}

	raw = map[string]any{"timestamp": "2026-02-18T05:00:00Z"}
	got = parseEventTimestamp(raw)
	if got.Format(time.RFC3339) != "2026-02-18T05:00:00Z" {
		t.Fatalf("expected RFC3339 parse, got %s", got.Format(time.RFC3339))
	}
}
