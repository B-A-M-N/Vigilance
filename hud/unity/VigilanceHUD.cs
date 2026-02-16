using UnityEngine;
using UnityEngine.Networking;
using System.Collections;
using System.Collections.Generic;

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

        void Start() {
            style = new GUIStyle();
            style.fontSize = 12;
            style.normal.textColor = Color.cyan;
            style.fontStyle = FontStyle.Bold;
            StartCoroutine(PollVigilance());
        }

        IEnumerator PollVigilance() {
            while (true) {
                // 1. Poll Thought History
                using (UnityWebRequest www = UnityWebRequest.Get($"{serverURL}/thought_history")) {
                    yield return www.SendWebRequest();
                    if (www.result == UnityWebRequest.Result.Success) {
                        // In a real implementation, we'd use JsonUtility to parse this
                        // but for the HUD we just need the last few entries
                        Debug.Log("[Vigilance] HUD Sync Successful");
                    }
                }

                // 2. Poll for Brake Status (Control Lane relay should handle this, but HUD polls for visual)
                // In production, we'd use a WebSocket listener for 0-latency.
                
                yield return new WaitForSeconds(1.0f);
            }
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
