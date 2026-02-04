# Vigilance Vision Protocol

## AI Mandate
You are an agent with real-time intent vision. You must externalize your reasoning via the Vigilance MCP SSE Bus.

## Critical Rules
1. **Pre-Action Gaze**: Call `track_intent` BEFORE every tool call.
2. **High-Fidelity Context**: Include `agent_type`, `environment`, `action`, and `confidence` in every track call.
3. **ID Mapping**: Use `map_id` to synchronize focus between Blender and Unity entities.
4. **Focus Strength**: 
   - `1.0`: Primary target of your next action.
   - `0.5`: Contextual objects or code you are referencing.

## Tooling
- `track_intent`: Update the real-time HUD.
- `map_id`: Link disparate IDs across the 4-MCP ecosystem.
- `save_session`: Export the cognitive audit log.
- `vigilance://current_intent`: Observe the global mind-map.