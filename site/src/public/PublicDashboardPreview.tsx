import { useState } from 'react'
import { cx, Tag } from '@/components/Primitives'
import { demoUrl } from '@/data/content'
import { DashboardApprovalsPanel, type GateNote, type SealPhase } from './DashboardApprovalsPanel'
import { INITIAL_EVENTS, INITIAL_HOSTS, type DemoEvent, type DemoHost } from './dashboardDemoData'
import { DashboardFirewallLive } from './DashboardFirewallLive'
import { DashboardKernelLive } from './DashboardKernelLive'
import { DashboardMemoryForensics } from './DashboardMemoryForensics'
import { ActivityFeedPanel, FleetOverviewPanel } from './DashboardPanels'

export type DashTab = 'fleet' | 'kernel' | 'firewall' | 'memory' | 'activity' | 'approvals'

const DEFAULT_NOTE: GateNote = {
  id: 0,
  code: 'WAITING',
  tone: 'warning',
  rule: 'Monitor First',
  text: 'Flagged process on dev-ai-01 is still running. Human sign-off is required before freezing it.',
}

export function PublicDashboardPreview({
  activeTab,
  onTabChange,
}: {
  activeTab: DashTab
  onTabChange: (tab: DashTab) => void
}) {
  const [hosts, setHosts] = useState<DemoHost[]>(INITIAL_HOSTS)
  const [events, setEvents] = useState<DemoEvent[]>(INITIAL_EVENTS)
  const [selectedHostId, setSelectedHostId] = useState(INITIAL_HOSTS[0].id)
  const [selectedEventId, setSelectedEventId] = useState(INITIAL_EVENTS[0].id)
  const [feedFilter, setFeedFilter] = useState<'all' | 'ai' | 'alerts'>('all')
  const [spikeCount, setSpikeCount] = useState(0)
  const [sealPhase, setSealPhase] = useState<SealPhase>('open')
  const [notes, setNotes] = useState<GateNote[]>([DEFAULT_NOTE])

  const selectedHost = hosts.find((h) => h.id === selectedHostId) ?? hosts[0]
  const alertHosts = hosts.filter((h) => h.status === 'alert').length

  const pushNote = (code: string, tone: GateNote['tone'], rule: string, text: string) => {
    setNotes((prev) => [{ id: prev.length + 1, code, tone, rule, text }, ...prev.slice(0, 2)])
  }

  const simulateAlert = () => {
    const next = spikeCount + 1
    setSpikeCount(next)
    const target = selectedHost.status === 'healthy' ? selectedHost : hosts[1]
    const ev: DemoEvent = {
      id: `ev-sim-${next}`,
      time: '14:15:22',
      hostId: target.id,
      hostName: target.name,
      category: 'ai',
      severity: 'critical',
      workload: 'AI Coding Agent',
      summary: `Simulated credential read attempt detected on ${target.name}`,
      detail:
        'Detected immediately at the operating system layer. Surfaced for operator review with zero automated disruption to production traffic.',
      status: 'flagged',
    }
    setEvents((prev) => [ev, ...prev])
    setHosts((prev) =>
      prev.map((h) =>
        h.id === target.id
          ? {
              ...h,
              status: 'alert',
              summary: `Simulated AI agent alert flagged on ${h.name}. Open the approval desk to review.`,
            }
          : h,
      ),
    )
    setSelectedHostId(target.id)
    setSelectedEventId(ev.id)
    setSealPhase('open')
  }

  const resetPreview = () => {
    setHosts(INITIAL_HOSTS)
    setEvents(INITIAL_EVENTS)
    setSelectedHostId(INITIAL_HOSTS[0].id)
    setSelectedEventId(INITIAL_EVENTS[0].id)
    setSpikeCount(0)
    setSealPhase('open')
    setNotes([DEFAULT_NOTE])
  }

  const tryAiAutoBlock = () => {
    pushNote(
      'BLOCKED',
      'danger',
      'Zero Auto-Kill',
      'AI assistants cannot trigger process kills or policy enforcement. Human authorization is required.',
    )
  }

  const signOperatorOne = () => {
    if (sealPhase !== 'open') {
      pushNote('DENIED', 'danger', 'Active Request', 'An approval request is already open. Reset preview to test again.')
      return
    }
    setSealPhase('first_signed')
    pushNote('1 OF 2', 'warning', 'Dual Approval', 'Operator 1 approved the freeze request. Awaiting a second distinct operator.')
  }

  const trySelfCosign = () => {
    pushNote('REJECTED', 'danger', 'Separation of Duties', 'Operator 1 cannot cosign their own request. A second operator is required.')
  }

  const cosignOperatorTwo = () => {
    if (sealPhase === 'open') {
      pushNote('REJECTED', 'danger', 'First Seal Needed', 'Operator 1 must initiate the request before Operator 2 can cosign.')
      return
    }
    if (sealPhase === 'sealed') {
      pushNote('REJECTED', 'danger', 'Single-Use Seal', 'This approval was already consumed and cannot be replayed.')
      return
    }
    setSealPhase('sealed')
    setHosts((prev) =>
      prev.map((h) =>
        h.status === 'alert'
          ? { ...h, status: 'frozen', summary: 'Suspicious process frozen in memory after verified dual sign-off.' }
          : h,
      ),
    )
    setEvents((prev) => prev.map((e) => (e.status === 'flagged' ? { ...e, status: 'frozen' } : e)))
    pushNote(
      'APPROVED',
      'success',
      'Sealed and Logged',
      'Operator 2 verified the request. Suspicious workload frozen in memory and recorded in the tamper-evident log.',
    )
  }

  const tabs: { id: DashTab; label: string; count: string }[] = [
    { id: 'fleet', label: 'Fleet Overview', count: `${hosts.length}` },
    { id: 'kernel', label: 'Kernel Live', count: 'Live' },
    { id: 'firewall', label: 'Firewall Live', count: 'Egress' },
    { id: 'memory', label: 'Memory Forensics', count: '2 Flags' },
    { id: 'activity', label: 'Live Activity', count: `${events.length}` },
    { id: 'approvals', label: 'Human Approvals', count: sealPhase === 'sealed' ? 'Sealed' : '1 Pending' },
  ]

  return (
    <section id="live-demo" aria-label="Interactive Ometsuke dashboard preview" className="w-full border-b border-border bg-surface">
      <div className="w-full px-[20px] py-[44px] md:px-[40px] lg:py-[60px] xl:px-[64px]">
        <div className="mb-[20px] flex flex-wrap items-end justify-between gap-[14px]">
          <div className="space-y-[6px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="live">Interactive Console Preview</Tag>
              <Tag tone="success">Kernel Live · Firewall Live · Memory Forensics</Tag>
            </div>
            <h2 className="m-0 font-display text-[28px] font-medium leading-[34px] tracking-[-0.015em] text-ink lg:text-[34px] lg:leading-[40px]">
              Explore the console before installing anything.
            </h2>
            <p className="m-0 max-w-[84ch] text-[15px] leading-[24px] text-ink-muted">
              Switch between Fleet Overview, animated Kernel Live and Firewall Live topologies, read-only Memory
              Forensics, and the Human Approval desk directly in your browser.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-[8px]">
            <button
              type="button"
              onClick={simulateAlert}
              className="inline-flex h-[36px] items-center bg-accent px-[16px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
            >
              Simulate AI agent alert
            </button>
            <button
              type="button"
              onClick={resetPreview}
              className="inline-flex h-[36px] items-center border border-border-strong bg-surface-sunken px-[14px] text-body-strong text-ink hover:bg-surface-raised rounded-sm"
            >
              Reset
            </button>
          </div>
        </div>

        <div className="corner-ticks border border-border-strong bg-surface-sunken">
          <div className="flex flex-wrap items-center justify-between gap-[10px] border-b border-border bg-surface px-[16px] py-[10px]">
            <div className="flex flex-wrap items-center gap-[10px]">
              <span className="inline-flex items-center gap-[6px] font-mono text-code-sm font-semibold uppercase text-ink">
                <span aria-hidden="true" className="om-live-dot inline-block h-[7px] w-[7px] bg-success" />
                Ometsuke Console
              </span>
              <span className="font-mono text-[11px] text-ink-muted">Interactive Simulation</span>
            </div>
            <div className="flex flex-wrap items-center gap-[14px] font-mono text-code-sm">
              <span className="text-success">{hosts.length} HOSTS ONLINE</span>
              <span className={alertHosts > 0 ? 'text-danger' : 'text-success'}>
                {alertHosts} PENDING {alertHosts === 1 ? 'ALERT' : 'ALERTS'}
              </span>
              <span className="hidden text-live sm:inline">0 INBOUND PORTS</span>
            </div>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border bg-surface px-[16px] py-[8px]">
            <div className="flex flex-wrap gap-[6px]" role="tablist" aria-label="Console preview views">
              {tabs.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  role="tab"
                  aria-selected={activeTab === item.id}
                  onClick={() => onTabChange(item.id)}
                  className={cx(
                    'inline-flex h-[32px] items-center gap-[8px] border px-[11px] text-label uppercase tracking-[0.06em] rounded-sm',
                    activeTab === item.id
                      ? 'border-live bg-surface-raised text-ink'
                      : 'border-border bg-surface text-ink-muted hover:border-border-strong hover:text-ink',
                  )}
                >
                  <span>{item.label}</span>
                  <span className="font-mono text-[10px] text-live">{item.count}</span>
                </button>
              ))}
            </div>
            <a href={demoUrl()} className="font-mono text-code-sm text-link hover:text-ink">
              Open the full console demo
            </a>
          </div>

          <div className="p-[16px] lg:p-[20px]">
            {activeTab === 'fleet' && (
              <FleetOverviewPanel
                hosts={hosts}
                selectedHost={selectedHost}
                spikeCount={spikeCount}
                onSelectHost={setSelectedHostId}
                onOpenApprovals={() => onTabChange('approvals')}
                onOpenFeed={() => onTabChange('activity')}
              />
            )}

            {activeTab === 'kernel' && <DashboardKernelLive onOpenApprovals={() => onTabChange('approvals')} />}

            {activeTab === 'firewall' && <DashboardFirewallLive onOpenApprovals={() => onTabChange('approvals')} />}

            {activeTab === 'memory' && <DashboardMemoryForensics onOpenApprovals={() => onTabChange('approvals')} />}

            {activeTab === 'activity' && (
              <ActivityFeedPanel
                events={events}
                selectedEventId={selectedEventId}
                filter={feedFilter}
                onFilter={setFeedFilter}
                onSelectEvent={setSelectedEventId}
                onOpenApprovals={() => onTabChange('approvals')}
              />
            )}

            {activeTab === 'approvals' && (
              <DashboardApprovalsPanel
                hostName={selectedHost.name}
                sealPhase={sealPhase}
                notes={notes}
                onAiAutoBlock={tryAiAutoBlock}
                onSignOne={signOperatorOne}
                onSelfCosign={trySelfCosign}
                onCosignTwo={cosignOperatorTwo}
              />
            )}
          </div>
        </div>
      </div>
    </section>
  )
}
