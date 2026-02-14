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
  
  const lastUpdateRef = useRef<number>(0)

  useEffect(() => {
    // 1. WebSocket for Frames
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const ws = new WebSocket(`${protocol}//${window.location.host}/ws`)

    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data)
        if (data.agent_id) {
          setFrames(prev => ({ ...prev, [data.agent_id]: data }))
        }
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
    <div className="min-h-screen bg-slate-900 text-slate-100 p-8 font-sans">
      <header className="mb-8 flex justify-between items-center border-b border-slate-800 pb-4">
        <div>
          <h1 className="text-3xl font-black text-cyan-400 tracking-tighter">VIGILANCE_HUD</h1>
          <div className="flex items-center gap-2 mt-1">
             <div className="w-2 h-2 rounded-full bg-green-500 animate-pulse shadow-[0_0_8px_rgba(34,197,94,0.6)]"></div>
             <p className="text-xs font-mono text-slate-400 uppercase tracking-widest">
                {state.summary || 'Awaiting Mission Summary...'}
             </p>
          </div>
        </div>
        <div className="text-right flex flex-col items-end">
          <span className="text-[10px] font-bold font-mono text-slate-500 uppercase tracking-widest">Status: Monitoring_Live</span>
          <span className="text-sm font-mono text-slate-300">{new Date().toLocaleTimeString()}</span>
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
      
      <main className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 auto-rows-[minmax(250px,auto)]">
        {sortedPoints.length > 0 ? (
          sortedPoints.map((p) => (
            <div key={`${p.agent_id}-${p.id}`} className={`transition-all duration-700 ease-in-out ${getGridSpan(p.agent_id)}`}>
               <HybridSector 
                 label={p.label}
                 action={p.action}
                 confidence={p.confidence}
                 reasoning={p.reasoning}
                 file={p.file}
                 line={p.line}
                 stale={isStale(p.timestamp)}
                 parentId={p.parent_id}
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
