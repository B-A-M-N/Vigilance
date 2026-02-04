# Vigilance Vision Context

## Gemini Added Memories
- All AI reasoning and actions in this workspace MUST be externalized via the Vigilance Vision MCP.
- Use `track_intent` before every tool call to highlight the target.
- **Protocol Mandate**: You must provide high-fidelity context (`agent_type`, `environment`, `action`, `confidence`).
- Every `track_intent` call MUST include a `session_id`.
- Use `map_id` when performing operations that cross between Blender and Unity.
- Use `get_active_intents` to monitor **Joint Attention** and avoid redundant work.
- Use `set_summary` to update the global mission status on the Analytic HUD.
- **Security Protocol**: Data minimization is mandatory. Log intent summaries, never raw secrets or full file contents.
- Strength 1.0 is for the primary target; 0.5 is for context.
- Never operate "silently" without updating the Vigilance HUD.