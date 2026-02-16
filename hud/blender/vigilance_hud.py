import bpy
import bgl
import blf
import json
import threading
import time
from websocket import create_connection

# Vigilance: Blender HUD Overlay
# Renders AI thoughts and 'Hand of God' nudges directly in the 3D Viewport

class VigilanceHUD:
    def __init__(self, agent_id="blender_agent", server_url="ws://127.0.0.1:8080/ws"):
        self.agent_id = agent_id
        self.server_url = server_url
        self.thoughts = []
        self.active_nudge = ""
        self.braked = False
        self.running = False
        self.ws = None
        self._handler = None

    def start(self):
        self.running = True
        self.thread = threading.Thread(target=self._listen)
        self.thread.daemon = True
        self.thread.start()
        self._handler = bpy.types.SpaceView3D.draw_handler_add(self.draw_callback, (), 'WINDOW', 'POST_PIXEL')

    def stop(self):
        self.running = False
        if self._handler:
            bpy.types.SpaceView3D.draw_handler_remove(self._handler, 'WINDOW')
        if self.ws:
            self.ws.close()

    def _listen(self):
        while self.running:
            try:
                self.ws = create_connection(self.server_url)
                while self.running:
                    msg = self.ws.recv()
                    data = json.loads(msg)
                    
                    if data.get("type") == "thought_stream" or data.get("type") == "intent_point":
                        if data.get("agent_id") == self.agent_id:
                            self.thoughts.append(data.get("content", ""))
                            self.thoughts = self.thoughts[-5:] # Keep last 5
                    
                    elif data.get("type") == "human_override":
                        if data.get("agent_id") == self.agent_id or data.get("agent_id") == "all":
                            self.active_nudge = data.get("content", "")
                    
                    elif data.get("type") == "emergency_brake":
                        self.braked = data.get("engaged", False)
            except Exception as e:
                print(f"[Vigilance] WS Error: {e}")
                time.sleep(2)

    def draw_callback(self):
        font_id = 0
        blf.size(font_id, 14, 72)
        
        # 1. Background Rect for contrast
        bgl.glEnable(bgl.GL_BLEND)
        bgl.glBegin(bgl.GL_QUADS)
        if self.braked:
            bgl.glColor4f(0.8, 0.1, 0.1, 0.4) # Red pulse if braked
        else:
            bgl.glColor4f(0.05, 0.05, 0.1, 0.6)
        bgl.glVertex2f(10, 10)
        bgl.glVertex2f(400, 10)
        bgl.glVertex2f(400, 150)
        bgl.glVertex2f(10, 150)
        bgl.glEnd()

        # 2. Status Header
        y = 130
        blf.position(font_id, 20, y, 0)
        if self.braked:
            bgl.glColor4f(1.0, 0.2, 0.2, 1.0)
            blf.draw(font_id, "🛑 VIGILANCE: EMERGENCY_BRAKE_ACTIVE")
        else:
            bgl.glColor4f(0.2, 0.8, 1.0, 1.0)
            blf.draw(font_id, f"👁️ VIGILANCE: MONITORING [{self.agent_id}]")

        # 3. Hand of God Nudge
        if self.active_nudge:
            y -= 25
            bgl.glColor4f(1.0, 0.8, 0.2, 1.0)
            blf.position(font_id, 20, y, 0)
            blf.draw(font_id, f"▲ HAND_OF_GOD: {self.active_nudge}")

        # 4. Thought Stream
        bgl.glColor4f(0.8, 0.8, 0.8, 0.8)
        for thought in reversed(self.thoughts):
            y -= 18
            blf.position(font_id, 30, y, 0)
            blf.draw(font_id, f"> {thought[:50]}")

# Integration Stub for Blender UI
def register():
    print("Vigilance HUD Registered. Run 'VigilanceHUD().start()' to activate.")

if __name__ == "__main__":
    register()
