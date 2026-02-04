# Vigilance AI Protocol (High-Fidelity SSE Bus)

Vigilance is a **Global Intent Bus** for the Unity/Blender/Code ecosystem. It translates AI reasoning into human-readable visual cues across multiple environments simultaneously.

## 🧠 Connection Map
- **Server Address**: `http://localhost:8080`
- **Dashboard**: `http://localhost:8080/` (Real-time Analytic HUD)
- **Direct Write API**: `POST http://localhost:8080/track` (JSON IntentPoint)
- **Dumb Hook**: `GET http://localhost:8080/intent` (Raw JSON State)
- **Replay Stream**: `GET http://localhost:8080/history` (Full Session Log)

## 📋 Mandatory Agent Instructions
Any agent connected to this bus MUST adhere to the following:

### 1. The Pre-Action Gaze
Call `track_intent` BEFORE executing any tool that modifies the environment.

### 2. High-Fidelity Schema
Your `track_intent` call MUST include:
- `agent_id`: Your unique identifier (e.g., "blender_rigger_01").
- `session_id`: The unique ID for the current session.
- `agent_type`: "Blender", "Unity", "Code", or "Text".
- `environment`: The specific scene or file you are focusing on.
- `action`: "inspect", "move", "modify", "read", or "generate".
- `label`: A human-friendly name for the target.
- `reasoning`: A concise explanation of WHY you are focusing here.

### 3. Security Boundaries
- **Automatic Redaction**: The bus scrubs secrets and PII from all incoming fields.
- **Data Minimization**: Log intent summaries, not raw contents or prompts.
- **Memory Caps**: History is limited to 1000 entries.

## 🛠️ Available Tools
- `track_intent(...)`: Externalize focus.
- `clear_intent(id, agent_id)`: Explicitly remove a focus point.
- `set_summary(summary)`: Update mission-level status.
- `get_active_intents()`: Retrieve all current focus points for coordination.
- `get_mappings()`: Retrieve current ID mappings.
- `map_id(source_id, target_id)`: Synchronize IDs across environments.
- `reset_bus()`: Wipe all active data from the bus.