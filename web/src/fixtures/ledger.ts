import { type EntryQuery, type LedgerApi, ProblemError } from '../api/client'
import type { components } from '../api/generated/schema'
import { severityRank } from '../domain/severity'
import { fixtureDensity } from './density'
import { CHECKOUT, CONTAINERS, FIRST_DETAIL, FIRST_ENTRY, LEDGER_EVENTS } from './ledger-events'
import { TREE, TREE_ENTRIES } from './ledger-tree'

type S = components['schemas']

const PAGE = 100

const notFound = () => Promise.reject(new ProblemError({ title: 'Not found', status: 404 }))

/** The tree of the checkout container; another known container has run nothing. */
function tree(id: string): Promise<S['ProcessTree']> {
  if (id === CHECKOUT) return Promise.resolve(TREE)
  return CONTAINERS.some((c) => c.id === id) ? Promise.resolve({ roots: [], truncated: false }) : notFound()
}

/** What the API would keep of the fixture entries for a query; the cursor is an index. */
function page(q: EntryQuery): S['EntryPage'] {
  // The tree reads a container at the API's largest page and gets the entries only it needs too (ledger-tree.ts).
  const source = q.container === CHECKOUT && q.limit === 500 ? TREE_ENTRIES : LEDGER_EVENTS
  const kept = source.filter(
    (e) =>
      (q.kind === undefined || q.kind.length === 0 || q.kind.includes(e.kind)) &&
      (q.minSeverity === undefined || severityRank(e.severity) >= severityRank(q.minSeverity)) &&
      (q.container === undefined || e.process.container_id === q.container) &&
      (q.policy === undefined || e.policy === q.policy),
  )
  const start = q.before === undefined ? 0 : Number(q.before)
  const end = start + (q.limit ?? PAGE)
  return { entries: kept.slice(start, end), next: end < kept.length ? String(end) : null }
}

function detail(id: string): Promise<S['EntryDetail']> {
  if (id === FIRST_ENTRY) return Promise.resolve(FIRST_DETAIL)
  const entry = LEDGER_EVENTS.find((e) => e.id === id)
  if (entry === undefined) return notFound()
  const container = CONTAINERS.find((c) => c.id === entry.process.container_id) ?? { id: '', name: '', image: '' }
  return Promise.resolve({ entry, process: entry.process, container, lineage: [] })
}

/** The ledger of the Events mockup. The stream is live at 412 a minute and never sends an entry. */
export const fixtureLedger: LedgerApi = {
  entries: (q) => Promise.resolve(page(q)),
  entry: detail,
  tree,
  containers: () => Promise.resolve(CONTAINERS),
  density: () => Promise.resolve(fixtureDensity),
  stream: (h) => {
    h.onStatus({ state: 'live', perMinute: 412 })
    return { close() {} }
  },
}
