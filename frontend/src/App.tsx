/**
 * Vigilance: Real-Time AI Intent Observability Hub
 * Copyright (C) 2026 B-A-M-N
 *
 * This software is dual-licensed under the GNU AGPLv3 and a
 * Commercial "Work-or-Pay" Maintenance Agreement.
 *
 * You may use this file under the terms of the GNU AGPLv3, provided
 * you meet all requirements (including source disclosure).
 *
 * For commercial use, or to keep your modifications private,
 * you must satisfy the requirements of the Commercial Path
 * as defined in the LICENSE file at the project root.
 */

import { useEffect, useMemo, useRef, useState } from 'react'
import HybridSector from './components/HybridSector'
import ThoughtStream from './components/ThoughtStream'

interface IntentPoint {
  id: string
  app_id?: string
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
  session_id?: string
  environment?: string
  metadata?: Record<string, any>
}

interface Conflict {
  app_id?: string
  entity_id: string
  agents: string[]
  actions: string[]
  severity: string
}

interface AgentInfo {
  app_id?: string
  agent_id: string
  capabilities: string[]
  last_seen: string
}

interface IntentState {
  points: IntentPoint[]
  active_agents: AgentInfo[]
  mappings: Record<string, string>
  conflicts: Conflict[]
  summary: string
  updated_at: string
}

type ThoughtLogType = 'wire_tap' | 'thought_stream' | 'human_override' | 'intent_point' | 'attention_stream' | 'system_warning'
type AppViewMode = 'single_window' | 'per_app_tabs'

type AgentTile = {
  scopeKey: string
  agentId: string
  appId: string
  point: IntentPoint
}

const APP_VIEW_MODE_STORAGE_KEY = 'vigilance.app_view_mode'
const APP_VIEW_CHOSEN_STORAGE_KEY = 'vigilance.app_view_mode_chosen'
const OPENED_APP_TABS_STORAGE_KEY = 'vigilance.opened_app_tabs'

function readString(input: unknown): string | null {
  if (typeof input !== 'string') {
    return null
  }
  const trimmed = input.trim()
  return trimmed.length > 0 ? trimmed : null
}

function normalizeAppId(input: string | null | undefined): string {
  return input && input.trim().length > 0 ? input.trim() : 'default'
}

function scopedAgentKey(appId: string, agentId: string): string {
  return `${normalizeAppId(appId)}::${agentId}`
}

function appLabel(appId: string): string {
  return appId.replace(/[_-]+/g, ' ').trim() || appId
}

function extractAppIdFromMetadata(metadata?: Record<string, any>): string | null {
  if (!metadata) {
    return null
  }

  const directKeys = ['app_id', 'appId', 'workspace_id', 'workspaceId', 'project_id', 'projectId', 'application', 'app', 'source_app']
  for (const key of directKeys) {
    const direct = readString(metadata[key])
    if (direct) {
      return direct
    }
  }

  const nestedCandidates = ['context', 'source', 'origin']
  for (const candidate of nestedCandidates) {
    const value = metadata[candidate]
    if (value && typeof value === 'object') {
      const nested = extractAppIdFromMetadata(value as Record<string, any>)
      if (nested) {
        return nested
      }
    }
  }

  return null
}

function deriveAppId(point?: IntentPoint): string {
  if (!point) {
    return 'default'
  }

  if (point.app_id && point.app_id.trim().length > 0) {
    return normalizeAppId(point.app_id)
  }

  const fromMetadata = extractAppIdFromMetadata(point.metadata)
  if (fromMetadata) {
    return normalizeAppId(fromMetadata)
  }

  const fromEnvironment = readString(point.environment)
  if (fromEnvironment) {
    return normalizeAppId(fromEnvironment)
  }

  const fromSession = readString(point.session_id)
  if (fromSession) {
    return normalizeAppId(fromSession)
  }

  const fromAgentType = readString(point.agent_type)
  if (fromAgentType) {
    return normalizeAppId(fromAgentType)
  }

  return 'default'
}

function getInitialAppViewMode(): AppViewMode {
  const stored = localStorage.getItem(APP_VIEW_MODE_STORAGE_KEY)
  if (stored === 'per_app_tabs') {
    return 'per_app_tabs'
  }
  return 'single_window'
}

function getInitialAppFilterFromURL(): string | null {
  const params = new URLSearchParams(window.location.search)
  const scopedApp = params.get('app')
  if (!scopedApp) {
    return null
  }
  const trimmed = scopedApp.trim()
  return trimmed.length > 0 ? trimmed : null
}

function replaceAppQuery(appId: string | null) {
  const url = new URL(window.location.href)
  if (appId) {
    url.searchParams.set('app', appId)
  } else {
    url.searchParams.delete('app')
  }
  window.history.replaceState({}, '', url.toString())
}

function buildAppScopedURL(appId: string): string {
  const url = new URL(window.location.href)
  url.searchParams.set('app', appId)
  return url.toString()
}

function readOpenedAppTabsFromStorage(): Set<string> {
  try {
    const raw = localStorage.getItem(OPENED_APP_TABS_STORAGE_KEY)
    if (!raw) {
      return new Set()
    }
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed)) {
      return new Set()
    }
    return new Set(parsed.map((v) => normalizeAppId(readString(v) || null)))
  } catch {
    return new Set()
  }
}

function writeOpenedAppTabsToStorage(apps: Set<string>) {
  localStorage.setItem(OPENED_APP_TABS_STORAGE_KEY, JSON.stringify(Array.from(apps)))
}

function App() {
  const [state, setState] = useState<IntentState>({ points: [], active_agents: [], mappings: {}, conflicts: [], summary: '', updated_at: '' })
  const [activityMap, setActivityMap] = useState<Record<string, number>>({})
  const [frames, setFrames] = useState<Record<string, { app_id?: string, agent_id: string, frame: string }>>({})
  const [thoughtLogs, setThoughtLogs] = useState<{ app_id?: string, agent_id: string, content: string, time: number, type: ThoughtLogType }[]>([])
  const [globalHighlight, setGlobalHighlight] = useState<string | null>(null)
  const [globalDVRTimestamp, setGlobalDVRTimestamp] = useState<number | null>(null)
  const [isBraked, setIsBraked] = useState(false)
  const [soloAgentScope, setSoloAgentScope] = useState<string | null>(null)

  const [appViewMode, setAppViewMode] = useState<AppViewMode>(getInitialAppViewMode)
  const [appViewModeChosen, setAppViewModeChosen] = useState<boolean>(() => localStorage.getItem(APP_VIEW_CHOSEN_STORAGE_KEY) === 'true')
  const [showAppModePrompt, setShowAppModePrompt] = useState(false)
  const [activeAppFilter, setActiveAppFilter] = useState<string | null>(getInitialAppFilterFromURL)

  const lastUpdateRef = useRef<number>(0)
  const activeAppFilterRef = useRef<string | null>(activeAppFilter)
  const appViewModeRef = useRef<AppViewMode>(appViewMode)

  useEffect(() => {
    const onPop = () => {
      setActiveAppFilter(getInitialAppFilterFromURL())
    }
    window.addEventListener('popstate', onPop)
    return () => window.removeEventListener('popstate', onPop)
  }, [])

  useEffect(() => {
    activeAppFilterRef.current = activeAppFilter
    appViewModeRef.current = appViewMode
    lastUpdateRef.current = 0
    if (activeAppFilter) {
      const openedTabs = readOpenedAppTabsFromStorage()
      openedTabs.add(normalizeAppId(activeAppFilter))
      writeOpenedAppTabsToStorage(openedTabs)
    }
  }, [activeAppFilter, appViewMode])

  const shouldAcceptEvent = (eventAppId: string, eventType?: string) => {
    if (eventType === 'emergency_brake') {
      return true
    }
    const activeScope = activeAppFilterRef.current
    if (!activeScope) {
      return true
    }
    return normalizeAppId(activeScope) === normalizeAppId(eventAppId)
  }

  const maybeOpenPerAppTab = (appId: string) => {
    const normalized = normalizeAppId(appId)
    const openedTabs = readOpenedAppTabsFromStorage()
    if (openedTabs.has(normalized)) {
      return
    }

    openedTabs.add(normalized)
    writeOpenedAppTabsToStorage(openedTabs)

    const popup = window.open(buildAppScopedURL(normalized), '_blank', 'noopener')
    if (!popup) {
      const revertedTabs = readOpenedAppTabsFromStorage()
      revertedTabs.delete(normalized)
      writeOpenedAppTabsToStorage(revertedTabs)

      setThoughtLogs(prev => {
        const next = [...prev, {
          app_id: normalized,
          agent_id: 'system',
          content: `Popup blocked while opening app tab: ${normalized}`,
          time: Date.now(),
          type: 'system_warning' as ThoughtLogType
        }]
        return next.slice(-100)
      })
    }
  }

  // Initial Sync: Fetch thought history
  useEffect(() => {
    const fetchHistory = async () => {
      try {
        const scopedAppID = activeAppFilterRef.current
        const thoughtURL = scopedAppID ? `/thought_history?app_id=${encodeURIComponent(scopedAppID)}` : '/thought_history'
        const res = await fetch(thoughtURL)
        const data = await res.json()
        setThoughtLogs(data)
      } catch (err) {
        console.error('Failed to fetch initial history:', err)
      }
    }
    fetchHistory()
  }, [activeAppFilter, appViewMode])

  // Remote Sync-Link: Relay highlight events to the backend/engine
  useEffect(() => {
    if (globalHighlight) {
      fetch('/highlight', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ target_id: globalHighlight, active: true })
      }).catch(() => {})
    } else {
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
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const ws = new WebSocket(`${protocol}//${window.location.host}/ws`)

    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data)
        const eventAppId = normalizeAppId(readString(data.app_id) || extractAppIdFromMetadata(data.metadata) || null)
        const aid = data.agent_id || 'system'
        const eventScope = scopedAgentKey(eventAppId, aid)

        setTimeout(() => {
          if (!shouldAcceptEvent(eventAppId, data.type)) {
            return
          }

          if (data.agent_id && data.frame) {
            setFrames(prev => ({ ...prev, [eventScope]: { ...data, app_id: eventAppId } }))
          }

          if (data.type === 'emergency_brake') {
            setIsBraked(data.engaged)
          }

          if (data.type === 'agent_registered' || data.type === 'capability_upgraded') {
            setState(prev => {
              const existingIdx = prev.active_agents.findIndex(a => scopedAgentKey(normalizeAppId(a.app_id || null), a.agent_id) === eventScope)
              if (existingIdx !== -1) {
                const agents = [...prev.active_agents]
                const agent = agents[existingIdx]
                if (data.capability && !agent.capabilities.includes(data.capability)) {
                  agents[existingIdx] = {
                    ...agent,
                    app_id: eventAppId,
                    capabilities: [...agent.capabilities, data.capability],
                    last_seen: new Date().toISOString()
                  }
                  return { ...prev, active_agents: agents }
                }
                return prev
              }

              const newAgent: AgentInfo = {
                app_id: eventAppId,
                agent_id: data.agent_id,
                capabilities: data.capability ? [data.capability] : [],
                last_seen: new Date().toISOString()
              }
              return {
                ...prev,
                active_agents: [...prev.active_agents, newAgent]
              }
            })
          }

          if (data.type === 'agent_case_collision_warning') {
            setThoughtLogs(prev => {
              const next = [...prev, {
                app_id: eventAppId,
                agent_id: 'system',
                content: `Case-sensitive split detected: ${data.existing_agent_id} vs ${data.agent_id}`,
                time: data.time || Date.now(),
                type: 'system_warning' as ThoughtLogType
              }]
              return next.slice(-100)
            })
          }

          if (data.type === 'wire_tap' || data.type === 'thought_stream' || data.type === 'human_override' || data.type === 'intent_point' || data.type === 'attention_stream') {
            setActivityMap(prev => ({
              ...prev,
              [eventScope]: Math.min((prev[eventScope] || 0) + 1, 50)
            }))

            if (data.type === 'attention_stream') {
              setState(prev => {
                const points = [...prev.points]
                const agentPoints = points.filter(p => scopedAgentKey(deriveAppId(p), p.agent_id) === eventScope)
                if (agentPoints.length > 0) {
                  const latest = agentPoints.sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime())[0]
                  const idx = points.indexOf(latest)
                  points[idx] = {
                    ...latest,
                    metadata: {
                      ...(latest.metadata || {}),
                      ...(data.metadata || {}),
                      gaze: data.x !== -1 ? { x: data.x, y: data.y, label: data.label } : latest.metadata?.gaze
                    }
                  }
                }
                return { ...prev, points }
              })
            }

            if (data.type === 'intent_point') {
              setState(prev => {
                const newPoint: IntentPoint = {
                  id: data.id,
                  app_id: eventAppId,
                  agent_id: data.agent_id,
                  label: data.label,
                  action: data.action,
                  reasoning: data.reasoning,
                  confidence: data.confidence,
                  file: data.file,
                  line: data.line,
                  session_id: data.session_id,
                  environment: data.environment,
                  metadata: data.metadata,
                  timestamp: new Date(data.time).toISOString()
                }
                const filtered = prev.points.filter(p => !(scopedAgentKey(deriveAppId(p), p.agent_id) === eventScope && p.id === data.id))

                let agents = prev.active_agents
                if (!agents.find(a => scopedAgentKey(normalizeAppId(a.app_id || null), a.agent_id) === eventScope)) {
                  agents = [...agents, {
                    app_id: eventAppId,
                    agent_id: data.agent_id,
                    capabilities: ['logic'],
                    last_seen: new Date().toISOString()
                  }]
                }

                return {
                  ...prev,
                  points: [...filtered, newPoint],
                  active_agents: agents
                }
              })
            }

            setThoughtLogs(prev => {
              const next = [...prev, {
                app_id: eventAppId,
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

    const fetchState = async () => {
      try {
        const scopedAppID = activeAppFilterRef.current
        const intentURL = scopedAppID ? `/intent?app_id=${encodeURIComponent(scopedAppID)}` : '/intent'
        const res = await fetch(intentURL)
        const data = await res.json()

        const updateTs = new Date(data.updated_at).getTime()
        if (updateTs < lastUpdateRef.current) {
          return
        }
        lastUpdateRef.current = updateTs

        setTimeout(() => {
          setState(data)

          setActivityMap(prev => {
            const next = { ...prev }
            data.points.forEach((p: IntentPoint) => {
              const scope = scopedAgentKey(deriveAppId(p), p.agent_id)
              next[scope] = (next[scope] || 0) + 1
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

  const agentTiles = useMemo<AgentTile[]>(() => {
    const scopedAgents = new Map<string, { appId: string, agentId: string }>()
    state.active_agents.forEach(agent => {
      const appId = normalizeAppId(agent.app_id || null)
      scopedAgents.set(scopedAgentKey(appId, agent.agent_id), { appId, agentId: agent.agent_id })
    })
    state.points.forEach(point => {
      const appId = deriveAppId(point)
      scopedAgents.set(scopedAgentKey(appId, point.agent_id), { appId, agentId: point.agent_id })
    })

    return Array.from(scopedAgents.entries()).map(([scopeKey, scoped]) => {
      const agentPoints = state.points.filter(p => scopedAgentKey(deriveAppId(p), p.agent_id) === scopeKey)
      const latestPoint = agentPoints.sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime())[0]
      const appId = scoped.appId

      return {
        scopeKey,
        agentId: scoped.agentId,
        appId,
        point: latestPoint || {
          id: 'idle',
          app_id: appId,
          agent_id: scoped.agentId,
          label: 'Awaiting Intent...',
          action: 'idle',
          reasoning: '// Agent has registered but not yet broadcasted intent.',
          timestamp: new Date().toISOString(),
          confidence: 1.0,
          metadata: { app_id: appId }
        }
      }
    }).sort((a, b) => {
      const actA = activityMap[a.scopeKey] || 0
      const actB = activityMap[b.scopeKey] || 0
      return actB - actA
    })
  }, [state.points, state.active_agents, activityMap])

  const appIds = useMemo(() => {
    return Array.from(new Set(agentTiles.map(t => t.appId))).filter(Boolean)
  }, [agentTiles])

  useEffect(() => {
    if (appViewMode === 'per_app_tabs' && !activeAppFilter && appIds.length > 0) {
      const firstApp = appIds[0]
      setActiveAppFilter(firstApp)
      replaceAppQuery(firstApp)
    }
  }, [appViewMode, activeAppFilter, appIds])

  useEffect(() => {
    if (appIds.length > 1 && !appViewModeChosen) {
      setShowAppModePrompt(true)
    }
  }, [appIds, appViewModeChosen])

  useEffect(() => {
    if (!appViewModeChosen || appViewMode !== 'per_app_tabs') {
      return
    }
    if (appIds.length === 0) {
      return
    }

    const currentApp = activeAppFilter && appIds.includes(activeAppFilter) ? activeAppFilter : appIds[0]
    if (currentApp) {
      const openedTabs = readOpenedAppTabsFromStorage()
      openedTabs.add(normalizeAppId(currentApp))
      writeOpenedAppTabsToStorage(openedTabs)
    }

    for (const appId of appIds) {
      if (appId === currentApp) {
        continue
      }
      maybeOpenPerAppTab(appId)
    }
  }, [appViewMode, appViewModeChosen, appIds, activeAppFilter])

  const setModeAndPersist = (mode: AppViewMode) => {
    setAppViewMode(mode)
    setAppViewModeChosen(true)
    localStorage.setItem(APP_VIEW_MODE_STORAGE_KEY, mode)
    localStorage.setItem(APP_VIEW_CHOSEN_STORAGE_KEY, 'true')
  }

  const chooseSingleWindow = () => {
    setModeAndPersist('single_window')
    setShowAppModePrompt(false)
    setActiveAppFilter(null)
    localStorage.removeItem(OPENED_APP_TABS_STORAGE_KEY)
    replaceAppQuery(null)
  }

  const choosePerAppTabs = () => {
    setModeAndPersist('per_app_tabs')
    setShowAppModePrompt(false)

    if (appIds.length === 0) {
      return
    }

    const currentApp = activeAppFilter && appIds.includes(activeAppFilter) ? activeAppFilter : appIds[0]
    setActiveAppFilter(currentApp)
    const openedTabs = readOpenedAppTabsFromStorage()
    openedTabs.add(normalizeAppId(currentApp))
    writeOpenedAppTabsToStorage(openedTabs)
    replaceAppQuery(currentApp)

    for (const appId of appIds) {
      if (appId === currentApp) {
        continue
      }
      maybeOpenPerAppTab(appId)
    }
  }

  const resetLayoutChoice = () => {
    setAppViewMode('single_window')
    setAppViewModeChosen(false)
    setShowAppModePrompt(false)
    setActiveAppFilter(null)
    setSoloAgentScope(null)
    localStorage.removeItem(APP_VIEW_MODE_STORAGE_KEY)
    localStorage.removeItem(APP_VIEW_CHOSEN_STORAGE_KEY)
    localStorage.removeItem(OPENED_APP_TABS_STORAGE_KEY)
    replaceAppQuery(null)
  }

  const visibleTiles = useMemo(() => {
    let scoped = agentTiles

    if (appViewMode === 'per_app_tabs' && activeAppFilter) {
      scoped = scoped.filter(tile => tile.appId === activeAppFilter)
    } else if (appViewMode === 'single_window' && activeAppFilter) {
      scoped = scoped.filter(tile => tile.appId === activeAppFilter)
    }

    if (soloAgentScope) {
      scoped = scoped.filter(tile => tile.scopeKey === soloAgentScope)
    }

    return scoped
  }, [agentTiles, appViewMode, activeAppFilter, soloAgentScope])

  const visibleThoughtLogs = useMemo(() => {
    if (activeAppFilter) {
      const scopedApp = normalizeAppId(activeAppFilter)
      return thoughtLogs.filter(log => normalizeAppId(log.app_id || null) === scopedApp)
    }
    return thoughtLogs
  }, [thoughtLogs, activeAppFilter])

  const gridClass = useMemo(() => {
    const count = visibleTiles.length
    if (count <= 1) return 'grid-cols-1'
    if (count <= 4) return 'grid-cols-1 md:grid-cols-2'
    if (count <= 9) return 'grid-cols-1 md:grid-cols-2 xl:grid-cols-3'
    if (count <= 16) return 'grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 2xl:grid-cols-4'
    return 'grid-cols-1 sm:grid-cols-2 md:grid-cols-3 xl:grid-cols-4 2xl:grid-cols-5'
  }, [visibleTiles.length])

  const getGridSpan = (scope: string) => {
    const activity = activityMap[scope] || 0
    if (activity > 10 && appViewMode === 'single_window' && !activeAppFilter) return 'md:col-span-2'
    return ''
  }

  const isStale = (timestamp: string) => {
    const diff = Date.now() - new Date(timestamp).getTime()
    return diff > 15000
  }

  return (
    <div className={`vigilance-atmosphere min-h-screen transition-colors duration-500 p-8 font-sans ${isBraked ? 'bg-red-950/20' : 'bg-slate-950/55'} text-slate-100`}>
      {showAppModePrompt && appIds.length > 1 && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4">
          <div className="w-full max-w-2xl rounded-xl border border-cyan-900/60 bg-slate-900 p-6 shadow-[0_0_40px_rgba(6,182,212,0.2)]">
            <h2 className="text-xl font-black text-cyan-300 tracking-tight">Multiple Applications Detected</h2>
            <p className="mt-2 text-sm text-slate-300 leading-relaxed">
              Vigilance detected multiple application scopes at the same time. Choose whether to keep one tiled dashboard,
              or open one dashboard tab per application.
            </p>
            <div className="mt-3 text-xs font-mono text-slate-400">Detected: {appIds.map(appLabel).join(' | ')}</div>
            <div className="mt-6 flex flex-wrap gap-3">
              <button
                onClick={chooseSingleWindow}
                className="px-4 py-2 rounded bg-cyan-600 text-slate-950 font-black text-xs uppercase tracking-wider hover:bg-cyan-500 transition"
              >
                Keep Single Window (Recommended)
              </button>
              <button
                onClick={choosePerAppTabs}
                className="px-4 py-2 rounded border border-cyan-700 text-cyan-200 font-black text-xs uppercase tracking-wider hover:bg-cyan-950/40 transition"
              >
                Open Per-App Tabs
              </button>
            </div>
          </div>
        </div>
      )}

      <header className="mb-8 flex flex-wrap gap-4 justify-between items-center border-b border-slate-800 pb-4">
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
          <div className="mt-2 flex flex-wrap gap-2 text-[10px] font-mono uppercase tracking-wider">
            <span className="px-2 py-1 rounded bg-slate-800 text-slate-300">View: {appViewMode === 'single_window' ? 'Single Window' : 'Per-App Tabs'}</span>
            <span className="px-2 py-1 rounded bg-slate-800 text-slate-300">Apps: {appIds.length}</span>
            {activeAppFilter && <span className="px-2 py-1 rounded bg-cyan-900/40 text-cyan-200">Scope: {appLabel(activeAppFilter)}</span>}
          </div>
        </div>

        <div className="text-right flex flex-wrap items-center gap-3">
          {appIds.length > 1 && (
            <select
              value={activeAppFilter || '__all__'}
              onChange={(e) => {
                const next = e.target.value === '__all__' ? null : e.target.value
                setActiveAppFilter(next)
                replaceAppQuery(next)
              }}
              className="bg-slate-800 border border-slate-700 text-xs font-mono px-2 py-2 rounded text-slate-200"
              title="Application Scope"
            >
              <option value="__all__">All Applications</option>
              {appIds.map(appId => (
                <option key={appId} value={appId}>{appLabel(appId)}</option>
              ))}
            </select>
          )}

          <button
            onClick={toggleBrake}
            className={`px-4 py-2 rounded font-black text-xs uppercase tracking-tighter transition-all duration-300 transform hover:scale-105 ${isBraked ? 'bg-red-600 text-white shadow-[0_0_15px_rgba(220,38,38,0.4)]' : 'bg-slate-800 text-red-500 border border-red-900/50 hover:bg-red-950/20'}`}
          >
            {isBraked ? 'Disengage Brake' : 'Emergency Brake'}
          </button>

          <button
            onClick={resetLayoutChoice}
            className="px-3 py-2 rounded font-black text-[10px] uppercase tracking-widest bg-slate-800 border border-slate-700 text-slate-300 hover:bg-slate-700"
            title="Clear app layout preference"
          >
            Reset Layout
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
                  <p className="text-xs font-mono text-slate-400 opacity-80">
                    App: {appLabel(normalizeAppId(c.app_id || null))} | Agents: {c.agents.join(' + ')} | Actions: {c.actions.join(' vs ')}
                  </p>
                </div>
              </div>
              <span className={`text-[10px] font-black font-mono px-2 py-0.5 rounded uppercase ${c.severity === 'high' ? 'bg-red-500 text-white' : 'bg-amber-500 text-black'}`}>
                {c.severity}_severity
              </span>
            </div>
          ))}
        </section>
      )}

      <main className="flex flex-col lg:flex-row gap-6 h-[calc(100vh-220px)]">
        <div className={`flex-grow overflow-y-auto custom-scrollbar pr-2 grid ${gridClass} gap-4 auto-rows-[minmax(320px,1fr)]`}>
          {visibleTiles.length > 0 ? (
            visibleTiles.map(({ scopeKey, agentId, appId, point: p }) => (
              <div key={`${appId}:${agentId}`} className={`min-h-[320px] transition-all duration-700 ease-in-out ${soloAgentScope ? 'md:col-span-full h-[600px]' : getGridSpan(scopeKey)}`}>
                <HybridSector
                  label={p.label}
                  appId={appId}
                  agentId={p.agent_id}
                  action={p.action}
                  confidence={p.confidence}
                  reasoning={p.reasoning}
                  file={p.file}
                  line={p.line}
                  stale={isStale(p.timestamp)}
                  parentId={p.parent_id}
                  metadata={{ ...(p.metadata || {}), app_id: appId }}
                  globalHighlight={globalHighlight}
                  onHighlightChange={setGlobalHighlight}
                  globalDVRTimestamp={globalDVRTimestamp}
                  onDVRChange={setGlobalDVRTimestamp}
                  isSolo={soloAgentScope === scopeKey}
                  onSoloToggle={() => setSoloAgentScope(soloAgentScope === scopeKey ? null : scopeKey)}
                  frame={
                    frames[scopeKey]?.frame ||
                    (p.agent_type === 'Unity'
                      ? frames[scopedAgentKey(appId, 'unity_vision_broadcaster')]?.frame
                      : p.agent_type === 'Blender'
                        ? frames[scopedAgentKey(appId, 'blender_vision_broadcaster')]?.frame
                        : undefined)
                  }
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

        <div className="w-full lg:w-80 flex-shrink-0 flex flex-col gap-4">
          <ThoughtStream
            logs={visibleThoughtLogs}
            activeHighlight={globalHighlight}
            onHighlightChange={setGlobalHighlight}
            activeTimestamp={globalDVRTimestamp}
            activeAppId={activeAppFilter}
            enforceAppScope={appViewMode === 'per_app_tabs'}
          />
        </div>
      </main>

      <footer className="mt-12 pt-4 border-t border-slate-800 flex justify-between items-center text-[10px] font-mono text-slate-600 uppercase tracking-widest">
        <div>System_Core: v1.0.0-HYBRID</div>
        <div>Visible_Agents: {visibleTiles.length}</div>
        <div>Last_Handshake: {state.updated_at ? new Date(state.updated_at).toISOString() : 'N/A'}</div>
      </footer>
    </div>
  )
}

export default App
