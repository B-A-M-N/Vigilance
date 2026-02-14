import React, { useState } from 'react'

interface HybridSectorProps {
  label: string
  action?: string
  confidence?: number
  reasoning?: string
  file?: string
  line?: number
  stale?: boolean
  parentId?: string
  frame?: string // Base64 encoded JPEG
}

const HybridSector: React.FC<HybridSectorProps> = ({ label, action, confidence, reasoning, file, line, stale, parentId, frame }) => {
  const [focusMode, setFocusMode] = useState<'split' | 'visual' | 'logic'>('split')
  const [isHovered, setIsHovered] = useState(false)

  const getActionColor = () => {
    if (confidence !== undefined && confidence < 0.5) return 'border-red-500 text-red-500'
    if (action === 'conflict') return 'border-red-600 text-red-600'
    
    switch (action) {
      case 'modify': 
      case 'generate': return 'border-amber-500 text-amber-500'
      case 'read':
      case 'inspect': return 'border-cyan-500 text-cyan-500'
      case 'move': return 'border-indigo-500 text-indigo-500'
      default: return 'border-slate-500 text-slate-500'
    }
  }

  const getStatusBg = () => {
    if (confidence !== undefined && confidence < 0.5) return 'bg-red-500/20 text-red-400'
    if (action === 'conflict') return 'bg-red-600/20 text-red-400'
    
    switch (action) {
      case 'modify': 
      case 'generate': return 'bg-amber-500/20 text-amber-400'
      case 'read':
      case 'inspect': return 'bg-cyan-500/20 text-cyan-400'
      case 'move': return 'bg-indigo-500/20 text-indigo-400'
      default: return 'bg-slate-700/50 text-slate-400'
    }
  }

  return (
    <div 
      className={`flex flex-col border-2 rounded-lg bg-slate-900 overflow-hidden h-96 transition-all duration-300 ${getActionColor().split(' ')[0]} ${stale ? 'opacity-70 grayscale-[0.5]' : ''} ${isHovered ? 'shadow-[0_0_15px_rgba(34,211,238,0.2)]' : 'shadow-lg'}`}
      onMouseEnter={() => setIsHovered(true)}
      onMouseLeave={() => setIsHovered(false)}
    >
      <div className="flex justify-between items-center px-4 py-2 bg-slate-800 border-b border-slate-700">
        <div className="flex items-center gap-2">
           <div className={`w-2 h-2 rounded-full animate-pulse ${stale ? 'bg-slate-500' : getActionColor().split(' ')[1].replace('text-', 'bg-')}`}></div>
           <h3 className="text-sm font-bold uppercase tracking-wider text-slate-200">{label}</h3>
           {stale && <span className="text-[9px] bg-slate-700 text-slate-400 px-1 rounded border border-slate-600 animate-pulse">STALE_DATA</span>}
        </div>
        <div className="flex gap-2">
          <button onClick={() => setFocusMode('visual')} className={`text-[10px] px-2 py-0.5 rounded transition-colors ${focusMode === 'visual' ? 'bg-slate-600 text-white' : 'bg-slate-700 text-slate-400 hover:bg-slate-650'}`}>Visual</button>
          <button onClick={() => setFocusMode('split')} className={`text-[10px] px-2 py-0.5 rounded transition-colors ${focusMode === 'split' ? 'bg-slate-600 text-white' : 'bg-slate-700 text-slate-400 hover:bg-slate-650'}`}>Split</button>
          <button onClick={() => setFocusMode('logic')} className={`text-[10px] px-2 py-0.5 rounded transition-colors ${focusMode === 'logic' ? 'bg-slate-600 text-white' : 'bg-slate-700 text-slate-400 hover:bg-slate-650'}`}>Logic</button>
        </div>
      </div>

      <div className="flex-grow flex min-h-0 relative">
        {stale && (
            <div className="absolute inset-0 z-20 backdrop-blur-[1px] pointer-events-none flex items-center justify-center">
                <div className="bg-black/40 px-3 py-1 text-[10px] font-mono text-slate-300 border border-slate-700">RECONNECTING_TO_SHIM...</div>
            </div>
        )}
        {/* Visual Pane */}
        {(focusMode === 'split' || focusMode === 'visual') && (
          <div className={`relative bg-slate-950 flex flex-col transition-all duration-500 ${focusMode === 'split' ? 'w-1/2 border-r border-slate-800' : 'w-full'}`}>
            <div className="absolute top-2 left-2 px-2 py-1 bg-black/50 text-[10px] uppercase font-bold text-slate-400 z-10">Visual Context</div>
            
            {frame ? (
                <div className="flex-grow relative overflow-hidden">
                    <img src={`data:image/jpeg;base64,${frame}`} className="w-full h-full object-cover opacity-80" alt="Agent Vision" />
                    <div className="absolute inset-0 bg-gradient-to-t from-slate-950/40 to-transparent"></div>
                </div>
            ) : (
                <div className={`flex-grow flex items-center justify-center transition-opacity duration-300 ${isHovered ? 'opacity-60' : 'opacity-20'}`}>
                    <svg className={`w-16 h-16 transition-transform duration-500 ${isHovered ? 'scale-110 text-cyan-400' : 'scale-100 text-slate-600'}`} fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1} d="M15 10l4.553-2.276A1 1 0 0121 8.618v6.764a1 1 0 01-1.447.894L15 14M5 18h8a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v8a2 2 0 002 2z" />
                    </svg>
                </div>
            )}

            {isHovered && file && (
                <div className="absolute bottom-4 left-0 right-0 text-center animate-bounce">
                    <span className="bg-cyan-500 text-black text-[9px] px-2 py-0.5 font-bold rounded-full uppercase tracking-tighter">Sync_Link: {file.split('/').pop()}</span>
                </div>
            )}
          </div>
        )}

        {/* Logic Pane */}
        {(focusMode === 'split' || focusMode === 'logic') && (
          <div className={`relative bg-slate-900 flex flex-col transition-all duration-500 ${focusMode === 'split' ? 'w-1/2' : 'w-full'}`}>
             <div className="absolute top-2 left-2 px-2 py-1 bg-black/50 text-[10px] uppercase font-bold text-slate-400 z-10">Logic Context</div>
             <div className={`flex-grow p-4 pt-10 font-mono text-xs overflow-auto transition-colors duration-300 ${isHovered ? 'bg-slate-800/50 text-slate-100' : 'text-slate-400'}`}>
                {parentId && (
                    <div className="text-slate-500 mb-2 flex items-center gap-1 opacity-60">
                        <svg className="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M3 10h10a8 8 0 018 8v2M3 10l6 6m-6-6l6-6" />
                        </svg>
                        <span>PARENT_CONTEXT: {parentId}</span>
                    </div>
                )}
                {file && <div className={`mb-2 transition-colors ${isHovered ? 'text-cyan-400 font-bold' : 'text-cyan-600'}`}>// File: {file}:{line}</div>}
                <div className="whitespace-pre-wrap leading-relaxed italic opacity-80">
                  {reasoning || "// Awaiting reasoning..."}
                </div>
             </div>
          </div>
        )}
      </div>

      <div className="px-4 py-2 bg-slate-950 text-[10px] flex justify-between border-t border-slate-800">
        <span className={confidence !== undefined && confidence < 0.5 ? 'text-red-400 font-bold' : 'text-slate-500'}>
            Confidence: {Math.round((confidence || 0) * 100)}%
        </span>
        <span className={`px-2 py-0.5 rounded font-bold ${getStatusBg()}`}>
            {action?.toUpperCase() || "IDLE"}
        </span>
      </div>
    </div>
  )
}

export default HybridSector
