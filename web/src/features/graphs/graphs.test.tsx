import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { GraphsApi, GraphsView } from '@/api/pending/graphs'
import { NOT_CONNECTED } from '@/api/testkit'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { GRAPHS_VIEW } from '@/fixtures/graphs'
import { renderAt } from '@/test/render'

const INTRO =
  'When a program starts in a container, the graph checks whether it came with the image. If the program is missing from the image, the graph looks for evidence that it was downloaded and run.'
const PROPOSITION =
  'The binary that was executed had been fetched from a network address by the same process tree in the previous 60 seconds.'

function withView(client: ConsoleClient, view: () => Promise<GraphsView>): ConsoleClient {
  return { ...client, graphs: { ...client.graphs, view } }
}

async function open(client: ConsoleClient = createFixtureClient()) {
  await renderAt('/graphs', client)
  await screen.findByText(INTRO)
}

const tabs = () => within(screen.getByRole('group', { name: 'Graphs' })).getAllByRole('link')
const graph = () => screen.getByRole('region', { name: 'Graph exec-in-container' })
const steps = () => [...graph().children] as HTMLElement[]
const question = () => screen.getByRole('region', { name: 'Pinned judge and thresholds' })
const answers = () => screen.getByRole('region', { name: 'How this question answered' })

describe('the Decision graphs screen', () => {
  it('names the page and says what the graph is for (Graphs:27, :40)', async () => {
    await open()
    expect(screen.getByRole('heading', { level: 1, name: 'Decision graphs' })).toBeInTheDocument()
    const intro = screen.getByText(INTRO)
    expect(intro.tagName).toBe('P')
    expect(intro.childNodes).toHaveLength(1)
    expect(document.title).toBe('Decision graphs · Ometsuke')
  })

  it('draws three tabs with exec-in-container marked as the one shown (Graphs:31-38)', async () => {
    await open()
    const [first, second, third] = tabs() as [HTMLElement, HTMLElement, HTMLElement]
    expect(tabs()).toHaveLength(3)
    expect(first).toHaveAttribute('aria-current', 'true')
    expect(first).toHaveClass('bg-(--figure-selected)')
    expect(second).not.toHaveAttribute('aria-current')
    expect(third).not.toHaveAttribute('aria-current')
    expect([...first.childNodes].map((n) => n.textContent)).toEqual(['exec-in-container', 'revision 7, in use, 212 events in 7 days'])
    expect(within(third).getByText('outbound-connect')).toHaveClass('font-mono')
    expect(within(third).getByText('revision 3, draft, not in use')).toHaveClass('text-ink-muted')
  })

  it('opens the addressed graph and marks the new tab as current', async () => {
    await open()
    const link = tabs()[1] as HTMLElement
    expect(link).toHaveAttribute('href', '/graphs?graph=sensitive-file-write')
    await userEvent.click(link)
    expect(await screen.findByRole('link', { current: true })).toHaveTextContent('sensitive-file-write')
  })

  it('draws the five steps in order, the second selected and the fifth the action (Graphs:42-56)', async () => {
    await open(withView(createFixtureClient(), () => Promise.resolve({ ...GRAPHS_VIEW, topology: undefined })))
    const all = steps()
    expect(all).toHaveLength(5)
    expect(all.map((s) => s.querySelector('.font-semibold')?.textContent)).toEqual([
      'Is the binary part of the container image?',
      'Was it downloaded from the network and then executed?',
      'Did it open a connection to the outside?',
      'Is the route confidence 0.90 or more?',
      'Propose to isolate the container',
    ])
    expect(all.map((s) => s.dataset.selected)).toEqual(['false', 'true', 'false', 'false', 'false'])
    expect(all.map((s) => s.getAttribute('aria-current'))).toEqual([null, 'step', null, null, null])
    const [, judged, , , action] = all as [HTMLElement, HTMLElement, HTMLElement, HTMLElement, HTMLElement]
    expect(within(judged).getByText('Judged by jev')).toBeInTheDocument()
    expect(within(judged).getByText('no at 0.15, yes at 0.85')).toHaveClass('font-mono')
    expect(within(judged).getByText('uncertain')).toHaveClass('text-ink-muted')
    expect(within(judged).getByText('the language model investigates')).toBeInTheDocument()
    expect(judged.querySelector('[data-mark]')).toHaveAttribute('data-mark', 'question')
    expect(action.querySelector('[data-mark]')).toHaveAttribute('data-mark', 'action')
    expect(within(action).getByText('approved').nextSibling?.textContent).toBe('cut its network')
    expect(within(action).getByText('rejected').nextSibling?.textContent).toBe('record the reason')
    expect(within(all[0] as HTMLElement).getByText('no')).toHaveClass('text-live')
  })

  it('shows the selected question read-only: editing a graph is J-9 (Graphs:59-86)', async () => {
    await open()
    const history = screen.getByRole('region', { name: 'Judgment history' })
    expect(within(history).getByRole('heading', { name: 'Was it downloaded from the network and then executed?' })).toBeInTheDocument()
    expect(within(question()).getByRole('heading', { name: 'Pinned judge and thresholds' })).toBeVisible()
    expect(within(question()).getByText('judged by jev 1.13.0, pinned')).toBeInTheDocument()
    expect(question()).toHaveAttribute('data-ticks', 'true')
    const proposition = within(question()).getByRole('textbox', { name: 'Statement the judge evaluates' })
    expect(proposition.tagName).toBe('TEXTAREA')
    expect(proposition).toHaveAttribute('readonly')
    expect(proposition).toHaveValue(PROPOSITION)
    expect(within(question()).getByRole('textbox', { name: 'No, at or below' })).toHaveValue('0.15')
    expect(within(question()).getByRole('textbox', { name: 'Yes, at or above' })).toHaveAttribute('readonly')
    expect(within(question()).getByRole('textbox', { name: 'Yes, at or above' })).toHaveValue('0.85')
    expect(within(question()).getByText('Uncertain: hand the entries to an investigation')).toHaveClass('text-warning')
  })

  it('keeps the pinned judge and thresholds visibly read-only', async () => {
    await open()
    expect(within(question()).getByRole('combobox', { name: 'Judge' })).toBeDisabled()
    expect(within(question()).getByText(/pinned/)).toBeVisible()
    expect(within(question()).getByRole('textbox', { name: 'No, at or below' })).toHaveAttribute('title', 'Read-only threshold')
  })

  it('shows how the question answered, the bar named by its parts (Graphs:88-100)', async () => {
    await open()
    expect(within(answers()).getByRole('heading', { level: 2, name: 'How it answered in 7 days' })).toBeInTheDocument()
    expect(within(answers()).getByText('58 events reached this question.')).toHaveClass('text-ink-muted')
    const bar = within(answers()).getByRole('img', { name: '41 no, 6 uncertain, 11 yes' })
    expect([...bar.children].map((part) => part.className)).toEqual(['bg-border-strong', 'bg-warning', 'bg-live'])
    expect(within(answers()).getByText('No, recorded and closed').nextSibling?.textContent).toBe('41')
    expect(within(answers()).getByText('Yes, went on').nextSibling).toHaveClass('font-mono')
    expect(within(answers()).getByText(/^People later rejected 1 of the 11\./)).toHaveClass('text-caption')
  })

  it('opens the local replay and identifies its sample and missing judgments', async () => {
    await open()
    await userEvent.click(screen.getByRole('button', { name: 'Replay 200 recorded events' }))
    const result = await screen.findByRole('region', { name: 'Replay results' })
    expect(within(result).getByText(/ledger entries/i)).toBeVisible()
    expect(within(result).getByText('Proposed process freeze')).toBeVisible()
    expect(within(result).getByText('Judgment unavailable')).toBeVisible()
  })

  it('says what it reads while the graphs are on their way', async () => {
    await renderAt('/graphs', withView(createFixtureClient(), () => new Promise<GraphsView>(() => undefined)))
    expect(await screen.findByText('Reading the graphs')).toHaveAttribute('role', 'status')
    expect(screen.getByRole('heading', { level: 1, name: 'Decision graphs' })).toBeInTheDocument()
  })

  it('shows a failure with a way to try again', async () => {
    await renderAt('/graphs', withView(createFixtureClient(), () => Promise.reject(new Error('down'))))
    expect(await screen.findByRole('alert')).toHaveTextContent('Ometsuke did not answer. Try again.')
    expect(screen.getByRole('button', { name: 'Try again' })).toBeInTheDocument()
  })

  it('says so when no graph is defined', async () => {
    await renderAt('/graphs', withView(createFixtureClient(), () => Promise.resolve({ ...GRAPHS_VIEW, graphs: [], steps: [] })))
    expect(await screen.findByText('No decision graph is defined yet.')).toBeInTheDocument()
    expect(screen.queryByRole('region', { name: 'Pinned judge and thresholds' })).toBeNull()
  })

  it('shows hostile text as text and names a judge the list does not hold', async () => {
    const view: GraphsView = {
      ...GRAPHS_VIEW, topology: undefined,
      graphs: [{ name: '<img src=x>', to: '/graphs', note: 'a‮b', selected: true }],
      steps: [{ ...(GRAPHS_VIEW.steps[0] as GraphsView['steps'][number]), question: '<script>a</script>', rule: 'x\ny' }],
      question: { ...GRAPHS_VIEW.question, proposition: 'p​q', judge: 'constructor', judges: ['jev 1.13.0'] },
    }
    await renderAt('/graphs', withView(createFixtureClient(), () => Promise.resolve(view)))
    expect(await screen.findByText('<img src=x>')).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Graph <img src=x>' })).toBeInTheDocument()
    expect(screen.getByText('a⟨U+202E⟩b')).toBeInTheDocument()
    expect(screen.getByText('<script>a</script>')).toBeInTheDocument()
    expect(screen.getByText('x\\ny')).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Statement the judge evaluates' })).toHaveValue('p⟨U+200B⟩q')
    expect(screen.getByRole('combobox', { name: 'Judge' })).toHaveValue('constructor')
    expect(document.querySelector('main img, main script')).toBeNull()
  })

  it('is not available without the graphs backend', async () => {
    await renderAt('/graphs', { ...createFixtureClient(), graphs: createUnavailable<GraphsApi>('graphs', NOT_CONNECTED) })
    expect(await screen.findByRole('heading', { name: NOT_CONNECTED.heading })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'Decision graphs' })).toBeInTheDocument()
    expect(screen.queryByText('exec-in-container')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Replay 200 recorded events' })).toBeNull()
  })
})
