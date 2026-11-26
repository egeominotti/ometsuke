import { act, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { describe, expect, it, vi } from 'vitest'
import { NotAvailable, NotAvailableInline } from './NotAvailable'
import { NotYetProvider, useNotYet } from './NotYet'
import { PageStates, type PageState } from './PageStates'
import { RECORDING, SealStatus } from './SealStatus'
import { StatePanel } from './StatePanel'

const WHY = {
  heading: 'Not connected to Tetragon',
  text: 'Start Ometsuke with -tetragon unix:///var/run/tetragon/tetragon.sock, or connect from the first run screen.',
}

// The words of the table NotAvailable held before the server wrote them; none may come back.
const OLD_WORDS = ['Not available yet', 'No policies to show yet', 'No cases yet', 'No health readings yet', 'cannot list, load or switch']

describe('NotAvailable', () => {
  it('shows the label, the heading and the text it was given, and the way back', () => {
    const { container } = render(
      <MemoryRouter>
        <NotAvailable area="policies" why={WHY} seal="enforce" title="Policies" />
      </MemoryRouter>,
    )
    expect(screen.getByText('Not configured')).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'Policies' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: WHY.heading })).toBeInTheDocument()
    expect(screen.getByText(WHY.text)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Open the ledger' })).toHaveAttribute('href', '/events')
    for (const words of OLD_WORDS) expect(container).not.toHaveTextContent(words)
  })

  it('prints hostile words as text', () => {
    const why = { heading: '<img src=x onerror=alert(1)>', text: 'Set \u202Egnp.exe now' }
    const { container } = render(
      <MemoryRouter>
        <NotAvailable area="health" why={why} seal="settings" title="Health" />
      </MemoryRouter>,
    )
    expect(container.querySelector('img')).toBeNull()
    expect(screen.getByRole('heading', { level: 2 })).toHaveTextContent('<img src=x onerror=alert(1)>')
    expect(container).not.toHaveTextContent('\u202E')
    expect(container).toHaveTextContent('Set ⟨U+202E⟩gnp.exe now')
  })

  it('draws the inline form with its label and the heading as its one sentence', () => {
    const { container } = render(<NotAvailableInline why={WHY} />)
    expect(screen.getByText('Not configured')).toBeInTheDocument()
    expect(screen.getByText('Not connected to Tetragon.')).toBeInTheDocument()
    expect(container).not.toHaveTextContent(WHY.text)
    render(<NotAvailableInline why={{ heading: '\u202Eevil', text: '' }} />)
    expect(screen.getByText('⟨U+202E⟩evil.')).toBeInTheDocument()
  })
})

describe('StatePanel', () => {
  it('is busy while loading and says what it reads: the ledger, or what it is given', () => {
    const { container } = render(<StatePanel state="loading" />)
    expect(container.firstElementChild).toHaveAttribute('aria-busy', 'true')
    expect(screen.getByRole('status')).toHaveTextContent('Reading the ledger')
    render(<StatePanel state="loading">Reading the cases</StatePanel>)
    expect(screen.getAllByRole('status')[1]).toHaveTextContent('Reading the cases')
  })

  it('shows the empty message and is not busy', () => {
    const { container } = render(<StatePanel state="empty">Nothing matches these filters.</StatePanel>)
    expect(container.firstElementChild).not.toHaveAttribute('aria-busy', 'true')
    expect(screen.getByText('Nothing matches these filters.')).toBeInTheDocument()
  })

  it('shows the error and retries from the button', () => {
    const onRetry = vi.fn()
    render(
      <StatePanel state="error" onRetry={onRetry}>
        The ledger did not answer.
      </StatePanel>,
    )
    expect(screen.getByRole('alert')).toHaveTextContent('The ledger did not answer.')
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(onRetry).toHaveBeenCalledTimes(1)
  })

  it('offers no retry without a handler', () => {
    render(<StatePanel state="error">The ledger did not answer.</StatePanel>)
    expect(screen.queryByRole('button')).toBeNull()
  })
})

describe('PageStates', () => {
  const page = (view: PageState<string>) => (
    <MemoryRouter>
      <PageStates view={view} area="health" seal="settings" title="Health" header={<h1>Health</h1>} reading="Reading the health">
        {(data) => <p>{`Ready: ${data}`}</p>}
      </PageStates>
    </MemoryRouter>
  )

  it('draws the page with its data, and nothing of the other states', () => {
    render(page({ status: 'ready', data: 'x' }))
    expect(screen.getByText('Ready: x')).toBeInTheDocument()
    expect(screen.queryByRole('heading', { level: 1 })).toBeNull()
  })

  it('draws the header over what it reads, and over a failure it can retry', () => {
    const retry = vi.fn()
    const { rerender } = render(page({ status: 'loading' }))
    expect(screen.getByRole('heading', { level: 1, name: 'Health' })).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Reading the health')
    rerender(page({ status: 'error', message: 'Ometsuke did not answer. Try again.', retry }))
    expect(screen.getByRole('alert')).toHaveTextContent('Ometsuke did not answer. Try again.')
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(retry).toHaveBeenCalledOnce()
  })

  it("draws the area's not-configured screen, in the words it was given, under the page's title", () => {
    render(page({ status: 'unavailable', why: WHY }))
    expect(screen.getByText('Not configured')).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: WHY.heading })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'Health' })).toBeInTheDocument()
  })
})

describe('useNotYet', () => {
  function Trigger() {
    const notYet = useNotYet()
    return (
      <button type="button" onClick={notYet}>
        Replay 200 recorded events
      </button>
    )
  }

  it('announces in one polite live region, each time it is used', () => {
    render(
      <NotYetProvider>
        <Trigger />
      </NotYetProvider>,
    )
    const region = screen.getByRole('status')
    expect(region).toHaveAttribute('aria-live', 'polite')
    expect(region).toBeEmptyDOMElement()
    act(() => {
      fireEvent.click(screen.getByRole('button'))
    })
    expect(region).toHaveTextContent('Not available yet')
    const first = region.textContent
    act(() => {
      fireEvent.click(screen.getByRole('button'))
    })
    expect(region.textContent).not.toBe(first)
    expect(screen.getAllByRole('status')).toHaveLength(1)
  })

  it('does nothing outside a provider', () => {
    render(<Trigger />)
    fireEvent.click(screen.getByRole('button'))
    expect(screen.queryByRole('status')).toBeNull()
  })
})

describe('SealStatus', () => {
  it('keeps an empty live region out of the flow while idle, and says the seal is kept while it flies', () => {
    const { rerender } = render(<SealStatus busy={false} />)
    const status = screen.getByRole('status')
    expect(status).toHaveClass('sr-only')
    expect(status).toBeEmptyDOMElement()
    rerender(<SealStatus busy />)
    expect(screen.getByRole('status')).toBe(status)
    expect(status).toHaveTextContent(RECORDING)
    expect(status).not.toHaveClass('sr-only')
    rerender(<SealStatus busy={false} failure="Ometsuke did not answer. Try again." />)
    expect(screen.getByRole('alert')).toHaveTextContent('Ometsuke did not answer. Try again.')
    expect(status).toBeEmptyDOMElement()
  })
})
