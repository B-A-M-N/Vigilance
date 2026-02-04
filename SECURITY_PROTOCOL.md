# Vigilance Security & Protocol Documentation

Vigilance is a **Security-Minded Intent Bus** designed for real-time AI observability and multi-agent coordination. It externalizes AI reasoning into a human-readable HUD while enforcing strict data minimization and redaction boundaries.

## 🛡️ Security Posture

### 1. Automatic Redaction
The Vigilance server employs an active scrubbing layer (`internal/security`) that intercepts all incoming data.
- **Secrets**: Automatically redacts patterns matching API keys (AWS, GitHub, Slack), passwords, private keys, and auth tokens.
- **PII**: Redacts email addresses, phone numbers, IP addresses, and credit card numbers.
- **Entropy Detection**: High-entropy strings (e.g., long random base64 or hex strings) are automatically flagged and redacted as `[REDACTED_ENTROPY]`.
- **Length Limits**: Inputs are capped at 10,000 characters to prevent ReDoS (Regular Expression Denial of Service) attacks.
- **Keys**: Metadata keys that appear to be sensitive are also redacted.

### 2. Cognitive Least Privilege
Agents are mandated to send **summarized intent** rather than raw data.
- **Do Not Log**: Raw prompts, full file contents, database dumps, or environment variables.
- **Do Log**: "Inspecting mesh for physics collision", "Refactoring auth logic to use OAuth2".

### 3. Time-Bound Memory
Vigilance is a **Vision System**, not an Archive.
- **Live State**: Active focus points expire after 30 seconds.
- **History**: Capped at 1000 entries. Older entries are automatically pruned to prevent the creation of a permanent behavioral dataset.

---

## 🛠️ Tool Reference

### `track_intent`
The primary tool for externalizing focus. Use this **BEFORE** performing any environment-altering action.
| Parameter | Description |
| :--- | :--- |
| `id` | Canonical ID of the target (Path, UUID, Symbol) |
| `agent_id` | Unique ID for your instance |
| `session_id` | UUID for the current task session |
| `agent_type` | Blender, Unity, Code, or Text |
| `environment` | Current file or scene context |
| `action` | move, modify, read, inspect, generate |
| `reasoning` | **Summarized** internal logic |

### `set_summary`
Sets the mission-level status displayed on the global HUD header.
- Use this to communicate high-level goals (e.g., "Optimizing Rigging Pipeline").

### `get_active_intents`
Retrieves the current state of the bus.
- **Joint Attention**: Use this to see if other agents are touching the same files or objects you are.

---

## 📜 Compliance Mandates
1. **Zero-Silent Action**: No tool call should happen without a preceding `track_intent`.
2. **Read-Only Vision**: Vigilance is an observer. It never triggers actions in other systems.
3. **Fail Fast**: If the Vigilance server is unreachable, report it to the human immediately.
