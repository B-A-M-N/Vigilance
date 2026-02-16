# Vigilance: Intention Tracking & PII Reduction Requirements

## 1. Overview
Vigilance is a standalone monitoring ecosystem (located at `/home/bamn/Vigilance`) responsible for real-time intention tracking and data scrubbing across AI-driven creative tools (Blender, Unity, etc.). For the UnityVibeBridge, Vigilance serves as the authoritative "Privacy Sentinel."

## 2. Core Requirements

### A. Real-Time Intention Tracking
*   **Protocol:** UnityVibeBridge must stream all AI `rationale` and `intent` fields to the Vigilance `vigilance_observe` endpoint.
*   **Contextual Binding:** Every tracked intention must be linked to a `VibeIdentity` (Persona) and a `monotonic_tick`.
*   **Anomaly Detection:** Vigilance must flag intentions that deviate from the established "Semantic Context" (e.g., an Artist persona suddenly requesting filesystem access).

### B. PII & Secret Reduction (The Scrubber)
*   **Pre-Ledger Scrubbing:** Before any entry is written to the immutable `vibe_audit.jsonl`, it must pass through the Vigilance `internal/security/scrubber.go` logic.
*   **Redaction Patterns:**
    *   **Identities:** Emails, phone numbers, and local system usernames.
    *   **Secrets:** API keys (captured by regex), Bearer tokens, and private keys.
    *   **Path Sanitization:** Absolute local paths must be converted to project-relative paths.
*   **Immutable Hashing:** Once scrubbed, Vigilance provides the final HMAC signature for the Merkle chain.

### C. HUD & Visibility
*   **Status Reporting:** The Vigilance HUD (located in `/home/bamn/Vigilance/hud`) should reflect the current "Security State" of the Unity bridge.
*   **Audit Intercept:** Humans must be able to view the "Raw" vs "Redacted" logs via the Vigilance frontend for compliance checks.

## 3. Implementation Path (Track 027 Integration)
1.  **Bridge Client:** Implement a lightweight Go or Python client in `mcp-server/vibe_logging` that communicates with the Vigilance server.
2.  **Middleware Hook:** Intercept `VibeEngine.unity_request` to dispatch intent data to Vigilance before execution.
3.  **Callback Loop:** Ensure UnityVibeBridge waits for a "SCRUBBED" status from Vigilance before finalizing the audit ledger entry.

## 4. Reference Locations
*   **Vigilance Root:** `/home/bamn/Vigilance`
*   **Scrubber Logic:** `/home/bamn/Vigilance/internal/security/scrubber.go`
*   **MCP Hub:** `/home/bamn/Vigilance/internal/mcp/hub.go`
