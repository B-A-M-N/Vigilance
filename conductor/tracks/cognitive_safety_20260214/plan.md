# Track: Cognitive Safety & Human-in-the-Loop (The "Hand of God")

This track implements the bidirectional control layer and safety heuristics to prevent "Agent Drift" and allow human intervention.

## Phase 1: Bidirectional Communication
- [x] **Task: Implement Reverse-Command Endpoint (`/inject`)**
    - [x] Create a secure POST endpoint in Go to inject "Human Intent" tokens into the agent's MCP stream.
- [x] **Task: Create "Emergency Brake" MCP Tool**
    - [x] Allow the human to "Nudge" or "Kill" the agent process directly from the HUD.
- [x] **Task: Implement HUD Command Input**
    - [x] Add a "Direct Command" overlay to the Wire Tap sector.

## Phase 2: Heuristic Alerting (Anomaly Detection)
- [x] **Task: Implement Intent Velocity Analysis**
    - [x] Detect rapid shifts in intent (e.g., from "Read" to "Bulk Delete") using a sliding window.
- [x] **Task: Implement Tactical Red Alert**
    - [x] Trigger a visual "Pulse Red" effect on the Bento Grid when high-severity conflicts or dangerous intent velocities are detected.
- [x] **Task: Implement "Emergency Brake"**
    - [x] Automatically pause the Agent Execution if confidence drops below 0.2 while in a "Write" action.

## Phase 3: Validation and Verification
- [ ] **Task: Conductor - User Manual Verification 'Safety Protocols'**
