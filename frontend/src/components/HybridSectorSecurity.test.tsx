import { render, screen } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import HybridSector from './HybridSector'

describe('HybridSector Security', () => {
  it('escapes XSS vectors in reasoning text', () => {
    const maliciousInput = '<img src=x onerror=alert(1) />'
    render(<HybridSector label="Attack" agentId="attack" reasoning={maliciousInput} />)
    
    // React should escape this, so we look for the text content, not the executed HTML
    expect(screen.getByText(maliciousInput)).toBeInTheDocument()
    
    // Verify it's not rendered as HTML
    const container = screen.getByText(maliciousInput)
    expect(container.innerHTML).not.toContain('<img')
  })

  it('escapes XSS vectors in labels', () => {
    const maliciousLabel = '<script>alert("XSS")</script>'
    render(<HybridSector label={maliciousLabel} agentId="xss" />)
    expect(screen.getByText(maliciousLabel)).toBeInTheDocument()
  })
})
