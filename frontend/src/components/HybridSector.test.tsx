import { render, screen, fireEvent } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import HybridSector from './HybridSector'

describe('HybridSector', () => {
  it('renders both panes when initialized in split mode', () => {
    render(<HybridSector label="Test Agent" agentId="test-agent" />)
    expect(screen.getByText('Visual Context')).toBeInTheDocument()
    expect(screen.getByText('Logic Context')).toBeInTheDocument()
  })

  it('can focus on visual pane only', () => {
    render(<HybridSector label="Test Agent" agentId="test-agent" />)
    const visualBtn = screen.getByText('Visual')
    fireEvent.click(visualBtn)
    expect(screen.getByText('Visual Context')).toBeInTheDocument()
    expect(screen.queryByText('Logic Context')).not.toBeInTheDocument()
  })

  it('can focus on logic pane only', () => {
    render(<HybridSector label="Test Agent" agentId="test-agent" />)
    const logicBtn = screen.getByText('Logic')
    fireEvent.click(logicBtn)
    expect(screen.getByText('Logic Context')).toBeInTheDocument()
    expect(screen.queryByText('Visual Context')).not.toBeInTheDocument()
  })

  it('applies amber color for modify action', () => {
    const { container } = render(<HybridSector label="Test" agentId="test" action="modify" />)
    expect(container.firstChild).toHaveClass('border-amber-500')
  })

  it('applies red color for low confidence', () => {
    const { container } = render(<HybridSector label="Test" agentId="test" confidence={0.4} />)
    expect(container.firstChild).toHaveClass('border-red-500')
  })

  it('applies cyan color for inspect action', () => {
    const { container } = render(<HybridSector label="Test" agentId="test" action="inspect" />)
    expect(container.firstChild).toHaveClass('border-cyan-500')
  })

  it('renders stale data indicator when stale is true', () => {
    render(<HybridSector label="Test" agentId="test" stale={true} />)
    expect(screen.getByText('SIGNAL_LOST')).toBeInTheDocument()
    expect(screen.getByText('Connection_Interrupted')).toBeInTheDocument()
    expect(screen.getByText('Retrying_Handshake...')).toBeInTheDocument()
  })

  it('handles missing file and line metadata gracefully', () => {
    render(<HybridSector label="No Metadata" agentId="no-metadata" />)
    expect(screen.getByText('No Metadata')).toBeInTheDocument()
    expect(screen.queryByText('// File:')).not.toBeInTheDocument()
  })

  it('uses app-scoped live stream URL when appId is provided', () => {
    render(<HybridSector label="Scoped Stream" appId="app-alpha" agentId="agent-7" />)
    const stream = screen.getByAltText('Live Agent Stream') as HTMLImageElement
    expect(stream.src).toContain('/stream/agent-7?app_id=app-alpha')
  })
})
