import { useEffect, useState } from 'react'

interface IntentPoint {
  id: string
  label: string
  action: string
  timestamp: string
  reasoning: string
}

interface IntentState {
  points: IntentPoint[]
  summary: string
}

function App() {
  const [state, setState] = useState<IntentState>({ points: [], summary: '' })

  useEffect(() => {
    // Poll /intent for now, or use SSE if the server supports it properly
    const fetchState = async () => {
      try {
        const res = await fetch('/intent')
        const data = await res.json()
        setState(data)
      } catch (err) {
        console.error('Failed to fetch intent state:', err)
      }
    }

    const interval = setInterval(fetchState, 1000)
    return () => clearInterval(interval)
  }, [])

  return (
    <div className="min-h-screen bg-slate-900 text-slate-100 p-8">
      <header className="mb-8 flex justify-between items-center border-b border-slate-800 pb-4">
        <div>
          <h1 className="text-3xl font-bold text-cyan-400">Vigilance HUD</h1>
          <p className="text-slate-400">{state.summary || 'Cognitive Middleware Hub - Multi-Agent Vision'}</p>
        </div>
        <div className="text-right">
          <span className="text-xs font-mono text-slate-500 uppercase tracking-widest">System Online</span>
        </div>
      </header>
      
      <main className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {state.points.length > 0 ? (
          state.points.map((p) => (
            <div key={`${p.id}-${p.timestamp}`} className="border border-slate-700 bg-slate-800 rounded-lg p-6 hover:border-cyan-500/50 transition-colors shadow-lg">
              <div className="flex justify-between items-start mb-4">
                <h3 className="text-lg font-bold text-slate-200">{p.label}</h3>
                <span className={`px-2 py-0.5 rounded text-xs font-bold uppercase ${
                  p.action === 'modify' ? 'bg-amber-500/20 text-amber-400' : 'bg-cyan-500/20 text-cyan-400'
                }`}>
                  {p.action}
                </span>
              </div>
              <p className="text-sm text-slate-400 mb-4 font-mono leading-relaxed h-20 overflow-hidden line-clamp-4">
                {p.reasoning}
              </p>
              <div className="flex justify-between items-center text-xs text-slate-500 border-t border-slate-700 pt-3">
                <span>{new Date(p.timestamp).toLocaleTimeString()}</span>
                <span className="font-mono">{p.id.substring(0, 8)}</span>
              </div>
            </div>
          ))
        ) : (
          <div className="col-span-full border border-dashed border-slate-700 rounded-lg p-12 flex flex-col items-center justify-center opacity-50">
            <div className="w-12 h-12 border-2 border-slate-600 border-t-cyan-500 rounded-full animate-spin mb-4"></div>
            <p className="text-slate-500">Scanning for active AI intents...</p>
          </div>
        )}
      </main>
    </div>
  )
}

export default App
