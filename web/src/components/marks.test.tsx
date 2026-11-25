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
  it('is an image named Approved and shows 可', () => {
    render(<Seal verdict="approved" size={30} glyph={16} />)
    const seal = screen.getByRole('img', { name: 'Approved' })
    expect(seal).toHaveTextContent('可')
    expect(seal).toHaveAttribute('lang', 'ja')
  })

  it('is an image named Rejected and shows 否', () => {
    render(<Seal verdict="rejected" size={30} />)
    expect(screen.getByRole('img', { name: 'Rejected' })).toHaveTextContent('否')
  })

  it('is named Done by Ometsuke when the machine did it, and shows no character', () => {
    render(<Seal verdict="machine" size={30} glyph={15} />)
    const seal = screen.getByRole('img', { name: 'Done by Ometsuke' })
    expect(seal).toHaveTextContent('')
    expect(seal).toHaveAttribute('lang', 'ja')
  })

  it('has no accessible name when it is owed', () => {
    const { container } = render(<Seal verdict="owed" size={64} />)
    expect(screen.queryByRole('img')).toBeNull()
    expect(container.firstElementChild).toHaveAttribute('aria-hidden', 'true')
    // An empty place holds no Japanese text (Main:78, Decisions:52, DecisionDetail:147).
    expect(container.firstElementChild).not.toHaveAttribute('lang')
  })
})

describe('SectionSeal', () => {
  it('is hidden from assistive technology and carries lang ja', () => {
    const { container } = render(<SectionSeal char="見" size={32} />)
    const seal = container.firstElementChild
    expect(seal).toHaveAttribute('aria-hidden', 'true')
    expect(seal).toHaveAttribute('lang', 'ja')
    expect(seal).toHaveTextContent('見')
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

  it('scrolls a wide table inside it and takes the focus so the keyboard can scroll it', () => {
    const { container } = render(<Panel scroll>x</Panel>)
    expect(container.firstElementChild).toHaveClass('overflow-x-auto')
    expect(container.firstElementChild).toHaveAttribute('tabindex', '0')
  })
})
