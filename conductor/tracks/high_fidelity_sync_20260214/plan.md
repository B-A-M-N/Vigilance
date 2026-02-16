# Track: High-Fidelity Sync & Persistence (The "DVR" Layer)

This track focuses on the temporal alignment and persistent recording of multi-modal intent data to support "Time-Travel" debugging and auditing.

## Phase 1: Temporal Alignment (Unified Timestamping)
- [x] **Task: Implement Global Monotonic Clock**
    - Ensure all MCP, WebSocket, and HTTP events use a unified nanosecond-precision timestamp.
- [x] **Task: Implement MJPEG Binary Shunt**
    - Redirect base64 frames to raw MJPEG binary streams for low-latency browser rendering.
- [ ] **Task: Implement Client-Side Jitter Buffer**
    - Create a 100ms-250ms adjustable buffer in the React HUD to perfectly align "Thought Tokens" with "Visual Frames".

## Phase 2: The circular buffer (Time-Travel)
- [x] **Task: Implement In-Memory Frame Buffer (Go)**
    - [x] Create a ring buffer to store the last 30-60 seconds of MJPEG frames per agent.
- [ ] **Task: Implement Thought History Scrubbing**
    - Align the Wire Tap logs with the Frame Buffer for synchronized playback.
- [ ] **Task: Implement HUD Scrubbing UI**
    - Add a "Instant Replay" slider to the Hybrid Sector visual pane.

## Phase 3: Validation and Verification
- [ ] **Task: Conductor - User Manual Verification 'Temporal Sync'**
