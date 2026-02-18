using UnityEngine;
using UnityEngine.Networking;
using System.Collections;
using System.Collections.Generic;
using System;
using System.Net.WebSockets;
using System.Text;
using System.Text.RegularExpressions;
using System.Threading;
using System.Threading.Tasks;

namespace Vigilance {
    /// <summary>
    /// Vigilance HUD for Unity
    /// Renders AI thoughts and 'Hand of God' nudges as a tactical overlay
    /// </summary>
    public class VigilanceHUD : MonoBehaviour {
        public string agentID = "unity_agent";
        public string serverURL = "http://127.0.0.1:8080";
        
        private List<string> thoughts = new List<string>();
        private string activeNudge = "";
        private bool isBraked = false;
        private GUIStyle style;
        private ClientWebSocket ws;
        private CancellationTokenSource wsCts;
        private bool websocketLive = false;
        private readonly object stateLock = new object();

        void Start() {
            style = new GUIStyle();
            style.fontSize = 12;
            style.normal.textColor = Color.cyan;
            style.fontStyle = FontStyle.Bold;
            StartCoroutine(PollVigilance());
            StartWebSocketListener();
        }

        void OnDestroy() {
            if (wsCts != null) {
                wsCts.Cancel();
                wsCts.Dispose();
                wsCts = null;
            }
            if (ws != null) {
                ws.Dispose();
                ws = null;
            }
        }

        IEnumerator PollVigilance() {
            while (true) {
                if (websocketLive) {
                    // Keep a lightweight fallback poll running while websocket is healthy.
                    yield return new WaitForSeconds(2.0f);
                    continue;
                }

                // 1. Poll Thought History
                using (UnityWebRequest www = UnityWebRequest.Get($"{serverURL}/thought_history")) {
                    yield return www.SendWebRequest();
                    if (www.result == UnityWebRequest.Result.Success) {
                        Debug.Log("[Vigilance] HUD poll sync successful");
                    }
                }
                
                yield return new WaitForSeconds(1.0f);
            }
        }

        async void StartWebSocketListener() {
            wsCts = new CancellationTokenSource();
            ws = new ClientWebSocket();

            try {
                var wsURL = serverURL.Replace("https://", "wss://").Replace("http://", "ws://") + "/ws";
                await ws.ConnectAsync(new Uri(wsURL), wsCts.Token);
                websocketLive = true;
                Debug.Log("[Vigilance] HUD websocket connected");
                await ReceiveLoop(wsCts.Token);
            } catch (Exception ex) {
                websocketLive = false;
                Debug.LogWarning("[Vigilance] HUD websocket unavailable, continuing in polling mode: " + ex.Message);
            }
        }

        async Task ReceiveLoop(CancellationToken token) {
            byte[] buffer = new byte[64 * 1024];
            while (!token.IsCancellationRequested && ws != null && ws.State == WebSocketState.Open) {
                WebSocketReceiveResult result;
                var segment = new ArraySegment<byte>(buffer);
                try {
                    result = await ws.ReceiveAsync(segment, token);
                } catch (Exception ex) {
                    websocketLive = false;
                    Debug.LogWarning("[Vigilance] HUD websocket receive failed: " + ex.Message);
                    return;
                }

                if (result.MessageType == WebSocketMessageType.Close) {
                    websocketLive = false;
                    return;
                }

                var message = Encoding.UTF8.GetString(buffer, 0, result.Count);
                ApplySocketMessage(message);
            }
        }

        void ApplySocketMessage(string message) {
            bool brakeEvent = message.Contains("\"type\":\"emergency_brake\"");
            bool thoughtEvent = message.Contains("\"type\":\"thought_stream\"") || message.Contains("\"type\":\"human_override\"") || message.Contains("\"type\":\"intent_point\"");
            if (!brakeEvent && !thoughtEvent) {
                return;
            }

            lock (stateLock) {
                if (brakeEvent) {
                    isBraked = message.Contains("\"engaged\":true");
                }

                if (message.Contains("\"type\":\"human_override\"")) {
                    activeNudge = ExtractJsonString(message, "content");
                }

                if (thoughtEvent) {
                    var content = ExtractJsonString(message, "content");
                    if (!string.IsNullOrEmpty(content)) {
                        thoughts.Add(content);
                        if (thoughts.Count > 5) {
                            thoughts.RemoveAt(0);
                        }
                    }
                }
            }
        }

        string ExtractJsonString(string json, string key) {
            var match = Regex.Match(json, $"\"{Regex.Escape(key)}\"\\s*:\\s*\"([^\"]*)\"");
            if (!match.Success) return "";
            return match.Groups[1].Value;
        }

        void OnGUI() {
            float padding = 10f;
            float width = 400f;
            float height = 150f;

            // 1. Background
            GUI.color = isBraked ? new Color(0.8f, 0.1f, 0.1f, 0.5f) : new Color(0.05f, 0.05f, 0.1f, 0.7f);
            GUI.Box(new Rect(padding, padding, width, height), "");

            // 2. Header
            GUI.color = isBraked ? Color.red : Color.cyan;
            GUI.Label(new Rect(padding + 10, padding + 10, width, 20), 
                isBraked ? "🛑 VIGILANCE: EMERGENCY_BRAKE_ACTIVE" : $"👁️ VIGILANCE: MONITORING [{agentID}]", style);

            // 3. Hand of God
            if (!string.IsNullOrEmpty(activeNudge)) {
                GUI.color = Color.yellow;
                GUI.Label(new Rect(padding + 10, padding + 35, width, 20), $"▲ HAND_OF_GOD: {activeNudge}", style);
            }

            // 4. Thoughts
            GUI.color = Color.white;
            float y = padding + 60;
            foreach (var t in thoughts) {
                GUI.Label(new Rect(padding + 20, y, width, 20), $"> {t}", style);
                y += 18;
            }
        }
    }
}
