import React, { useEffect, useRef, useState } from 'react'

interface ThoughtLog {
  app_id?: string
  agent_id: string
  content: string
  time: number
  type: 'wire_tap' | 'thought_stream' | 'human_override' | 'intent_point' | 'attention_stream' | 'system_warning'
}

interface ThoughtStreamProps {
  logs: ThoughtLog[]
  activeHighlight: string | null
  onHighlightChange: (id: string | null) => void
  activeTimestamp?: number | null
  activeAppId?: string | null
  enforceAppScope?: boolean
}

const ThoughtStream: React.FC<ThoughtStreamProps> = ({ logs, activeHighlight, onHighlightChange, activeTimestamp, activeAppId, enforceAppScope }) => {
  const scrollRef = useRef<HTMLDivElement>(null)
  const [injectValue, setInjectValue] = useState('')
  const [targetScope, setTargetScope] = useState<string | null>(null)

  useEffect(() => {
    if (activeTimestamp) {
        // Find the log closest to the active timestamp
        const index = [...logs].reverse().findIndex(l => l.time <= activeTimestamp)
        if (index !== -1 && scrollRef.current) {
            const actualIndex = logs.length - 1 - index
            const element = scrollRef.current.children[actualIndex] as HTMLElement
            if (element) {
                element.scrollIntoView({ behavior: 'smooth', block: 'center' })
            }
        }
    } else if (scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight
    }
  }, [logs, activeTimestamp])

  useEffect(() => {
    if (!enforceAppScope || !activeAppId || !targetScope) {
      return
    }
    const [selectedAppID] = targetScope.split('::')
    if (selectedAppID !== activeAppId) {
      setTargetScope(null)
    }
  }, [activeAppId, enforceAppScope, targetScope])

  const handleInject = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!injectValue || !targetScope) return

    const [selectedAppID = '', selectedAgentID = ''] = targetScope.split('::')
    if (!selectedAgentID) return

    try {
      const payload: Record<string, string> = {
        agent_id: selectedAgentID,
        token: injectValue,
      }
      if (selectedAppID) {
        payload.app_id = selectedAppID
      }

      await fetch('/inject', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      })
      setInjectValue('')
    } catch (err) {
      console.error('Failed to inject token:', err)
    }
  }

  const targetOptions = (() => {
    const options = new Map<string, string>()
    const scopedApp = activeAppId && activeAppId.trim().length > 0 ? activeAppId.trim() : ''

    if (enforceAppScope && scopedApp) {
      options.set(`${scopedApp}::all`, `ALL_AGENTS (${scopedApp})`)
    } else {
      options.set(`::all`, 'ALL_AGENTS')
    }

    logs
      .filter(log => log.agent_id !== 'system' && log.agent_id !== 'all')
      .forEach(log => {
        const appID = (log.app_id && log.app_id.trim().length > 0) ? log.app_id.trim() : (scopedApp || 'default')
        const key = `${appID}::${log.agent_id}`
        if (!options.has(key)) {
          options.set(key, `${log.agent_id} @ ${appID}`)
        }
      })

    return Array.from(options.entries())
  })()

  const handleLogHover = (log: ThoughtLog) => {
    // Try to extract an ID or Label from the log content (heuristic)
    const match = log.content.match(/\[([a-zA-Z0-9_\-.]+)\]/) || log.content.match(/"id":\s*"([a-zA-Z0-9_\-.]+)"/)
    if (match) {
      onHighlightChange(match[1])
    }
  }

  return (
    <div className="flex flex-col h-full bg-slate-950 border border-slate-800 rounded-lg overflow-hidden shadow-2xl">
      <div className="px-4 py-2 bg-slate-900 border-b border-slate-800 flex justify-between items-center">
        <div className="flex items-center gap-2">
          <div className="w-2 h-2 rounded-full bg-cyan-500 animate-pulse"></div>
          <h3 className="text-[10px] font-black uppercase tracking-widest text-slate-400">Thought_Wire_Tap</h3>
        </div>
        <span className="text-[9px] font-mono text-slate-600">PROTOCOL: MCP_V1</span>
      </div>
      
      <div 
        ref={scrollRef}
        className="flex-grow p-4 font-mono text-[10px] overflow-y-auto space-y-2 scrollbar-thin custom-scrollbar"
      >
        {logs.length === 0 ? (
          <div className="h-full flex items-center justify-center opacity-20 italic">
            Awaiting wire tap data...
          </div>
        ) : (
          logs.map((log, i) => {
            const isHighlighted = activeHighlight && log.content.includes(activeHighlight)
            const isFuture = activeTimestamp && log.time > activeTimestamp
            const isExactMatch = activeTimestamp && Math.abs(log.time - activeTimestamp) < 500

            return (
              <div 
                key={i} 
                onMouseEnter={() => handleLogHover(log)}
                onMouseLeave={() => onHighlightChange(null)}
                className={`pb-2 border-b border-slate-900/50 transition-all duration-300 ${isHighlighted ? 'bg-cyan-500/10' : ''} ${isFuture ? 'opacity-20 grayscale' : 'opacity-100'} ${isExactMatch ? 'border-l-2 border-indigo-500 pl-2 bg-indigo-500/5' : ''} ${log.type === 'wire_tap' ? 'text-slate-500' : log.type === 'thought_stream' ? 'text-cyan-400' : 'text-amber-400'}`}
              >
                <div className="flex justify-between items-center mb-1 opacity-50">
                  <span className={`font-bold text-[9px] truncate max-w-[100px] ${log.type === 'human_override' ? 'text-amber-400' : ''}`}>
                    {log.type === 'human_override' && '▲ '}{log.agent_id}
                  </span>
                  <span>{new Date(log.time).toLocaleTimeString([], { hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit' })}</span>
                </div>
                <div className="whitespace-pre-wrap break-all leading-tight">
                  {log.type === 'wire_tap' ? (
                    <span className={`opacity-70 ${isHighlighted ? 'text-cyan-200 font-bold' : ''}`}>{log.content}</span>
                  ) : log.type === 'human_override' ? (
                    <span className="font-bold border-l-2 border-amber-500 pl-2 text-amber-300 bg-amber-500/10 py-1 block">{log.content}</span>
                  ) : log.type === 'intent_point' ? (
                    <span className="font-bold text-cyan-200 bg-cyan-900/20 px-1 rounded">{log.content}</span>
                  ) : (
                    <span className="font-bold">{log.content}</span>
                  )}
                </div>
              </div>
            )
          })
        )}
      </div>

      {/* Hand of God: Injection Input */}
      <div className="p-3 bg-slate-900 border-t border-slate-800">
        <form onSubmit={handleInject} className="flex flex-col gap-2">
            <div className="flex justify-between items-center text-[8px] font-bold text-slate-500 uppercase tracking-widest">
                <span>Hand_of_God</span>
                <select 
                    value={targetScope || ''} 
                    onChange={(e) => setTargetScope(e.target.value)}
                    className="bg-slate-800 border-none text-[8px] rounded px-1 outline-none text-amber-400"
                >
                    <option value="">Select Agent</option>
                    {targetOptions.map(([value, label]) => (
                        <option key={value} value={value}>{label}</option>
                    ))}
                </select>
            </div>
            <input 
                type="text" 
                value={injectValue}
                onChange={(e) => setInjectValue(e.target.value)}
                placeholder="Inject override token..."
                className="w-full bg-slate-800 border border-slate-700 text-xs font-mono p-1.5 rounded outline-none focus:border-amber-500 text-slate-200"
            />
            <button 
                type="submit"
                disabled={!injectValue || !targetScope}
                className="w-full bg-amber-600 hover:bg-amber-500 disabled:opacity-30 disabled:hover:bg-amber-600 text-[9px] font-black uppercase py-1 rounded transition-colors"
            >
                Execute Injection
            </button>
        </form>
      </div>
    </div>
  )
}

export default ThoughtStream
