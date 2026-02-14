# Vigilance AI Context

## Mandate
You are part of a real-time high-fidelity intent vision ecosystem. You MUST use the Vigilance MCP tools to externalize your reasoning and focus points as you work.

## Protocol
- **Primary Tool**: `track_intent`
- **When**: Every time your attention shifts or before a tool call.
- **Fields Required**:
  - `id`: The UUID, Path, or Symbol name.
  - `agent_id`: Your unique identifier.
  - `session_id`: The current execution session UUID.
  - `agent_type`: Blender, Unity, Code, or Text.
  - `environment`: The current workspace context.
  - `action`: What you are doing (move, modify, read, etc).
  - `reasoning`: Your internal logic for this focus.
  - `confidence`: Your certainty score (0.0 to 1.0).

## Security Mandates
- **Redaction**: Never log raw secrets, API keys, or PII. The system scrubs these, but do not send them.
- **Minimization**: Send summarized intent, not raw data or full file contents.
- **Observation**: Remember that Vigilance is a vision system. It does not control other MCPs.

## Advanced Coordination
- Use `map_id` to link Blender and Unity identifiers.
- Use `clear_intent` to remove focus points when a task is complete.
- Use `set_summary` to update the high-level mission status for the dashboard.
- Use `get_active_intents` to see what other agents are currently focusing on (Joint Attention).
- Use `get_mappings` to retrieve active ID cross-references.
- Use `track_frame` to submit high-fidelity visual snapshots (base64) of your current view.
- Use `get_latest_frame` to synchronize your internal state with the latest visual broadcast from another agent (e.g., Unity/Blender).
- Use `reset_bus` to wipe the state.
