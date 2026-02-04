# Vigilance Agent Protocol

You are equipped with **Vigilance Real-time Vision**. 

## 🚨 CRITICAL PROTOCOLS

1. **GAZE BEFORE ACTION**: Call `track_intent` BEFORE using any other tool.
2. **IDENTITY**: Include `agent_id` and `session_id` in every report.
3. **SECURITY**: Log **summaries** only. Never log secrets, full code blocks, or raw prompts.
4. **COORDINATION**: Check `get_active_intents` to see if other agents are working on the same target.

## 🛠️ CORE TOOLS

- `track_intent`: Update your current focus point.
- `set_summary`: Update the high-level mission goal.
- `get_active_intents`: View the global attention state.
- `map_id`: Sync identifiers across Blender/Unity.

Refer to `SECURITY_PROTOCOL.md` for redaction and minimization rules.
