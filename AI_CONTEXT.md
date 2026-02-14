# Vigilance AI Protocol (High-Fidelity Observability Bus)

Vigilance is a **Global Observability Hub** for the Vibe ecosystem. It is NOT a controller; it is a "Flight Recorder" that translates AI reasoning (Intent) and visual state (Frames) into human-readable cues.

## 🧠 Theory of Intent
"Intent" in Vigilance is the **Pre-Action Broadcast**. When an agent receives a instruction or decides to call a tool (e.g., via `<call:tool_name>`), it MUST broadcast that decision to the Vigilance Bus *before* executing the tool. This provides a real-time log of what the AI is "thinking" vs. what it is actually "doing."

## 📋 Mandatory Agent Instructions
Any agent connected to this bus MUST adhere to the following:

### 1. The Pre-Action Gaze (Intent)
Call `track_intent` IMMEDIATELY upon deciding to take an action. If you are using a tool, the reasoning and parameters of that tool call should be summarized in the `track_intent` call.

### 2. The Visual Pulse (Frames)
Call `track_frame` (via MCP) or POST to `/frame` whenever your "eyes" (vision model or screenshot tool) capture the environment. This synchronizes the human observer with your current mental image.

### 3. High-Fidelity Schema
Your `track_intent` call MUST include:
- `agent_id`: Your unique identifier.
- `status`: "pending" (while tool runs), "success" (after), or "failure".
- `label`: A human-friendly name for the target entity.
- `reasoning`: WHY you are performing this specific action now.


### 3. Security Boundaries
- **Automatic Redaction**: The bus scrubs secrets and PII from all incoming fields.
- **Data Minimization**: Log intent summaries, not raw contents or prompts.
- **Memory Caps**: History is limited to 1000 entries.

## 🛠️ Available Tools
- `track_intent(...)`: Externalize focus.
- `track_frame(agent_id, frame)`: Submit base64 image data to the bus.
- `get_latest_frame(agent_id)`: Retrieve the last frame for a specific agent.
- `clear_intent(id, agent_id)`: Explicitly remove a focus point.
- `set_summary(summary)`: Update mission-level status.
- `get_active_intents()`: Retrieve all current focus points for coordination.
- `get_mappings()`: Retrieve current ID mappings.
- `map_id(source_id, target_id)`: Synchronize IDs across environments.
- `reset_bus()`: Wipe all active data from the bus.