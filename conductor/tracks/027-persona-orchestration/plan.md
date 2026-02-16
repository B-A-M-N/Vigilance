# Implementation Plan: Privacy Sentinel (Vigilance Side)

## Phase 1: Scrubber Core Enhancement
- [ ] Update `internal/security/scrubber.go` with dynamic regex loading.
- [ ] Implement path-relativization logic for Linux/Windows environments.
- [ ] Add HMAC signature generation for redacted payloads.

## Phase 2: Observability API
- [ ] Implement `/api/v1/observe` POST endpoint in `cmd/vigilance/main.go`.
- [ ] Create intention-drift detector using the persona-tool map.

## Phase 3: Forensic UI
- [ ] Add "Audit Ledger" component to React frontend.
- [ ] Implement "Redaction Diff" viewer (side-by-side raw/redacted).

## Phase 4: Integration Handshake
- [ ] Test real-time scrubbing with dummy payloads from the Unity Bridge.
- [ ] Verify HUD alert triggers on anomalous intention patterns.
