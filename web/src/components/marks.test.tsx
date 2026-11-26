import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { LiveMark, Mark } from './Mark'
import { Panel } from './Panel'
import { Seal } from './Seal'
import { SectionSeal } from './SectionSeal'
import { SeverityTag, Tag } from './Tag'

describe('SeverityTag', () => {
  it('draws critical as a filled danger tag with the word as sent', () => {
    render(<SeverityTag severity="critical" />)
    const tag = screen.getByText('critical')
    expect(tag).toHaveAttribute('data-tone', 'danger')
    expect(tag).toHaveAttribute('data-filled', 'true')
  })

  it('draws high, medium and low as outlines', () => {
    render(
      <>
        <SeverityTag severity="high" />
        <SeverityTag severity="medium" />
        <SeverityTag severity="low" />
      </>,
    )
    expect(screen.getByText('high')).toHaveAttribute('data-tone', 'danger')
    expect(screen.getByText('high')).toHaveAttribute('data-filled', 'false')
    expect(screen.getByText('medium')).toHaveAttribute('data-tone', 'warning')
    expect(screen.getByText('low')).toHaveAttribute('data-tone', 'info')
  })

  it('draws an unknown severity as info with its own word', () => {
    render(<SeverityTag severity="urgent" />)
    const tag = screen.getByText('urgent')
    expect(tag).toHaveAttribute('data-tone', 'info')
    expect(tag).toHaveAttribute('data-filled', 'false')
  })

  it('keeps the filled text directly on the filled element', () => {
    render(<Tag tone="success" filled size="head">Enforcing</Tag>)
    const tag = screen.getByText('Enforcing')
    expect(tag.childElementCount).toBe(0)
    expect(tag).toHaveAttribute('data-size', 'head')
  })
})

describe('Mark', () => {
  it('names its tone, shape and size', () => {
    const { container } = render(<Mark tone="warning" shape="diamond" size={8} />)
    const mark = container.firstElementChild
    expect(mark).toHaveAttribute('data-tone', 'warning')
    expect(mark).toHaveAttribute('data-shape', 'diamond')
    expect(mark).toHaveAttribute('data-size', '8')
    expect(mark).toHaveAttribute('aria-hidden', 'true')
  })

  it('draws the live marker with its word', () => {
    render(<LiveMark>Live</LiveMark>)
    expect(screen.getByText('Live')).toBeInTheDocument()
  })
})

describe('Seal', () => {
  it('uses a check mark for an approval and names it in English', () => {
    render(<Seal verdict="approved" size={30} glyph={16} />)
    const seal = screen.getByRole('img', { name: 'Approved' })
    expect(seal).toHaveTextContent('✓')
    expect(seal).not.toHaveAttribute('lang')
  })

  it('uses a cross for a rejection and names it in English', () => {
    render(<Seal verdict="rejected" size={30} />)
    expect(screen.getByRole('img', { name: 'Rejected' })).toHaveTextContent('×')
  })

  it('is named Done by Ometsuke when the machine did it, and shows no character', () => {
    render(<Seal verdict="machine" size={30} glyph={15} />)
    const seal = screen.getByRole('img', { name: 'Done by Ometsuke' })
    expect(seal).toHaveTextContent('')
    expect(seal).not.toHaveAttribute('lang')
  })

  it('has no accessible name when it is owed', () => {
    const { container } = render(<Seal verdict="owed" size={64} />)
    expect(screen.queryByRole('img')).toBeNull()
    expect(container.firstElementChild).toHaveAttribute('aria-hidden', 'true')
    // The empty place is decorative (Main:78, Decisions:52, DecisionDetail:147).
    expect(container.firstElementChild).not.toHaveAttribute('lang')
  })
})

describe('SectionSeal', () => {
  it('shows the section icon without repeating its label to assistive technology', () => {
    const { container } = render(<SectionSeal icon="watch" size={32} />)
    const seal = container.firstElementChild
    expect(seal).toHaveAttribute('aria-hidden', 'true')
    expect(seal).not.toHaveAttribute('lang')
    expect(seal?.querySelector('svg')).toHaveAttribute('width', '20')
    expect(seal?.textContent).toBe('')
  })
})

describe('Panel', () => {
  it('has the class corner-ticks when it has ticks', () => {
    const { container } = render(<Panel ticks>x</Panel>)
    expect(container.firstElementChild).toHaveClass('corner-ticks')
  })

  it('has no ticks by default and can be another element', () => {
    const { container } = render(<Panel as="section" aria-label="The watch">x</Panel>)
    expect(container.firstElementChild).not.toHaveClass('corner-ticks')
    expect(screen.getByRole('region', { name: 'The watch' })).toBe(container.firstElementChild)
    expect(container.firstElementChild).not.toHaveAttribute('tabindex')
  })

  it('scrolls a wide table inside it as a named region the keyboard can focus and scroll', () => {
    render(
      <>
        <Panel scroll label="Loss by stage">
          x
        </Panel>
        <h2 id="named">Sealed cases</h2>
        <Panel scroll labelledBy="named">
          y
        </Panel>
      </>,
    )
    for (const name of ['Loss by stage', 'Sealed cases']) {
      const region = screen.getByRole('region', { name })
      expect(region).toHaveClass('overflow-x-auto')
      expect(region).toHaveAttribute('tabindex', '0')
    }
  })

  it('keeps a scrolling panel a named region the keyboard reaches, whatever the caller passes', () => {
    render(
      <Panel scroll label="Policies" role="presentation" tabIndex={-1} aria-label="other">
        x
      </Panel>,
    )
    const region = screen.getByRole('region', { name: 'Policies' })
    expect(region).toHaveAttribute('tabindex', '0')
  })

  it('cannot scroll without a name, nor take a name without scrolling', () => {
    // @ts-expect-error a panel the focus stops on needs a name
    const unnamed = <Panel scroll>x</Panel>
    // @ts-expect-error a label names a scrolling panel only
    const stray = <Panel label="x">x</Panel>
    // @ts-expect-error one name, not two
    const both = <Panel scroll label="x" labelledBy="y" />
    expect([unnamed, stray, both]).toHaveLength(3)
  })
})
