# Track: Privacy Sentinel & Intention Analysis (Vigilance)

## 1. Objective
Establish Vigilance as the authoritative privacy and intention tracking layer for the UnityVibeBridge ecosystem. This track focuses on the server-side Go implementation of real-time PII scrubbing, intention anomaly detection, and the security HUD.

## 2. Core Pillars (Vigilance Side)

### A. High-Performance Scrubber (Go)
* Enhance `internal/security/scrubber.go` to support dynamic regex-based secret detection (API Keys, Tokens).
* Implement "Identity Masking" for system-level PII (Usernames, local paths).
* Provide HMAC-signed redaction certificates for the bridge to include in the Merkle chain.

### B. Intention Stream Analysis
* Build the `vigilance_observe` endpoint to ingest real-time `rationale` streams from the bridge.
* Implement a "Contextual Drift" engine that flags intentions mismatched with the active Persona.

### C. The Security HUD (Frontend)
* Update the React frontend to display "Raw vs. Redacted" audit views.
* Implement real-time visual alerts for blocked exfiltration attempts.

## 3. Reference Requirements
* **[Vigilance Requirements](../../INTENTION TRACKING AND PII REDUCTION IMPLEMENTATION REQUIREMENTS/VIGILANCE_REQUIREMENTS.md)**
