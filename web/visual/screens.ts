/* The screens the identity check compares with their mockups, in both themes. Each screen task
   appends its row. `mockup` is the dark file; the light reference is its `Light` twin, and the
   viewport is the board size of the file in canvas.json. */

export type ScreenCase = {
  /** A file of docs/design/mockups, such as `Main.dc.html`. */
  mockup: string
  /** The route in the fixtures build. */
  path: string
  /** Render the shared help dialog open over this screen. */
  helpOpen?: boolean
  /** Overrides of the mockup's `data-props`. */
  props?: Record<string, unknown>
}

export const screens: ScreenCase[] = [
  // The density, the cases, the policies and the six latest entries are the fixtures' (Main:159-192).
  { mockup: 'Main.dc.html', path: '/' },
  // The fixtures' ledger has entries, so /first-run would open the overview; the board shows it on an empty one.
  { mockup: 'FirstRun.dc.html', path: '/__board/first-run' },
  { mockup: 'Topbar.dc.html', path: '/__board/topbar' },
  { mockup: 'Sidebar.dc.html', path: '/__board/sidebar' },
  // The selected entry is the first of fixtures/ledger-events.ts.
  { mockup: 'Events.dc.html', path: '/events?entry=entry-01' },
  // The selected process is 52714, the one the kernel killed (its exec ID is fixtures/ledger-tree.ts's).
  {
    mockup: 'ProcessTree.dc.html',
    path: '/tree/9c41d07be2a1f3c5d8e0b7a6c4f2e1d?process=bGFiLXZtLTAxOjk3MTg2MjUwMDAwMDA6NTI3MTQ%3D',
  },
  // The cases, the seals and case 0142 are the pending desk's fixtures (fixtures/desk-cases.ts).
  { mockup: 'Decisions.dc.html', path: '/decisions' },
  { mockup: 'DecisionDetail.dc.html', path: '/decisions/0142' },
  // The graph exec-in-container and its judged question are the pending graphs' fixtures (fixtures/graphs.ts).
  { mockup: 'Graphs.dc.html', path: '/graphs' },
  // The six policies, shadow-write-guard and its sealed switch are the pending policies' fixtures (fixtures/policies.ts).
  { mockup: 'Policies.dc.html', path: '/policies' },
  { mockup: 'PolicyDetail.dc.html', path: '/policies/shadow-write-guard' },
  { mockup: 'ConfirmEnforce.dc.html', path: '/policies/shadow-write-guard/enforce' },
  // The stages, the probes, the agent, the audit entries and the settings are the pending areas'
  // fixtures (fixtures/health.ts, audit.ts, settings.ts).
  { mockup: 'Health.dc.html', path: '/health' },
  { mockup: 'AuditLog.dc.html', path: '/audit' },
  { mockup: 'Settings.dc.html', path: '/settings' },
  { mockup: 'Assistant.dc.html', path: '/assist?section=policies&draft=1' },
  { mockup: 'Alert.dc.html', path: '/alerts' },
  { mockup: 'Threats.dc.html', path: '/threats' },
  { mockup: 'ExecutableReview.dc.html', path: '/protection/autonomous?board=review' },
  { mockup: 'Autonomous.dc.html', path: '/protection/autonomous' },
  { mockup: 'Egress.dc.html', path: '/protection/egress?target=systemd%3Abackup.service' },
  { mockup: 'Protection.dc.html', path: '/protection' },
  { mockup: 'PageHelp.dc.html', path: '/health', helpOpen: true },
  { mockup: 'ModelUsage.dc.html', path: '/model-usage' },
  { mockup: 'ModelProviders.dc.html', path: '/settings/providers' },
]
