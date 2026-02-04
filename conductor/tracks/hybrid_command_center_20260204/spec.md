# Track: Implement the "Hybrid Tiled Command Center" Core

## Overview
This track involves building the next-generation observability layer for Vigilance. The "Hybrid Tiled Command Center" is a React-based frontend that replaces the static `index.html`. It provides a structured, scalable environment for monitoring multiple AI agents across visual (3D) and textual (Code) domains.

## Specification

### 1. The Bento Grid (Command Center)
- A dynamic, activity-driven grid layout using CSS Grid/Flexbox.
- **Auto-Scaling Logic:** Agents with higher `track_intent` frequency automatically expand to occupy more grid units (e.g., 2x2), while idle agents shrink to 1x1.
- **Solo/Filter:** Ability to focus on a single agent, muting others.

### 2. The Hybrid Sector (Agent Tile)
- Each tile is a split-pane component.
- **Visual Pane:** Displays real-time video/frame stream (WebSockets/SSE) with SVG overlays for bounding boxes and gaze frustums.
- **Text Pane:** Displays code buffers or reasoning logs with syntax highlighting.
- **Dynamic Resizing:** Pane ratios shift based on task type (Modeling vs. Refactoring).

### 3. Multi-Modal Synchronization (The Sync-Link)
- **Unified Timestamping:** Client-side buffering (~100ms) to align text intent packets with video frames.
- **Cross-Highlighting:** Hovering over a line of code highlights the corresponding 3D object in the visual pane (and vice versa).
- **Dependency Glow:** Selecting a variable highlights its references within the text tile.

### 4. Tactical Watchman UI (Tailwind)
- Adheres to the Tactical Watchman guidelines (Hue for Domain, Action Type, and Confidence).
- High-information density headers for each tile.
- Latency indicators (Static/Blur FX).

### 5. Backend Integration
- Go server must support WebSockets for visual frame streaming.
- SSE stream must include polymorphic metadata for both spatial and buffer targets.
