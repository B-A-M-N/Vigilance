import React, { useState, useMemo } from 'react'
import Prism from 'prismjs'
import 'prismjs/themes/prism-tomorrow.css'
import 'prismjs/components/prism-javascript'
import 'prismjs/components/prism-typescript'
import 'prismjs/components/prism-json'
import 'prismjs/components/prism-python'
import 'prismjs/components/prism-csharp'
import 'prismjs/components/prism-bash'

interface BoundingBox {
  id?: string
  x: number
  y: number
  width: number
  height: number
  label?: string
  color?: string
}

interface HybridSectorProps {
  label: string
  appId?: string
  agentId: string
  action?: string
  confidence?: number
  reasoning?: string
  file?: string
  line?: number
  stale?: boolean
  parentId?: string
  frame?: string // Base64 encoded JPEG (Fallback)
  metadata?: Record<string, any>
  globalHighlight?: string | null
  onHighlightChange?: (id: string | null) => void
  globalDVRTimestamp?: number | null
  onDVRChange?: (ts: number | null) => void
  isSolo?: boolean
  onSoloToggle?: () => void
}

const HybridSector: React.FC<HybridSectorProps> = ({ label, appId, agentId, action, confidence, reasoning, file, line, stale, parentId, frame, metadata, globalHighlight, onHighlightChange, globalDVRTimestamp, onDVRChange, isSolo, onSoloToggle }) => {
  const [focusMode, setFocusMode] = useState<'split' | 'visual' | 'logic'>('split')
  const [streamMode, setStreamMode] = useState<'live' | 'snapshot' | 'dvr'>('live')
  const [isHovered, setIsHovered] = useState(false)
  const [localHighlight, setLocalHighlight] = useState<string | null>(null)
  
  // DVR State
  const [dvrHistory, setDvrHistory] = useState<{frames: string[], timestamps: number[]}>({frames: [], timestamps: []})
  const [dvrIntents, setDvrIntents] = useState<any[]>([])
  const [dvrIndex, setDvrIndex] = useState(0)
  const [isFetchingDvr, setIsFetchingDvr] = useState(false)

  const activeHighlight = globalHighlight || localHighlight
  const activeTS = globalDVRTimestamp || (streamMode === 'dvr' ? dvrHistory.timestamps[dvrIndex] : null)

  // STUB: Dependency Glow (Future Local Model Support)
  const handleTokenClick = (token: string) => {
    console.log(`[Vigilance] Token Focus Stub: ${token}`)
  }

  const dvrMatch = useMemo(() => {
    if ((streamMode !== 'dvr' && !globalDVRTimestamp) || dvrIntents.length === 0) return null
    const ts = activeTS || 0
    return [...dvrIntents].reverse().find(p => new Date(p.timestamp).getTime() <= ts)
  }, [streamMode, dvrIntents, activeTS, globalDVRTimestamp])

  const dvrReasoning = useMemo(() => {
    if (streamMode !== 'dvr' && !globalDVRTimestamp) return reasoning
    return dvrMatch ? dvrMatch.reasoning : "// No historical intent for this frame"
  }, [streamMode, dvrMatch, reasoning, globalDVRTimestamp])

  const boundingBoxes: BoundingBox[] = useMemo(() => {
    if (streamMode === 'dvr' || globalDVRTimestamp) {
        if (dvrMatch?.metadata?.boxes) return dvrMatch.metadata.boxes
        return []
    }
    if (!metadata?.boxes) return []
    return Array.isArray(metadata.boxes) ? metadata.boxes : []
  }, [metadata, streamMode, dvrMatch, globalDVRTimestamp])

  const gazeFrustum = useMemo(() => {
    const data = (streamMode === 'dvr' || globalDVRTimestamp) ? dvrMatch?.metadata?.gaze : metadata?.gaze
    if (!data || typeof data !== 'object') return null
    return data
  }, [metadata, streamMode, dvrMatch, globalDVRTimestamp])

  const reasoningLines = useMemo(() => {
    const r = (streamMode === 'dvr' || globalDVRTimestamp) ? dvrReasoning : reasoning
    if (!r) return ["// Awaiting reasoning..."]
    return r.split('\n')
  }, [reasoning, dvrReasoning, streamMode, globalDVRTimestamp])

  const handleLineHover = (lineText: string) => {
    const match = boundingBoxes.find(box => 
      (box.label && lineText.toLowerCase().includes(box.label.toLowerCase())) || 
      (box.id && lineText.includes(box.id))
    )
    if (match) {
      const id = match.id || match.label || null
      setLocalHighlight(id)
      if (onHighlightChange) onHighlightChange(id)
    } else {
      setLocalHighlight(null)
      if (onHighlightChange) onHighlightChange(null)
    }
  }

  const getActionColor = () => {
    const currentAct = streamMode === 'dvr' ? (dvrMatch?.action || 'idle') : action
    const currentConf = streamMode === 'dvr' ? (dvrMatch?.confidence || 1.0) : confidence

    if (currentConf !== undefined && currentConf < 0.5) return 'border-red-500 text-red-500'
    if (currentAct === 'conflict') return 'border-red-600 text-red-600'
    
    switch (currentAct) {
      case 'modify': 
      case 'generate': return 'border-amber-500 text-amber-500'
      case 'read':
      case 'inspect': return 'border-cyan-500 text-cyan-500'
      case 'move': return 'border-indigo-500 text-indigo-500'
      default: return 'border-slate-500 text-slate-500'
    }
  }

  const getStatusBg = () => {
    const currentAct = streamMode === 'dvr' ? (dvrMatch?.action || 'idle') : action
    const currentConf = streamMode === 'dvr' ? (dvrMatch?.confidence || 1.0) : confidence

    if (currentConf !== undefined && currentConf < 0.5) return 'bg-red-500/20 text-red-400'
    if (currentAct === 'conflict') return 'bg-red-600/20 text-red-400'
    
    switch (currentAct) {
      case 'modify': 
      case 'generate': return 'bg-amber-500/20 text-amber-400'
      case 'read':
      case 'inspect': return 'bg-cyan-500/20 text-cyan-400'
      case 'move': return 'bg-indigo-500/20 text-indigo-400'
      default: return 'bg-slate-700/50 text-slate-400'
    }
  }

  const fetchDvrHistory = async () => {
    setIsFetchingDvr(true)
    try {
      const appParam = encodeURIComponent(appId || metadata?.app_id || 'default')
      const fRes = await fetch(`/frame_history?agent_id=${encodeURIComponent(agentId)}&app_id=${appParam}`)
      const fData = await fRes.json()
      setDvrHistory(fData)
      setDvrIndex(fData.frames.length - 1)
      if (onDVRChange) onDVRChange(fData.timestamps[fData.frames.length - 1])

      const iRes = await fetch(`/intent?app_id=${appParam}`)
      const iData = await iRes.json()
      const points = Array.isArray(iData?.points) ? iData.points : []
      setDvrIntents(points.filter((p: any) => p.agent_id === agentId))

      setStreamMode('dvr')
    } catch (err) {
      console.error('Failed to fetch DVR history:', err)
    } finally {
      setIsFetchingDvr(false)
    }
  }

  const currentActionLabel = (streamMode === 'dvr' ? dvrMatch?.action : action) || 'idle'
  const currentConfidence = (streamMode === 'dvr' ? dvrMatch?.confidence : confidence) || 0

  const visualWeight = useMemo(() => {
    if (focusMode !== 'split') return ''
    if (currentActionLabel === 'move' || currentActionLabel === 'inspect') return 'basis-[70%] flex-grow-[2]'
    if (currentActionLabel === 'read' || currentActionLabel === 'generate') return 'basis-[30%] flex-grow-[1]'
    return 'basis-1/2'
  }, [focusMode, currentActionLabel])

  const logicWeight = useMemo(() => {
    if (focusMode !== 'split') return ''
    if (currentActionLabel === 'move' || currentActionLabel === 'inspect') return 'basis-[30%] flex-grow-[1]'
    if (currentActionLabel === 'read' || currentActionLabel === 'generate') return 'basis-[70%] flex-grow-[2]'
    return 'basis-1/2'
  }, [focusMode, currentActionLabel])

  const renderSVGOverlay = () => (
    <svg className="absolute inset-0 w-full h-full pointer-events-none z-20">
      {/* Gaze Frustum Overlay */}
      {gazeFrustum && (
        <g opacity="0.4">
          <path 
            d={`M ${gazeFrustum.x}% ${gazeFrustum.y}% L ${gazeFrustum.x - 10}% ${gazeFrustum.y + 20}% L ${gazeFrustum.x + 10}% ${gazeFrustum.y + 20}% Z`}
            fill={gazeFrustum.color || "#ffffff"}
            className="animate-pulse"
          />
          <circle cx={`${gazeFrustum.x}%`} cy={`${gazeFrustum.y}%`} r="3" fill="#ef4444" />
        </g>
      )}

      {boundingBoxes.map((box, i) => {
        const isHighlighted = activeHighlight === (box.id || box.label)
        return (
          <g 
            key={i} 
            className="pointer-events-auto cursor-crosshair"
            onMouseEnter={() => {
                const id = box.id || box.label || null
                setLocalHighlight(id)
                if (onHighlightChange) onHighlightChange(id)
            }}
            onMouseLeave={() => {
                setLocalHighlight(null)
                if (onHighlightChange) onHighlightChange(null)
            }}
          >
            <rect 
              x={`${box.x}%`} 
              y={`${box.y}%`} 
              width={`${box.width}%`} 
              height={`${box.height}%`}
              fill={isHighlighted ? `${box.color || "#22d3ee"}22` : "none"}
              stroke={box.color || "#22d3ee"}
              strokeWidth={isHighlighted ? "3" : "2"}
              className="transition-all duration-200"
              strokeDasharray={isHighlighted ? "none" : "4 2"}
            />
            {(box.label || isHighlighted) && (
              <text 
                x={`${box.x}%`} 
                y={`${box.y - 2}%`} 
                fill={box.color || "#22d3ee"}
                className={`text-[10px] font-bold font-mono uppercase transition-all ${isHighlighted ? 'scale-110' : ''}`}
              >
                {box.label || box.id} {isHighlighted && "«"}
              </text>
            )}
          </g>
        )
      })}
    </svg>
  )

  return (
    <div 
      className={`flex flex-col border-2 rounded-lg bg-slate-900 overflow-hidden transition-all duration-300 ${getActionColor().split(' ')[0]} ${stale ? 'opacity-70 grayscale-[0.5]' : ''} ${isHovered ? 'shadow-[0_0_15px_rgba(34,211,238,0.2)]' : 'shadow-lg'} ${metadata?.alert === 'TACTICAL_RED_ALERT' ? 'animate-[pulse_1s_infinite] !border-red-600' : ''} ${isSolo ? 'h-full' : 'h-96'}`}
      onMouseEnter={() => setIsHovered(true)}
      onMouseLeave={() => setIsHovered(false)}
    >
      <div className="flex justify-between items-center px-4 py-2 bg-slate-800 border-b border-slate-700">
        <div className="flex items-center gap-2">
           <div className={`w-2 h-2 rounded-full animate-pulse ${stale ? 'bg-slate-500' : getActionColor().split(' ')[1].replace('text-', 'bg-')}`}></div>
           <h3 className="text-sm font-bold uppercase tracking-wider text-slate-200">
             {label} {streamMode === 'dvr' && <span className="text-indigo-400 ml-1 text-[10px]">[REPLAY]</span>}
             {metadata?.alert === 'TACTICAL_RED_ALERT' && <span className="text-red-500 ml-2 text-[10px] animate-bounce">! ANOMALY_DETECTED</span>}
           </h3>
           {stale && streamMode !== 'dvr' && <span className="text-[9px] bg-red-950/40 text-red-400 px-1 rounded border border-red-900/50 animate-pulse">SIGNAL_LOST</span>}
        </div>
        <div className="flex gap-2">
          <button 
            onClick={onSoloToggle} 
            className={`text-[10px] px-2 py-0.5 rounded transition-colors ${isSolo ? 'bg-amber-600 text-white shadow-[0_0_8px_rgba(217,119,6,0.4)]' : 'bg-slate-700 text-slate-400 hover:bg-slate-650'}`}
          >
            {isSolo ? 'Minimize' : 'Solo'}
          </button>
          <div className="w-px h-4 bg-slate-700 mx-1"></div>
          <button onClick={() => setFocusMode('visual')} className={`text-[10px] px-2 py-0.5 rounded transition-colors ${focusMode === 'visual' ? 'bg-slate-600 text-white' : 'bg-slate-700 text-slate-400 hover:bg-slate-650'}`}>Visual</button>
          <button onClick={() => setFocusMode('split')} className={`text-[10px] px-2 py-0.5 rounded transition-colors ${focusMode === 'split' ? 'bg-slate-600 text-white' : 'bg-slate-700 text-slate-400 hover:bg-slate-650'}`}>Split</button>
          <button onClick={() => setFocusMode('logic')} className={`text-[10px] px-2 py-0.5 rounded transition-colors ${focusMode === 'logic' ? 'bg-slate-600 text-white' : 'bg-slate-700 text-slate-400 hover:bg-slate-650'}`}>Logic</button>
        </div>
      </div>

      <div className="flex-grow flex min-h-0 relative">
        {stale && streamMode !== 'dvr' && (
            <div className="absolute inset-0 z-40 backdrop-blur-[2px] bg-red-950/10 pointer-events-none flex items-center justify-center">
                <div className="bg-black/80 px-4 py-2 border-2 border-red-600/50 shadow-2xl flex flex-col items-center gap-1">
                    <div className="text-[12px] font-black text-red-500 uppercase tracking-tighter animate-pulse">Connection_Interrupted</div>
                    <div className="text-[8px] font-mono text-slate-400 uppercase tracking-[0.2em]">Retrying_Handshake...</div>
                </div>
            </div>
        )}
        {/* Visual Pane */}
        {(focusMode === 'split' || focusMode === 'visual') && (
          <div className={`relative bg-slate-950 flex flex-col transition-all duration-500 ${focusMode === 'split' ? `${visualWeight} border-r border-slate-800` : 'w-full'}`}>
            <div className="absolute top-2 left-2 px-2 py-1 bg-black/50 text-[10px] uppercase font-bold text-slate-400 z-10 flex items-center gap-2">
              <span>Visual Context</span>
              {streamMode === 'live' && <div className="w-1 h-1 rounded-full bg-red-500 animate-ping"></div>}
            </div>

            <div className="absolute top-2 right-2 z-10 flex gap-1">
              <button 
                onClick={(e) => { e.stopPropagation(); fetchDvrHistory(); }}
                disabled={isFetchingDvr}
                className={`text-[8px] px-1 rounded ${streamMode === 'dvr' ? 'bg-indigo-600 text-white' : 'bg-slate-800 text-slate-500'} ${isFetchingDvr ? 'animate-pulse' : ''}`}
              >DVR</button>
              <button 
                onClick={(e) => { e.stopPropagation(); setStreamMode('live'); }}
                className={`text-[8px] px-1 rounded ${streamMode === 'live' ? 'bg-red-600 text-white' : 'bg-slate-800 text-slate-500'}`}
              >LIVE</button>
              <button 
                onClick={(e) => { e.stopPropagation(); setStreamMode('snapshot'); }}
                className={`text-[8px] px-1 rounded ${streamMode === 'snapshot' ? 'bg-cyan-600 text-white' : 'bg-slate-800 text-slate-500'}`}
              >SNAP</button>
            </div>
            
            {streamMode === 'live' ? (
                <div className="flex-grow relative overflow-hidden bg-black">
                    <img 
                      src={`/stream/${encodeURIComponent(agentId)}?app_id=${encodeURIComponent(appId || metadata?.app_id || 'default')}`}
                      className="w-full h-full object-cover opacity-90" 
                      alt="Live Agent Stream" 
                      onError={() => setStreamMode('snapshot')}
                    />
                    {renderSVGOverlay()}
                    <div className="absolute inset-0 bg-gradient-to-t from-slate-950/40 to-transparent pointer-events-none"></div>
                </div>
            ) : streamMode === 'dvr' && dvrHistory.frames.length > 0 ? (
                <div className="flex-grow relative overflow-hidden bg-slate-950 flex flex-col">
                    <img 
                      src={`data:image/jpeg;base64,${dvrHistory.frames[dvrIndex]}`} 
                      className="flex-grow w-full h-full object-cover opacity-90" 
                      alt="DVR History Frame" 
                    />
                    {renderSVGOverlay()}
                    <div className="absolute bottom-0 left-0 right-0 p-2 bg-black/80 flex flex-col gap-1 z-30">
                        <div className="flex justify-between text-[8px] font-mono text-slate-400">
                            <span>T-MINUS: {Math.round((Date.now() - dvrHistory.timestamps[dvrIndex]) / 1000)}s</span>
                            <span>{new Date(dvrHistory.timestamps[dvrIndex]).toLocaleTimeString()}</span>
                        </div>
                        <input 
                            type="range" 
                            min="0" 
                            max={dvrHistory.frames.length - 1} 
                            value={dvrIndex} 
                            onChange={(e) => {
                                const idx = parseInt(e.target.value)
                                setDvrIndex(idx)
                                if (onDVRChange) onDVRChange(dvrHistory.timestamps[idx])
                            }}
                            className="w-full h-1 bg-indigo-900 rounded-lg appearance-none cursor-pointer accent-indigo-400"
                        />
                    </div>
                    <div className="absolute inset-0 border-2 border-indigo-500/30 pointer-events-none"></div>
                    <div className="absolute top-10 left-1/2 -translate-x-1/2 px-2 py-0.5 bg-indigo-600 text-white text-[9px] font-bold rounded shadow-lg animate-pulse">INSTANT_REPLAY</div>
                </div>
            ) : frame ? (
                <div className="flex-grow relative overflow-hidden">
                    <img src={`data:image/jpeg;base64,${frame}`} className="w-full h-full object-cover opacity-80" alt="Agent Vision Snapshot" />
                    {renderSVGOverlay()}
                    <div className="absolute inset-0 bg-gradient-to-t from-slate-950/40 to-transparent pointer-events-none"></div>
                </div>
            ) : (
                <div className={`flex-grow flex items-center justify-center transition-opacity duration-300 ${isHovered ? 'opacity-60' : 'opacity-20'}`}>
                    <svg className={`w-16 h-16 transition-transform duration-500 ${isHovered ? 'scale-110 text-cyan-400' : 'scale-100 text-slate-600'}`} fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1} d="M15 10l4.553-2.276A1 1 0 0121 8.618v6.764a1 1 0 01-1.447.894L15 14M5 18h8a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v8a2 2 0 002 2z" />
                    </svg>
                </div>
            )}

            {isHovered && file && streamMode !== 'dvr' && (
                <div className="absolute bottom-4 left-0 right-0 text-center animate-bounce">
                    <span className="bg-cyan-500 text-black text-[9px] px-2 py-0.5 font-bold rounded-full uppercase tracking-tighter">Sync_Link: {file.split('/').pop()}</span>
                </div>
            )}
          </div>
        )}

        {/* Logic Pane */}
        {(focusMode === 'split' || focusMode === 'logic') && (
          <div className={`relative bg-slate-900 flex flex-col transition-all duration-500 ${focusMode === 'split' ? logicWeight : 'w-full'}`}>
             <div className="absolute top-2 left-2 px-2 py-1 bg-black/50 text-[10px] uppercase font-bold text-slate-400 z-10">Logic Context</div>
             <div className={`flex-grow p-4 pt-10 font-mono text-xs overflow-auto custom-scrollbar transition-colors duration-300 ${isHovered ? 'bg-slate-800/50 text-slate-100' : 'text-slate-400'}`}>
                {parentId && (
                    <div className="text-slate-500 mb-2 flex items-center gap-1 opacity-60">
                        <svg className="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M3 10h10a8 8 0 018 8v2M3 10l6 6m-6-6l6-6" />
                        </svg>
                        <span>PARENT_CONTEXT: {parentId}</span>
                    </div>
                )}
                {(() => {
                  const currentFile = (streamMode === 'dvr' || globalDVRTimestamp) ? dvrMatch?.file : file
                  const currentLine = (streamMode === 'dvr' || globalDVRTimestamp) ? dvrMatch?.line : line
                  if (currentFile) return <div className={`mb-2 transition-colors ${isHovered ? 'text-cyan-400 font-bold' : 'text-cyan-600'}`}>// File: {currentFile}:{currentLine}</div>
                  return null
                })()}
                <div className="flex flex-col gap-0.5 italic opacity-80 overflow-hidden">
                  {reasoningLines.map((lineText: string, idx: number) => {
                    const isLineHighlighted = activeHighlight && (
                      lineText.toLowerCase().includes(activeHighlight.toLowerCase())
                    )
                    const lang = ((streamMode === 'dvr' || globalDVRTimestamp) ? dvrMatch?.file : file)?.endsWith('.py') ? 'python' : ((streamMode === 'dvr' || globalDVRTimestamp) ? dvrMatch?.file : file)?.endsWith('.cs') ? 'csharp' : ((streamMode === 'dvr' || globalDVRTimestamp) ? dvrMatch?.file : file)?.endsWith('.ts') || ((streamMode === 'dvr' || globalDVRTimestamp) ? dvrMatch?.file : file)?.endsWith('.tsx') ? 'typescript' : 'javascript'
                    
                    return (
                      <div 
                        key={idx}
                        onMouseEnter={() => handleLineHover(lineText)}
                        onClick={() => handleTokenClick(lineText)}
                        onMouseLeave={() => {
                            setLocalHighlight(null)
                            if (onHighlightChange) onHighlightChange(null)
                        }}
                        className={`transition-colors duration-150 px-1 -mx-1 rounded cursor-pointer ${isLineHighlighted ? 'bg-cyan-500/20 text-cyan-200' : 'hover:bg-slate-800/40'}`}
                      >
                        <pre className="!bg-transparent !m-0 !p-0 !overflow-visible">
                          <code 
                            className={`language-${lang}`}
                            dangerouslySetInnerHTML={{ 
                              __html: Prism.highlight(lineText, Prism.languages[lang] || Prism.languages.javascript, lang)
                            }}
                          />
                        </pre>
                      </div>
                    )
                  })}
                </div>
             </div>
          </div>
        )}
      </div>

      <div className="px-4 py-2 bg-slate-950 text-[10px] flex justify-between items-center border-t border-slate-800">
        <div className="flex flex-col gap-1 flex-grow">
            <div className="flex justify-between pr-4">
                <span className={currentConfidence < 0.5 ? 'text-red-400 font-bold' : 'text-slate-500'}>
                    Confidence: {Math.round(currentConfidence * 100)}%
                </span>
                <span className={`px-2 py-0.5 rounded text-[8px] font-black ${getStatusBg()}`}>
                    {currentActionLabel.toUpperCase()}
                </span>
            </div>
            {/* Tactical Confidence Bar */}
            <div className="h-1 bg-slate-800 rounded-full mr-4 overflow-hidden max-w-[150px]">
                <div 
                    className={`h-full transition-all duration-500 ${currentConfidence < 0.5 ? 'bg-red-500' : currentConfidence < 0.8 ? 'bg-amber-500' : 'bg-cyan-500'}`}
                    style={{ width: `${currentConfidence * 100}%` }}
                ></div>
            </div>
        </div>
        <div className="flex-shrink-0 text-slate-600 font-mono text-[8px]">
            {agentId}
        </div>
      </div>
    </div>
  )
}

export default HybridSector
