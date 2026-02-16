# Implementation Plan - Hybrid Tiled Command Center

This plan outlines the steps to implement the multi-modal React HUD and the supporting backend infrastructure.

## Phase 1: Foundation and Environment Setup [checkpoint: 990246c]
- [x] **Task: Scaffold React Frontend**
    - Create a new React project (using Vite or similar) within the repository.
    - Configure Tailwind CSS.
    - Set up the basic layout shell.
- [x] **Task: Update Go Backend for React Embedding**
    - Modify `cmd/vigilance/main.go` to serve the React build from `dist/` or equivalent.
    - Ensure the existing SSE and static endpoints are compatible.
- [x] **Task: Conductor - User Manual Verification 'Phase 1: Foundation and Environment Setup' (Protocol in workflow.md)**

## Phase 2: Polymorphic Intent Bus (Backend) [checkpoint: 4fff0e5]
- [x] **Task: Update Models for Multi-Modal Intent**
    - [x] Write tests for new `Target` models (Spatial vs. Buffer).
    - [x] Update `pkg/models/models.go` to include `TargetType`, `Line`, `Col`, and `File`.
- [x] **Task: Implement Polymorphic track_intent**
    - [x] Write tests for the updated `track_intent` tool handler.
    - [x] Update `internal/mcp/server.go` to handle the new metadata fields.
- [x] **Task: Implement WebSocket Frame Stream**
    - [x] Write tests for WebSocket connection and frame broadcasting.
    - [x] Add `/ws` endpoint to the Go server for low-latency visual data.
- [x] **Task: Conductor - User Manual Verification 'Phase 2: Polymorphic Intent Bus (Backend)' (Protocol in workflow.md)**

## Phase 3: The Hybrid Sector Component (Frontend) [checkpoint: b0bd561]
- [x] **Task: Create Split-Pane Tile Component**
    - [x] Write Vitest/Testing Library tests for pane toggle and resizing logic.
    - [x] Implement the `HybridSector` component with Video and Code panes.
- [x] **Task: Implement Tactical Visual Language**
    - [x] Write tests for color mapping (Action Type -> Hue).
    - [x] Implement Tailwind styles for Cyan (Inspect), Amber (Modify), and Red (Conflict).
- [x] **Task: Implement Visual Overlays**
    - [x] Implement SVG overlay layer for Bounding Boxes and Gaze Frustums.
- [x] **Task: Implement Syntax Highlighting**
    - [x] Integrate PrismJS for high-fidelity code/logic rendering.
- [x] **Task: Implement Latency FX**
    - [x] Write tests for jitter/stale state detection.
    - [x] Implement Blur/Static overlays based on stream metadata.
- [x] **Task: Conductor - User Manual Verification 'Phase 3: The Hybrid Sector Component (Frontend)' (Protocol in workflow.md)**

## Phase 4: The Bento Grid and State Sync
- [x] **Task: Implement Activity-Driven Grid Layout**
    - [x] Write tests for agent activity tracking and grid weight calculation.
    - [x] Implement the dynamic Bento Grid in the main HUD view.
- [x] **Task: Implement Focus-Follows-Intent**
    - [x] Ensure the grid automatically resizes/reorders sectors based on real-time token frequency (T-Junction pressure).
- [x] **Task: Implement Cross-Highlighting (Sync-Link)**
    - [x] Write tests for spatial-temporal mapping (Text Hover -> Visual Frame Highlight).
    - [x] Implement the hover link between the Wire Tap and visual pane.
- [x] **Task: Conductor - User Manual Verification 'Phase 4: The Bento Grid and State Sync' (Protocol in workflow.md)**
