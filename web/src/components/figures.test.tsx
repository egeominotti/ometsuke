import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Meter, ShareBar } from './Bars'
import { DensityStrip } from './DensityStrip'
import { Gauge } from './Gauge'
import { IncompleteMark } from './IncompleteMark'
import { PolicyBlock } from './PolicyBlock'
import { Rail } from './Rail'
import { RouteLine, RouteStep } from './RouteStep'
import { StatusWord } from './StatusWord'
import { StepMark } from './StepMark'

describe('Gauge', () => {
  it('is an image named by its value and its two bounds', () => {
    render(<Gauge value={0.94} low={0.15} high={0.85} />)
    expect(
      screen.getByRole('img', {
        name: '0.94 on a scale from 0 to 1. Below 0.15 is no, above 0.85 is yes, between them is uncertain.',
      }),
    ).toBeInTheDocument()
  })

  it('writes every number with two decimals', () => {
    render(<Gauge value={0.5} low={0.1} high={0.9} />)
    expect(screen.getByRole('img')).toHaveAccessibleName(
      '0.50 on a scale from 0 to 1. Below 0.10 is no, above 0.90 is yes, between them is uncertain.',
    )
  })

  it('puts the marker, the band and the bounds at their share of the scale', () => {
    const { container } = render(<Gauge value={0.94} low={0.15} high={0.85} />)
    expect(container.querySelector('[data-part="marker"]')).toHaveStyle({ left: 'calc(94% - 6px)' })
    expect(container.querySelector('[data-part="band"]')).toHaveStyle({ left: '15%', width: '70%' })
    expect(screen.getByText('0.15')).toBeInTheDocument()
    expect(screen.getByText('0.85')).toBeInTheDocument()
    expect(screen.getByText('uncertain')).toBeInTheDocument()
  })
})

describe('IncompleteMark', () => {
  it('is an image named by its label, with a title', () => {
    render(<IncompleteMark label="Parent not found in the process cache" size={16} />)
    const mark = screen.getByRole('img', { name: 'Parent not found in the process cache' })
    expect(mark.querySelector('title')).toHaveTextContent('Parent not found in the process cache')
    expect(mark).toHaveAttribute('width', '16')
  })

  it('can be decorative beside its own words', () => {
    const { container } = render(<IncompleteMark label="the entry arrived with something missing" size={14} decorative />)
    expect(screen.queryByRole('img')).toBeNull()
    expect(container.querySelector('svg')).toHaveAttribute('aria-hidden', 'true')
  })
})

describe('PolicyBlock', () => {
  it('names its standing and size', () => {
    const { container } = render(<PolicyBlock standing="partial" size={26} />)
    const block = container.querySelector('svg')
    expect(block).toHaveAttribute('data-standing', 'partial')
    expect(block).toHaveAttribute('width', '26')
    expect(block).toHaveAttribute('aria-hidden', 'true')
  })

  it('draws three faces, and only the enforcing block fills all three', () => {
    const faces = (standing: 'enforcing' | 'watching' | 'partial') => {
      const { container } = render(<PolicyBlock standing={standing} size={40} />)
      return [...container.querySelectorAll('path')].map((path) => path.getAttribute('class') ?? '')
    }
    expect(faces('enforcing').every((cls) => cls.includes('fill-'))).toBe(true)
    expect(faces('watching').some((cls) => cls.includes('fill-'))).toBe(false)
    expect(faces('partial').filter((cls) => cls.includes('fill-'))).toHaveLength(1)
  })

  it('draws the outline with round joins and the given stroke', () => {
    const { container } = render(<PolicyBlock standing="watching" size={40} drawing="outline" strokeWidth={1} />)
    const svg = container.querySelector('svg')
    expect(svg).toHaveAttribute('data-standing', 'watching')
    expect(svg).toHaveAttribute('stroke-linejoin', 'round')
    expect(svg).toHaveAttribute('stroke-width', '1')
    expect(container.querySelectorAll('path')).toHaveLength(1)
  })

  it('dashes what is not in the kernel', () => {
    const { container } = render(
      <>
        <PolicyBlock standing="not loaded" size={18} drawing="outline" />
        <PolicyBlock standing="unproven" size={18} drawing="outline" />
        <PolicyBlock standing="watching" size={18} drawing="outline" />
      </>,
    )
    const [notLoaded, unproven, watching] = [...container.querySelectorAll('svg')]
    expect(notLoaded).toHaveAttribute('stroke-dasharray', '2 2')
    expect(unproven).toHaveAttribute('stroke-dasharray', '2 2')
    expect(watching).not.toHaveAttribute('stroke-dasharray')
  })

  it('draws a standing it does not know, one named like an object property included, in the quiet outline', () => {
    const { container } = render(
      <>
        <PolicyBlock standing="constructor" size={40} />
        <PolicyBlock standing="retired" size={40} drawing="outline" className="shrink-0" />
      </>,
    )
    const [property, unknown] = [...container.querySelectorAll('svg')]
    expect(property).toHaveAttribute('class', 'stroke-ink-muted')
    expect([...(property?.querySelectorAll('path') ?? [])].every((path) => !path.hasAttribute('class'))).toBe(true)
    expect(unknown).toHaveAttribute('class', 'text-ink-muted shrink-0')
  })
})

describe('DensityStrip', () => {
  it('draws one column per bucket, hidden from assistive technology', () => {
    const columns = Array.from({ length: 30 }, () => ({ routine: 4, medium: 0, high: 0 }))
    const { container } = render(<DensityStrip columns={columns} />)
    const strip = container.firstElementChild
    expect(strip).toHaveAttribute('aria-hidden', 'true')
    expect(strip?.children).toHaveLength(30)
  })

  it('stacks routine squares at the foot, then medium, then high', () => {
    const { container } = render(<DensityStrip columns={[{ routine: 2, medium: 1, high: 3 }]} />)
    const squares = [...(container.firstElementChild?.firstElementChild?.children ?? [])]
    expect(squares.map((square) => square.getAttribute('data-level'))).toEqual([
      'routine',
      'routine',
      'medium',
      'high',
      'high',
      'high',
    ])
  })
})

describe('Bars', () => {
  it('names the share bar by its label', () => {
    render(
      <ShareBar
        label="41 no, 6 uncertain, 11 yes"
        parts={[
          { value: 41, tone: 'muted' },
          { value: 6, tone: 'warning' },
          { value: 11, tone: 'live' },
        ]}
      />,
    )
    const bar = screen.getByRole('img', { name: '41 no, 6 uncertain, 11 yes' })
    expect(bar.children).toHaveLength(3)
  })

  // The tone comes with the answer: a word the table does not hold, an inherited name among them, is drawn muted.
  it('draws a part of an unknown tone in the muted fill', () => {
    const parts = [
      { value: 1, tone: 'constructor' },
      { value: 2, tone: 'calm' },
    ] as unknown as { value: number; tone: 'muted' }[]
    render(<ShareBar label="two parts" parts={parts} />)
    const bar = screen.getByRole('img', { name: 'two parts' })
    expect([...bar.children].map((part) => part.className)).toEqual(['bg-border-strong', 'bg-border-strong'])
  })

  it('draws the meter as an image with its fill', () => {
    const { container } = render(<Meter percent={12} label="12 percent of the daily budget used" />)
    expect(screen.getByRole('img', { name: '12 percent of the daily budget used' })).toBeInTheDocument()
    expect(container.querySelector('[data-part="fill"]')).toHaveStyle({ width: '12%' })
  })

  it('keeps the meter inside its box', () => {
    const { container } = render(<Meter percent={140} label="over" />)
    expect(container.querySelector('[data-part="fill"]')).toHaveStyle({ width: '100%' })
  })
})

describe('StepMark, StatusWord and Rail', () => {
  it('marks a step done or not done', () => {
    const { container } = render(
      <>
        <StepMark done />
        <StepMark />
      </>,
    )
    const [done, open] = [...container.children]
    expect(done).toHaveAttribute('data-done', 'true')
    expect(open).toHaveAttribute('data-done', 'false')
    expect(done).toHaveAttribute('aria-hidden', 'true')
  })

  it('prints a status in its tone, with or without its square', () => {
    const { container } = render(
      <>
        <StatusWord tone="success">connected</StatusWord>
        <StatusWord tone="muted" mark={false}>
          not in use
        </StatusWord>
      </>,
    )
    expect(screen.getByText('connected')).toHaveAttribute('data-tone', 'success')
    expect(screen.getByText('not in use')).toHaveAttribute('data-tone', 'muted')
    expect(container.querySelectorAll('[aria-hidden="true"]')).toHaveLength(1)
  })

  it('draws the rail as a hidden cell, a square or, when strong, a diamond', () => {
    const { container } = render(
      <>
        <Rail tone="danger" />
        <Rail tone="live" strong />
      </>,
    )
    const [light, strong] = [...container.children]
    expect(light).toHaveAttribute('aria-hidden', 'true')
    expect(light?.firstElementChild).toHaveAttribute('data-shape', 'square')
    expect(strong?.firstElementChild).toHaveAttribute('data-shape', 'diamond')
  })

  it('draws a tone it does not know, even a name every object has, muted', () => {
    const { container } = render(
      <>
        <StatusWord tone={'constructor' as never}>odd</StatusWord>
        <Rail tone={'toString' as never} strong />
        <Rail tone="muted" />
      </>,
    )
    expect(screen.getByText('odd')).toHaveAttribute('data-tone', 'muted')
    expect(screen.getByText('odd')).toHaveClass('text-ink-muted')
    expect([...container.querySelectorAll('[data-shape]')].map((m) => m.getAttribute('data-tone'))).toEqual(['neutral', 'neutral'])
  })
})

describe('RouteStep and RouteLine', () => {
  it('shows a step with its kind and its content', () => {
    render(
      <RouteStep kind="Read from the event" mark="question" line>
        <div>Is the binary part of the container image?</div>
      </RouteStep>,
    )
    expect(screen.getByText('Read from the event')).toBeInTheDocument()
    expect(screen.getByText('Is the binary part of the container image?')).toBeInTheDocument()
  })

  it('draws the graph step with its onward word, selected or not', () => {
    const { container } = render(
      <>
        <RouteStep kind="Judged by jev" mark="question" line onward="yes" selected>
          one
        </RouteStep>
        <RouteStep kind="Needs a person" mark="action" selected={false}>
          two
        </RouteStep>
      </>,
    )
    expect(screen.getByText('yes')).toBeInTheDocument()
    const [first, second] = [...container.children]
    expect(first).toHaveAttribute('data-selected', 'true')
    expect(second).toHaveAttribute('data-selected', 'false')
    expect(second?.querySelector('[data-mark="action"]')).not.toBeNull()
  })

  it('draws the route line with its hops in order, and the action last', () => {
    render(
      <RouteLine
        hops={[
          { text: 'not in the image' },
          { text: 'downloaded and executed', value: '0.94' },
          { text: 'isolate the container', action: true },
        ]}
      />,
    )
    const list = screen.getAllByRole('listitem').map((item) => item.textContent)
    expect(list).toEqual(['not in the image', 'downloaded and executed 0.94', 'isolate the container'])
  })

  it('says an uncertain hop is uncertain and draws its mark in the warning colour (Main:94)', () => {
    render(<RouteLine hops={[{ text: 'legitimate administration', value: '0.52', uncertain: true }, { text: 'unsure', uncertain: true }]} />)
    const [hop, bare] = screen.getAllByRole('listitem')
    expect(hop).toHaveTextContent('legitimate administration 0.52, uncertain')
    expect(bare).toHaveTextContent('unsure, uncertain')
    expect(hop?.querySelector('[data-uncertain="true"]')).toHaveClass('bg-warning')
    // The number keeps the line's colour; only the mark tells the judge was unsure.
    expect(screen.getByText('0.52')).not.toHaveClass('text-warning')
  })

  it('writes each run of a hop\'s words as one text node, as the mockup does', () => {
    render(<RouteLine hops={[{ text: 'legitimate administration', value: '0.52', uncertain: true }]} />)
    const texts = [...screen.getByRole('listitem').childNodes]
      .filter((n) => n.nodeType === Node.TEXT_NODE)
      .map((n) => n.textContent)
    expect(texts).toEqual(['legitimate administration ', ', uncertain'])
  })
})
