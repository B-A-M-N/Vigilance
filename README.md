# Vigilance: Real-time AI Intent Vision

Vigilance is an MCP (Model Context Protocol) server that translates raw AI behavior into human-readable attention cues across **Unity**, **Blender**, and **VS Code**.

## 🚀 Launching the Bus
```bash
make run
```
By default, the bus starts on `http://localhost:8080`.

## 🔗 The Hooks
Anyone can "hook in" using these three methods:

### 1. The AI Hook (MCP)
Agents connect to `http://localhost:8080/sse` and use the `track_intent` tool.

### 2. The HUD Hook (HTTP GET)
Unity or Blender can retrieve the global "Mind Map" with a simple request:
```bash
curl http://localhost:8080/intent
```

### 3. The Live Hook (SSE)
Subscribe to the real-time stream at `http://localhost:8080/sse` to receive instant updates as the AI thinks.

## 4-MCP Ecosystem Alignment
Vigilance is designed to work alongside:
- **BlenderVibeBridge**: Manipulates Blender scenes.
- **UnityVibeBridge**: Manipulates Unity scenes.
- **VibeSync**: Synchronizes data between the two.
- **Vigilance**: The cognitive layer that shows *why* things are moving.