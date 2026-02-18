import { act, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'

vi.mock('./components/HybridSector', () => ({
  default: (props: any) => (
    <div data-testid={`tile-${props.metadata?.app_id || 'default'}-${props.agentId}`}>
      {props.label}
    </div>
  )
}))

vi.mock('./components/ThoughtStream', () => ({
  default: (props: any) => (
    <div data-testid="thoughts">
      {props.logs.map((l: any) => l.content).join('|')}
    </div>
  )
}))

class MockWebSocket {
  static instances: MockWebSocket[] = []
  onmessage: ((event: MessageEvent) => void) | null = null
  close() {}
  constructor(_: string) {
    MockWebSocket.instances.push(this)
  }
}

function jsonResponse(payload: any): Response {
  return {
    ok: true,
    status: 200,
    json: async () => payload,
  } as Response
}

describe('App app-scope behavior', () => {
  const openSpy = vi.spyOn(window, 'open').mockImplementation(() => null)

  beforeEach(() => {
    vi.useFakeTimers()
    vi.stubGlobal('WebSocket', MockWebSocket as any)
    MockWebSocket.instances = []
    localStorage.clear()
    openSpy.mockClear()
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('keeps per-app tab state isolated under polling + websocket ingestion', async () => {
    window.history.pushState({}, '', '/?app=app-a')
    localStorage.setItem('vigilance.app_view_mode', 'per_app_tabs')
    localStorage.setItem('vigilance.app_view_mode_chosen', 'true')

    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === 'string' ? input : input.toString()

      if (url.startsWith('/thought_history?app_id=app-a')) {
        return jsonResponse([{ app_id: 'app-a', agent_id: 'agent-a', content: 'alpha seed', time: Date.now(), type: 'thought_stream' }])
      }
      if (url.startsWith('/intent?app_id=app-a')) {
        return jsonResponse({
          points: [{
            id: 'entity-a',
            app_id: 'app-a',
            agent_id: 'agent-a',
            label: 'Alpha Tile',
            action: 'inspect',
            reasoning: 'alpha reasoning',
            timestamp: new Date().toISOString(),
            metadata: { app_id: 'app-a' }
          }],
          active_agents: [{ app_id: 'app-a', agent_id: 'agent-a', capabilities: ['logic'], last_seen: new Date().toISOString() }],
          mappings: {},
          conflicts: [],
          summary: '',
          updated_at: new Date().toISOString()
        })
      }
      if (url.startsWith('/highlight')) {
        return jsonResponse({ ok: true })
      }
      return jsonResponse({})
    })
    vi.stubGlobal('fetch', fetchMock as any)

    render(<App />)

    await act(async () => {
      vi.advanceTimersByTime(1200)
      await Promise.resolve()
    })
    expect(fetchMock).toHaveBeenCalledWith('/intent?app_id=app-a')

    const ws = MockWebSocket.instances[0]
    expect(ws).toBeDefined()

    await act(async () => {
      ws.onmessage?.({
        data: JSON.stringify({
          type: 'intent_point',
          app_id: 'app-b',
          agent_id: 'agent-b',
          id: 'entity-b',
          action: 'inspect',
          label: 'Beta Tile',
          reasoning: 'beta reasoning',
          metadata: { app_id: 'app-b' },
          time: Date.now()
        })
      } as MessageEvent)

      ws.onmessage?.({
        data: JSON.stringify({
          type: 'thought_stream',
          app_id: 'app-b',
          agent_id: 'agent-b',
          content: 'beta thought',
          time: Date.now()
        })
      } as MessageEvent)

      ws.onmessage?.({
        data: JSON.stringify({
          type: 'intent_point',
          app_id: 'app-a',
          agent_id: 'agent-a',
          id: 'entity-a-live',
          action: 'inspect',
          label: 'Alpha Tile',
          reasoning: 'alpha reasoning live',
          metadata: { app_id: 'app-a' },
          time: Date.now()
        })
      } as MessageEvent)

      ws.onmessage?.({
        data: JSON.stringify({
          type: 'thought_stream',
          app_id: 'app-a',
          agent_id: 'agent-a',
          content: 'alpha thought',
          time: Date.now()
        })
      } as MessageEvent)

      vi.advanceTimersByTime(250)
    })

    expect(screen.queryByText('Beta Tile')).not.toBeInTheDocument()
    expect(screen.getByTestId('thoughts').textContent).toContain('alpha thought')
    expect(screen.getByTestId('thoughts').textContent).not.toContain('beta thought')
  })

  it('does not reopen already-tracked app tabs from shared localStorage', async () => {
    window.history.pushState({}, '', '/')
    localStorage.setItem('vigilance.app_view_mode', 'per_app_tabs')
    localStorage.setItem('vigilance.app_view_mode_chosen', 'true')
    localStorage.setItem('vigilance.opened_app_tabs', JSON.stringify(['app-a', 'app-b']))

    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === 'string' ? input : input.toString()
      if (url.startsWith('/thought_history')) {
        return jsonResponse([])
      }
      if (url.startsWith('/intent')) {
        return jsonResponse({
          points: [
            { id: 'a', app_id: 'app-a', agent_id: 'agent-a', label: 'A', action: 'inspect', reasoning: 'a', timestamp: new Date().toISOString(), metadata: { app_id: 'app-a' } },
            { id: 'b', app_id: 'app-b', agent_id: 'agent-b', label: 'B', action: 'inspect', reasoning: 'b', timestamp: new Date().toISOString(), metadata: { app_id: 'app-b' } },
          ],
          active_agents: [],
          mappings: {},
          conflicts: [],
          summary: '',
          updated_at: new Date().toISOString()
        })
      }
      if (url.startsWith('/highlight')) {
        return jsonResponse({ ok: true })
      }
      return jsonResponse({})
    })
    vi.stubGlobal('fetch', fetchMock as any)

    render(<App />)

    await act(async () => {
      vi.advanceTimersByTime(1500)
    })

    expect(openSpy).not.toHaveBeenCalled()
  })

  it('keeps single-window scoped view isolated under websocket ingestion', async () => {
    window.history.pushState({}, '', '/?app=app-a')
    localStorage.setItem('vigilance.app_view_mode', 'single_window')
    localStorage.setItem('vigilance.app_view_mode_chosen', 'true')

    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === 'string' ? input : input.toString()
      if (url.startsWith('/thought_history?app_id=app-a')) {
        return jsonResponse([{ app_id: 'app-a', agent_id: 'agent-a', content: 'alpha seed', time: Date.now(), type: 'thought_stream' }])
      }
      if (url.startsWith('/intent?app_id=app-a')) {
        return jsonResponse({
          points: [{
            id: 'entity-a',
            app_id: 'app-a',
            agent_id: 'agent-a',
            label: 'Alpha Tile',
            action: 'inspect',
            reasoning: 'alpha reasoning',
            timestamp: new Date().toISOString(),
            metadata: { app_id: 'app-a' }
          }],
          active_agents: [{ app_id: 'app-a', agent_id: 'agent-a', capabilities: ['logic'], last_seen: new Date().toISOString() }],
          mappings: {},
          conflicts: [],
          summary: '',
          updated_at: new Date().toISOString()
        })
      }
      if (url.startsWith('/highlight')) {
        return jsonResponse({ ok: true })
      }
      return jsonResponse({})
    })
    vi.stubGlobal('fetch', fetchMock as any)

    render(<App />)

    await act(async () => {
      vi.advanceTimersByTime(1200)
      await Promise.resolve()
    })

    const ws = MockWebSocket.instances[0]
    expect(ws).toBeDefined()

    await act(async () => {
      ws.onmessage?.({
        data: JSON.stringify({
          type: 'intent_point',
          app_id: 'app-b',
          agent_id: 'agent-b',
          id: 'entity-b',
          action: 'inspect',
          label: 'Beta Tile',
          reasoning: 'beta reasoning',
          metadata: { app_id: 'app-b' },
          time: Date.now()
        })
      } as MessageEvent)

      ws.onmessage?.({
        data: JSON.stringify({
          type: 'thought_stream',
          app_id: 'app-b',
          agent_id: 'agent-b',
          content: 'beta thought',
          time: Date.now()
        })
      } as MessageEvent)

      ws.onmessage?.({
        data: JSON.stringify({
          type: 'thought_stream',
          app_id: 'app-a',
          agent_id: 'agent-a',
          content: 'alpha thought',
          time: Date.now()
        })
      } as MessageEvent)

      vi.advanceTimersByTime(250)
    })

    expect(screen.queryByText('Beta Tile')).not.toBeInTheDocument()
    expect(screen.getByTestId('thoughts').textContent).toContain('alpha thought')
    expect(screen.getByTestId('thoughts').textContent).not.toContain('beta thought')
  })
})
