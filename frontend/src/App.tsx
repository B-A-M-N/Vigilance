/**
 * Vigilance: Real-Time AI Intent Observability Hub
 * Copyright (C) 2026 B-A-M-N
 *
 * This software is dual-licensed under the GNU AGPLv3 and a 
 * Commercial "Work-or-Pay" Maintenance Agreement.
 *
 * You may use this file under the terms of the AGPLv3, provided 
 * you meet all requirements (including source disclosure).
 *
 * For commercial use, or to keep your modifications private, 
 * you must satisfy the requirements of the Commercial Path 
 * as defined in the LICENSE file at the project root.
 */

import { useEffect, useState, useMemo, useRef } from 'react'
import HybridSector from './components/HybridSector'
import ThoughtStream from './components/ThoughtStream'

interface IntentPoint {
  id: string
  agent_id: string
  label: string
  action: string
  timestamp: string
  reasoning: string
  confidence?: number
  target_type?: string
  agent_type?: string
  parent_id?: string
  file?: string
  line?: number
  metadata?: Record<string, any>
}

interface Conflict {
  entity_id: string
  agents: string[]
  actions: string[]
  severity: string
}

interface IntentState {
  points: IntentPoint[]
  mappings: Record<string, string>
  conflicts: Conflict[]
  summary: string
  updated_at: string
}

function App() {
  const [state, setState] = useState<IntentState>({ points: [], mappings: {}, conflicts: [], summary: '', updated_at: '' })
  const [activityMap, setActivityMap] = useState<Record<string, number>>({})
  const [frames, setFrames] = useState<Record<string, { agent_id: string, frame: string }>>({})
  const [thoughtLogs, setThoughtLogs] = useState<{agent_id: string, content: string, time: number, type: 'wire_tap' | 'thought_stream' | 'human_override'}[]>([])
  const [globalHighlight, setGlobalHighlight] = useState<string | null>(null)
  const [globalDVRTimestamp, setGlobalDVRTimestamp] = useState<number | null>(null)
  const [isBraked, setIsBraked] = useState(false)
  const [soloAgent, setSoloAgent] = useState<string | null>(null)
  
  const lastUpdateRef = useRef<number>(0)

  // Initial Sync: Fetch DVR thought history on load
  useEffect(() => {
    const fetchHistory = async () => {
      try {
        const res = await fetch('/thought_history')
        const data = await res.json()
        setThoughtLogs(data)
      } catch (err) {
        console.error('Failed to fetch initial history:', err)
      }
    }
    fetchHistory()
  }, [])

  // Remote Sync-Link: Relay highlight events to the backend/engine
  useEffect(() => {
    if (globalHighlight) {
      fetch('/highlight', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ target_id: globalHighlight, active: true })
      }).catch(() => {})
    } else {
      // Clear highlight
      fetch('/highlight', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ target_id: '', active: false })
      }).catch(() => {})
    }
  }, [globalHighlight])

  const toggleBrake = async () => {
    try {
      await fetch('/brake', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ engaged: !isBraked })
      })
      setIsBraked(!isBraked)
    } catch (err) {
      console.error('Failed to toggle brake:', err)
    }
  }

  useEffect(() => {
    // 1. WebSocket for Frames and Thought Stream
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const ws = new WebSocket(`${protocol}//${window.location.host}/ws`)

    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data)
        
        // JITTER BUFFER: 150ms delay to align WS frames with SSE state polling
        setTimeout(() => {
            // Handle Visual Frames
            if (data.agent_id && data.frame) {
              setFrames(prev => ({ ...prev, [data.agent_id]: data }))
            }

            // Handle Emergency Brake
            if (data.type === 'emergency_brake') {
              setIsBraked(data.engaged)
            }

            // Handle Wire Tap / Thought Stream / Override
            if (data.type === 'wire_tap' || data.type === 'thought_stream' || data.type === 'human_override' || data.type === 'intent_point') {
              const aid = data.agent_id || 'system'
              
              // REAL-TIME FOCUS: Update activity map immediately on token arrival
              // We cap activity at 50 to prevent grid layout thrashing
              setActivityMap(prev => ({
                ...prev,
                [aid]: Math.min((prev[aid] || 0) + 1, 50)
              }))

              setThoughtLogs(prev => {
                const next = [...prev, {
                  agent_id: aid,
                  content: data.type === 'wire_tap' ? data.payload : data.content,
                  time: data.time || Date.now(),
                  type: data.type
                }]
                return next.slice(-100)
              })
            }
        }, 150)
      } catch (err) {
        console.error('WS parse error:', err)
      }
    }

    // 2. Poll for Intent State with 100ms Buffer & Sequence Locking
    const fetchState = async () => {
      try {
        const res = await fetch('/intent')
        const data = await res.json()
        
        const updateTs = new Date(data.updated_at).getTime()
        
        // Jitter Resistance: Ignore stale updates that arrive out of order
        if (updateTs < lastUpdateRef.current) {
            return
        }
        lastUpdateRef.current = updateTs

        // Apply with delay to sync with potential WS frames (100ms compensation)
        setTimeout(() => {
            setState(data)
            
            // Update activity tracking
            setActivityMap(prev => {
              const next = { ...prev }
              data.points.forEach((p: IntentPoint) => {
                next[p.agent_id] = (next[p.agent_id] || 0) + 1
              })
              Object.keys(next).forEach(k => {
                next[k] *= 0.98
              })
              return next
            })
        }, 100)
      } catch (err) {
        console.error('Failed to fetch intent state:', err)
      }
    }

    const interval = setInterval(fetchState, 1000)
    
    return () => {
        clearInterval(interval)
        ws.close()
    }
  }, [])

  const sortedPoints = useMemo(() => {
    return [...state.points].sort((a, b) => {
        const actA = activityMap[a.agent_id] || 0
        const actB = activityMap[b.agent_id] || 0
        return actB - actA
    })
  }, [state.points, activityMap])

  const getGridSpan = (agentId: string) => {
    const activity = activityMap[agentId] || 0
    if (activity > 10) return 'md:col-span-2 md:row-span-2'
    return ''
  }

  const isStale = (timestamp: string) => {
    const diff = Date.now() - new Date(timestamp).getTime()
    return diff > 15000 
  }

  return (
    <div className={`min-h-screen transition-colors duration-500 p-8 font-sans ${isBraked ? 'bg-red-950/20' : 'bg-slate-900'} text-slate-100`}>
      <header className="mb-8 flex justify-between items-center border-b border-slate-800 pb-4">
        <div>
          <h1 className="text-3xl font-black text-cyan-400 tracking-tighter flex items-center gap-4">
            VIGILANCE_HUD
            {isBraked && (
              <span className="bg-red-600 text-white text-[10px] px-2 py-0.5 rounded animate-pulse shadow-[0_0_10px_rgba(220,38,38,0.5)]">
                EMERGENCY_BRAKE_ENGAGED
              </span>
            )}
          </h1>
          <div className="flex items-center gap-2 mt-1">
             <div className={`w-2 h-2 rounded-full animate-pulse shadow-lg ${isBraked ? 'bg-red-500 shadow-red-500/50' : 'bg-green-500 shadow-green-500/50'}`}></div>
             <p className="text-xs font-mono text-slate-400 uppercase tracking-widest">
                {state.summary || 'Awaiting Mission Summary...'}
             </p>
          </div>
        </div>
        <div className="text-right flex items-center gap-6">
          <button 
            onClick={toggleBrake}
            className={`px-4 py-2 rounded font-black text-xs uppercase tracking-tighter transition-all duration-300 transform hover:scale-105 ${isBraked ? 'bg-red-600 text-white shadow-[0_0_15px_rgba(220,38,38,0.4)]' : 'bg-slate-800 text-red-500 border border-red-900/50 hover:bg-red-950/20'}`}
          >
            {isBraked ? 'Disengage Brake' : 'Emergency Brake'}
          </button>
          <div className="flex flex-col items-end">
            <span className="text-[10px] font-bold font-mono text-slate-500 uppercase tracking-widest">Status: {isBraked ? 'HALTED' : 'Monitoring_Live'}</span>
            <span className="text-sm font-mono text-slate-300">{new Date().toLocaleTimeString()}</span>
          </div>
        </div>
      </header>

      {state.conflicts && state.conflicts.length > 0 && (
        <section className="mb-8 space-y-2">
          {state.conflicts.map((c, idx) => (
            <div key={`conflict-${idx}`} className={`border-l-4 p-4 flex items-center justify-between shadow-lg animate-pulse transition-colors duration-500 ${c.severity === 'high' ? 'bg-red-950/40 border-red-500' : 'bg-amber-950/40 border-amber-500'}`}>
              <div className="flex items-center gap-4">
                <div className={`p-2 rounded-full shadow-[0_0_10px_rgba(0,0,0,0.3)] ${c.severity === 'high' ? 'bg-red-500' : 'bg-amber-500'}`}>
                  <svg className="w-5 h-5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                  </svg>
                </div>
                <div>
                  <h4 className="text-sm font-black uppercase tracking-tight text-slate-100">Contention_Detected: {c.entity_id}</h4>
                  <p className="text-xs font-mono text-slate-400 opacity-80">Agents: {c.agents.join(' + ')} | Actions: {c.actions.join(' vs ')}</p>
                </div>
              </div>
              <span className={`text-[10px] font-black font-mono px-2 py-0.5 rounded uppercase ${c.severity === 'high' ? 'bg-red-500 text-white' : 'bg-amber-500 text-black'}`}>
                {c.severity}_severity
              </span>
            </div>
          ))}
        </section>
      )}
      
      <main className="flex flex-col lg:flex-row gap-6 h-[calc(100vh-200px)]">
        {/* Main Intent Grid */}
        <div className="flex-grow overflow-y-auto pr-2 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 auto-rows-max">
          {sortedPoints.filter(p => !soloAgent || p.agent_id === soloAgent).length > 0 ? (
            sortedPoints.filter(p => !soloAgent || p.agent_id === soloAgent).map((p) => (
              <div key={`${p.agent_id}-${p.id}`} className={`transition-all duration-700 ease-in-out ${soloAgent ? 'md:col-span-3 h-[600px]' : getGridSpan(p.agent_id)}`}>
                <HybridSector 
                  label={p.label}
                  agentId={p.agent_id}
                  action={p.action}
                  confidence={p.confidence}
                  reasoning={p.reasoning}
                  file={p.file}
                  line={p.line}
                  stale={isStale(p.timestamp)}
                  parentId={p.parent_id}
                  metadata={p.metadata}
                  globalHighlight={globalHighlight}
                  onHighlightChange={setGlobalHighlight}
                  globalDVRTimestamp={globalDVRTimestamp}
                  onDVRChange={setGlobalDVRTimestamp}
                  isSolo={soloAgent === p.agent_id}
                  onSoloToggle={() => setSoloAgent(soloAgent === p.agent_id ? null : p.agent_id)}
                  frame={frames[p.agent_id]?.frame || (p.agent_type === 'Unity' ? frames['unity_vision_broadcaster']?.frame : p.agent_type === 'Blender' ? frames['blender_vision_broadcaster']?.frame : undefined)}
                />
              </div>
            ))
          ) : (
            <div className="col-span-full border border-dashed border-slate-700 rounded-lg p-24 flex flex-col items-center justify-center opacity-30">
              <div className="w-16 h-16 border-4 border-slate-800 border-t-cyan-500 rounded-full animate-spin mb-6"></div>
              <p className="text-xl font-mono text-slate-500 animate-pulse">SCANNING_FOR_INTENT_STREAMS...</p>
            </div>
          )}
        </div>

        {/* Thought Stream Sidebar */}
        <div className="w-full lg:w-80 flex-shrink-0 flex flex-col gap-4">
           <ThoughtStream 
             logs={thoughtLogs} 
             activeHighlight={globalHighlight}
             onHighlightChange={setGlobalHighlight}
             activeTimestamp={globalDVRTimestamp}
           />
        </div>
      </main>

      <footer className="mt-12 pt-4 border-t border-slate-800 flex justify-between items-center text-[10px] font-mono text-slate-600 uppercase tracking-widest">
        <div>System_Core: v1.0.0-HYBRID</div>
        <div>Active_Threads: {state.points.length}</div>
        <div>Last_Handshake: {state.updated_at ? new Date(state.updated_at).toISOString() : 'N/A'}</div>
      </footer>
    </div>
  )
}

export default App
