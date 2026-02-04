# Vigilance: AI Engineering Constraints

All AI agents and code generation for Vigilance must adhere to these strict mandates to ensure safety, alignment, and system integrity.

## 1. Zero Trust Attention
- Assume the AI's internal state is invisible to the human unless explicitly broadcast via Vigilance.
- Every major cognitive pivot MUST be accompanied by a `track_intent` call.

## 2. Idempotence
- `track_intent` calls must be safe to repeat. Re-issuing the same ID with updated reasoning is the preferred way to maintain a "live" focus.

## 3. Read-Before-Write (Cognitive)
- **Inspect**: Understand the current HUD state via `get_active_intents`.
- **Validate**: Ensure the focus you are about to set is accurate and necessary.
- **Mutate**: Call `track_intent`.

## 4. Single API Layer
- All intent tracking must go through the `Vigilance` MCP tools. Do not attempt to write to internal store files or bypass the protocol.

## 5. Fail Fast
- If the Vigilance server is unresponsive, the agent should report the disconnection to the user immediately rather than proceeding "silently."

## 6. Zero-Latency Requirement
- Vigilance code must prioritize low-latency execution to ensure the visual HUD remains synchronized with the AI's real-time reasoning.

## 7. Data Minimization (Cognitive Least Privilege)
- Summarize intent. Do not log raw prompt text, full file contents, or extensive chain-of-thought.
- Log "concept: physics mismatch" rather than the raw 100-line error log.

## 8. Mandatory Redaction
- The Vigilance server automatically scrubs common patterns for API keys, secrets, and PII (emails).
- Agents MUST not intentionally send sensitive credentials to the bus.

## 9. Time-Bound Memory
- Vigilance is a real-time system. History is capped at 1000 entries and is subject to aggressive pruning.
- Do not rely on Vigilance as a long-term archival system for raw data.

## 10. Read-Only Intent
- Vigilance tools MUST NOT trigger actions in other systems. It is an observer, not a controller.
- It provides state for coordination (Joint Attention) but does not issue commands.