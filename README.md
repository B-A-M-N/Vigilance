# 👁️ Vigilance: Real-Time AI Intent Vision

**The Observability Hub for the Vibe Ecosystem.**

Vigilance is a **Global Observability Hub** designed to strip away the "black box" of AI operations. It provides a transparent view into what an agent sees and what it claims to be doing, translating raw AI behavior into real-time visual cues.

Vigilance does **not** command agents. It is a pure **Data Sink** where agents broadcast their state so humans can monitor them.

> **Status:** 🛠️ Active Development.
> **Confirmed Feature:** Real-time frame ingestion and broadcast (The AI's "Eyes") are fully operational.

---

## 🚌 Theory of Operation: The Data Sink
Vigilance acts as a **Flight Recorder**. It is a central exchange where agents (text-based or multi-modal) broadcast their visual focus and intended actions. This allows a user to oversee AI agents in real-time without them being a complete black box.

---

## 🚀 Launching the Hub
The Hub coordinates all incoming reports and broadcasts them to the dashboard.
```bash
make run
```
*Default Dashboard: `http://127.0.0.1:8080`*

---

## 🔗 The Observability Hooks
Vigilance provides channels for agents to report their state:

### 1. The Visual Pulse (POST) ✅ *STABLE*

The "Eyes" of the system. Any agent can push a base64 screenshot to the hub to show the user exactly what it is looking at.



![Agent Capture Proof](assets/agent_capture_proof.png)

*Proof: A screenshot captured by an agent during a relay task, broadcasted instantly to the Vigilance Hub.*



```bash

# Push a frame via curl
curl -X POST http://127.0.0.1:8080/frame \
     -H "Content-Type: application/json" \
     -d '{"agent_id": "agent_01", "frame": "BASE64_DATA"}'
```
*Or use the utility:* `./vigilance_capture.sh <agent_id>`

### 2. The Intent Log (MCP/POST) 🛠️ *WIP*
The "Thought" report. Agents announce their intended actions (derived from Tool Call tags) so the user can see what the AI is about to attempt.
* **Direct Write:** `POST /track`
* **MCP Tool:** `track_intent`

### 3. The Monitor Hook (HTTP/WS)
External tools or dashboards pull the global state to render overlays or logs.
```bash
curl http://127.0.0.1:8080/intent
```

### 4. The Analytic HUD (React)
A real-time web dashboard (included) to monitor the AI's reported "train of thought" and visual captures.

---

## 🌌 Ecosystem Alignment
Vigilance is the transparency layer for the Vibe suite:
- **UnityVibeBridge / BlenderVibeBridge**: The Action (Hands).
- **VibeSync**: The Synchronization (Nerves).
- **Vigilance**: The Observability (Eyes).

---

## 🛡️ Privacy & Local-First
All data remains local. Your screenshots and logs never leave your system. Vigilance is built for those who want to see what their local AI is doing without sending data to a third-party monitor.
