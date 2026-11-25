import { Navigate, Outlet, type RouteObject, useParams, useRoutes } from 'react-router'
import { useNewest } from '@/api/hooks/useNewest'
import { AppLink } from '@/components/AppLink'
import { NotAvailable } from '@/components/NotAvailable'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import type { SectionChar } from '@/components/SectionSeal'
import { printable } from '@/domain/ids'
import type { Area } from '@/domain/sentence'
import { CasePage, useCaseTitle } from '@/features/decisions/CasePage'
import { DecisionsPage } from '@/features/decisions/DecisionsPage'
import { EventsPage } from '@/features/events/EventsPage'
import { FirstRunPage } from '@/features/first-run/FirstRunPage'
import { GraphsPage } from '@/features/graphs/GraphsPage'
import { OverviewPage } from '@/features/overview/OverviewPage'
import { EnforcePage } from '@/features/policies/EnforcePage'
import { PoliciesPage } from '@/features/policies/PoliciesPage'
import { PolicyPage } from '@/features/policies/PolicyPage'
import { TreePage } from '@/features/tree/TreePage'
import { Shell } from './shell/Shell'
import { Titled } from './Titled'

function PageLayout() {
  return (
    <Shell>
      <Outlet />
    </Shell>
  )
}

function DialogLayout() {
  return (
    <Shell variant="dialog">
      <Outlet />
    </Shell>
  )
}

type Pending = Exclude<Area, 'agent'>

/** A page whose backend does not exist yet: the area's own unavailable screen under the mockup's title. */
function pending(area: Pending, seal: SectionChar, title: (params: Readonly<Record<string, string | undefined>>) => string) {
  return function PendingPage() {
    const name = title(useParams())
    return (
      <Titled title={name}>
        <NotAvailable area={area} seal={seal} title={name} />
      </Titled>
    )
  }
}

/**
 * The overview, or the first run while the ledger is empty. Only `/` goes there: a page opened by
 * its address stays, also on an empty ledger. The newest entry is the top bar's query too.
 */
function Overview() {
  const newest = useNewest()
  if (newest.status === 'ready' && newest.data === null) return <Navigate to="/first-run" replace />
  return (
    <Titled title="Overview">
      <OverviewPage />
    </Titled>
  )
}

function FirstRun() {
  return (
    <Titled title="First run">
      <FirstRunPage />
    </Titled>
  )
}

function Events() {
  return (
    <Titled title="Events">
      <EventsPage />
    </Titled>
  )
}

function Tree() {
  return (
    <Titled title="Process tree">
      <TreePage />
    </Titled>
  )
}

// Without the decisions backend both pages draw the area's unavailable screen themselves.
function Decisions() {
  return (
    <Titled title="Decisions">
      <DecisionsPage />
    </Titled>
  )
}

function DecisionDetail() {
  const id = useParams().id ?? ''
  // The address is the reader's to type: its controls are named, as event text is. Once the case
  // is read, the document takes its own label.
  const fallback = `Case ${printable(id)}`
  const title = useCaseTitle(id, fallback)
  return (
    <Titled title={title}>
      <CasePage id={id} title={fallback} />
    </Titled>
  )
}

// Without the graphs backend the page draws the area's unavailable screen itself.
function Graphs() {
  return (
    <Titled title="Decision graphs">
      <GraphsPage />
    </Titled>
  )
}

// Without the policies backend the three pages draw the area's unavailable screen themselves.
function Policies() {
  return (
    <Titled title="Policies">
      <PoliciesPage />
    </Titled>
  )
}

function PolicyDetail() {
  const name = useParams().name ?? ''
  return (
    <Titled title={`Policy ${printable(name)}`}>
      <PolicyPage name={name} />
    </Titled>
  )
}

// Keyed by the policy, so a reason or a name typed for one policy never goes with another.
function ConfirmEnforcement() {
  const name = useParams().name ?? ''
  return (
    <Titled title="Confirm enforcement">
      <EnforcePage key={name} name={name} />
    </Titled>
  )
}

const Health = pending('health', '機', () => 'Health')
const Audit = pending('audit', '録', () => 'Audit log')
const Settings = pending('settings', '機', () => 'Settings')

function NotFound() {
  return (
    <Titled title="Not found">
      <PageHeader title="Not found" />
      <Panel className="flex flex-col items-start gap-[12px] p-[48px]">
        <p className="m-0 max-w-[56ch] text-[15px] leading-[22px] text-ink-muted">There is no page at this address.</p>
        <AppLink href="/events" className="text-[13px] leading-5">
          Open the ledger
        </AppLink>
      </Panel>
    </Titled>
  )
}

/** Every route of the interface; the screens of later tasks are added here. */
export const appRoutes: RouteObject[] = [
  {
    element: <PageLayout />,
    children: [
      { path: '/', element: <Overview /> },
      { path: '/events', element: <Events /> },
      { path: '/tree/:container?', element: <Tree /> },
      { path: '/decisions', element: <Decisions /> },
      { path: '/decisions/:id', element: <DecisionDetail /> },
      { path: '/graphs', element: <Graphs /> },
      { path: '/policies', element: <Policies /> },
      { path: '/policies/:name', element: <PolicyDetail /> },
      { path: '/health', element: <Health /> },
      { path: '/audit', element: <Audit /> },
      { path: '/settings', element: <Settings /> },
      { path: '*', element: <NotFound /> },
    ],
  },
  // The first run has its own header and no sidebar (FirstRun:18-22).
  { path: '/first-run', element: <FirstRun /> },
  // The dialog stands in the dialog frame; its feature never imports the shell.
  {
    element: <DialogLayout />,
    children: [{ path: '/policies/:name/enforce', element: <ConfirmEnforcement /> }],
  },
]

/** The routes of the interface, and `extra` ones (the boards of the fixtures build). */
export function AppRoutes({ extra = [] }: { extra?: RouteObject[] }) {
  return useRoutes([...extra, ...appRoutes])
}
