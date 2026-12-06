import type { ReactNode } from 'react'
import { Navigate, Outlet, type RouteObject, useParams, useRoutes } from 'react-router'
import { useNewest } from '@/api/hooks/useNewest'
import { useActiveNode } from '@/api/nodeScope'
import { AppLink } from '@/components/AppLink'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { printable } from '@/domain/ids'
import { ActionExecutePage } from '@/features/actions/ActionExecutePage'
import { AlertsPage } from '@/features/alerts/AlertsPage'
import { AssistantPage } from '@/features/assistant/AssistantPage'
import { AuditPage } from '@/features/audit/AuditPage'
import { AutonomyPage } from '@/features/autonomy/AutonomyPage'
import { CasePage, useCaseTitle } from '@/features/decisions/CasePage'
import { DecisionsPage } from '@/features/decisions/DecisionsPage'
import { EgressPage } from '@/features/egress/EgressPage'
import { FirewallLivePage } from '@/features/egress/FirewallLivePage'
import { EventsPage } from '@/features/events/EventsPage'
import { FirstRunPage } from '@/features/first-run/FirstRunPage'
import { ForensicsPage } from '@/features/forensics/ForensicsPage'
import { GovernancePage } from '@/features/governance/GovernancePage'
import { CatalogGraphsPage } from '@/features/graphs/CatalogGraphsPage'
import { GraphComparePage } from '@/features/graphs/GraphComparePage'
import { GraphEditorPage } from '@/features/graphs/GraphEditorPage'
import { GraphsPage } from '@/features/graphs/GraphsPage'
import { HealthPage } from '@/features/health/HealthPage'
import { KernelLivePage } from '@/features/kernel/KernelLivePage'
import { MemoryForensicsPage } from '@/features/memory/MemoryForensicsPage'
import { NodesPage } from '@/features/nodes/NodesPage'
import { OverviewPage } from '@/features/overview/OverviewPage'
import { EnforcePage } from '@/features/policies/EnforcePage'
import { KernelHardeningPage } from '@/features/policies/KernelHardeningPage'
import { LoadPage } from '@/features/policies/LoadPage'
import { PoliciesPage } from '@/features/policies/PoliciesPage'
import { PolicyPage } from '@/features/policies/PolicyPage'
import { ProtectionPage } from '@/features/protection/ProtectionPage'
import { ProvidersPage } from '@/features/settings/ProvidersPage'
import { SettingsPage } from '@/features/settings/SettingsPage'
import { IncidentTimelinePage } from '@/features/threats/IncidentTimelinePage'
import { ThreatsPage } from '@/features/threats/ThreatsPage'
import { TreePage } from '@/features/tree/TreePage'
import { ModelUsagePage } from '@/features/usage/ModelUsagePage'
import { PageBoundary } from './boundaries'
import { RouteAnnouncer } from './RouteAnnouncer'
import { Shell } from './shell/Shell'
import { Titled } from './Titled'

function PageLayout() {
  return (
    <Shell>
      <PageBoundary>
        <Outlet />
      </PageBoundary>
    </Shell>
  )
}

function DialogLayout() {
  return (
    <Shell variant="dialog">
      <PageBoundary>
        <Outlet />
      </PageBoundary>
    </Shell>
  )
}

/** A page under the document title `{title} · Ometsuke`. */
function titled(title: string, page: ReactNode): ReactNode {
  return <Titled title={title}>{page}</Titled>
}

/**
 * The overview, or the first run while the ledger is empty. Only `/` goes there: a page opened by
 * its address stays, also on an empty ledger. The newest entry is the top bar's query too.
 */
function Overview() {
  const activeNode = useActiveNode()
  const newest = useNewest()
  if (activeNode === null && newest.status === 'ready' && newest.data === null) return <Navigate to="/first-run" replace />
  return (
    <Titled title="Overview">
      <OverviewPage />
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

function PolicyDetail() {
  const name = useParams().name ?? ''
  return (
    <Titled title={`Policy ${printable(name)}`}>
      <PolicyPage name={name} />
    </Titled>
  )
}

// Keyed by the policy, so a reason or a name typed for one policy never goes with another.
function ConfirmEnforcement({ watching = false }: { watching?: boolean }) {
  const name = useParams().name ?? ''
  return (
    <Titled title={watching ? "Return to watching" : "Confirm enforcement"}>
      <EnforcePage key={name + String(watching)} name={name} watching={watching} />
    </Titled>
  )
}

function NotFound() {
  return (
    <Titled title="Not found">
      <PageHeader title="Not found" />
      <Panel className="flex flex-col items-start gap-[12px] p-[48px]">
        <p className="m-0 max-w-[56ch] text-[15px] leading-[22px] text-ink-muted">There is no page at this address.</p>
        <div className="flex flex-wrap gap-[16px]">
          <AppLink href="/" className="text-[13px] leading-5">
            Return to overview
          </AppLink>
          <AppLink href="/events" className="text-[13px] leading-5">
            Open the ledger
          </AppLink>
        </div>
      </Panel>
    </Titled>
  )
}

/**
 * Every route of the interface. The pages of a pending area draw its unavailable screen
 * themselves when its backend does not answer.
 */
export const appRoutes: RouteObject[] = [
  {
    element: <PageLayout />,
    children: [
      { path: '/', element: <Overview /> },
      { path: '/events', element: titled('Events', <EventsPage />) },
      { path: '/tree/:container?', element: titled('Process tree', <TreePage />) },
      { path: '/decisions', element: titled('Decisions', <DecisionsPage />) },
      { path: '/decisions/:id', element: <DecisionDetail /> },
      { path: '/graphs/catalog', element: titled('Graph catalog', <CatalogGraphsPage />) },
      { path: '/graphs/compare', element: titled('Compare decision graphs', <GraphComparePage />) },
      { path: '/graphs/editor', element: titled('Graph editor', <GraphEditorPage />) },
      { path: '/graphs', element: titled('Decision graphs', <GraphsPage />) },
      { path: '/policies', element: titled('Policies', <PoliciesPage />) },
      { path: '/policies/hardening', element: titled('Kernel hardening', <KernelHardeningPage />) },
      { path: '/policies/:name', element: <PolicyDetail /> },
      { path: '/assist', element: titled('Assistant', <AssistantPage />) },
      { path: '/alerts', element: titled('Alert', <AlertsPage />) },
      { path: '/threats/timeline', element: titled('Incident timeline', <IncidentTimelinePage />) },
      { path: '/threats', element: titled('Threat signals', <ThreatsPage />) },
      { path: '/protection/autonomous', element: titled('Autonomous investigation', <AutonomyPage />) },
      { path: '/protection/egress/live', element: titled('Firewall live', <FirewallLivePage />) },
      { path: '/protection/egress', element: titled('Firewall', <EgressPage />) },
      { path: '/protection', element: titled('Protection mode', <ProtectionPage />) },
      { path: '/health', element: titled('Health', <HealthPage />) },
      { path: '/kernel-live', element: titled('Kernel live', <KernelLivePage />) },
      { path: '/memory/:pid?', element: titled('Memory forensics', <MemoryForensicsPage />) },
      { path: '/forensics', element: titled('DFIR sweep', <ForensicsPage />) },
      { path: '/governance', element: titled('AI Guard & Governance', <GovernancePage />) },
      { path: '/nodes', element: titled('Nodes', <NodesPage />) },
      { path: '/audit', element: titled('Audit log', <AuditPage />) },
      { path: '/model-usage', element: titled('Model usage', <ModelUsagePage />) },
      { path: '/settings/providers', element: titled('Model providers', <ProvidersPage />) },
      { path: '/settings', element: titled('Settings', <SettingsPage />) },
      { path: '*', element: <NotFound /> },
    ],
  },
  // The first run has its own header and no sidebar (FirstRun:18-22).
  { path: '/first-run', element: <PageBoundary>{titled('First run', <FirstRunPage />)}</PageBoundary> },
  // The dialog stands in the dialog frame; its feature never imports the shell.
  {
    element: <DialogLayout />,
    children: [
      { path: '/policies/:name/enforce', element: <ConfirmEnforcement /> },
      { path: '/policies/:name/watch', element: <ConfirmEnforcement watching /> },
      { path: '/policies/load', element: titled('Load a policy in watch mode', <LoadPage />) },
      { path: '/actions/execute', element: titled('Execute response action', <ActionExecutePage />) },
    ],
  },
]

/** The routes of the interface, and `extra` ones (the boards of the fixtures build), then the announcer of a new page. */
export function AppRoutes({ extra = [] }: { extra?: RouteObject[] }) {
  return (
    <>
      {useRoutes([...extra, ...appRoutes])}
      <RouteAnnouncer />
    </>
  )
}
