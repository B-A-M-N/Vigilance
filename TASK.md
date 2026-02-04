# Vigilance Development Plan (CONDUCTOR Output)

## Track 1: Core Engine Refinement (The Black Box)
- [x] **AOL (Append-Only Log)**: Implement JSON-line logging for every `track_intent` call.
- [x] **TTL Decay**: Implement 30s auto-cleanup for the active HUD state.
- [ ] **AOL Recovery**: Implement `ReplayLog()` to reconstruct the HUD state from `vigilance.log` on startup.
- [x] **Zero-Copy Scrubber**: Entropy-based redaction in `internal/security`.

## Track 2: Spatial Intelligence
- [ ] **Normalization Matrix**: Create `pkg/spatial` to handle Blender (Z-up) to Unity (Y-up) transformations.
- [ ] **Canonical Mapping**: Enhance `Store.MapID` to support bi-directional many-to-one relationships.

## Track 3: The Dashboard (Cognitive HUD)
- [ ] **React Frontend**: Build a Tailwind-based HUD that consumes the `/intent` and `/history` endpoints.
- [ ] **Visual Overlay**: Canvas-based 2D top-down map of agent focus points.

## Track 4: Environment Shims
- [ ] **Unity Shim**: C# script to fetch `/intent` and draw debug gizmos.
- [ ] **Blender Shim**: Python script for viewport "Gaze" rendering.
