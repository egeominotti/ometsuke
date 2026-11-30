import type { SectionIcon } from '@/components/SectionSeal'

export type NavId =
  | 'overview'
  | 'alerts'
  | 'events'
  | 'tree'
  | 'kernel-live'
  | 'memory'
  | 'timeline'
  | 'decisions'
  | 'graphs'
  | 'policies'
  | 'hardening'
  | 'firewall'
  | 'firewall-live'
  | 'health'
  | 'nodes'
  | 'audit'
  | 'forensics'
  | 'governance'
  | 'settings'
  | 'model-usage'

export interface NavItem {
  id: NavId
  label: string
  to: string
}

export interface NavGroup {
  seal: SectionIcon
  label: string
  items: NavItem[]
}

// Sidebar:46-66
export const NAV: NavGroup[] = [
  {
    seal: 'watch',
    label: 'Watch',
    items: [
      { id: 'overview', label: 'Overview', to: '/' },
      { id: 'events', label: 'Events', to: '/events' },
      { id: 'alerts', label: 'Alert', to: '/alerts' },
      { id: 'tree', label: 'Process tree', to: '/tree' },
      { id: 'kernel-live', label: 'Kernel live', to: '/kernel-live' },
      { id: 'memory', label: 'Memory forensics', to: '/memory' },
      { id: 'timeline', label: 'Incident timeline', to: '/threats/timeline' },
    ],
  },
  {
    seal: 'decision',
    label: 'Judge',
    items: [
      { id: 'decisions', label: 'Decisions', to: '/decisions' },
      { id: 'graphs', label: 'Decision graphs', to: '/graphs' },
    ],
  },
  {
    seal: 'enforce',
    label: 'Enforce',
    items: [
      { id: 'policies', label: 'Policies', to: '/policies' },
      { id: 'hardening', label: 'Kernel hardening', to: '/policies/hardening' },
      { id: 'firewall', label: 'Firewall', to: '/protection/egress' },
      { id: 'firewall-live', label: 'Firewall live', to: '/protection/egress/live' },
    ],
  },
  {
    seal: 'record',
    label: 'Record',
    items: [
      { id: 'audit', label: 'Audit log', to: '/audit' },
      { id: 'forensics', label: 'DFIR sweep', to: '/forensics' },
      { id: 'governance', label: 'Governance', to: '/governance' },
    ],
  },
  {
    seal: 'settings',
    label: 'System',
    items: [
      { id: 'health', label: 'Health', to: '/health' },
      { id: 'nodes', label: 'Nodes', to: '/nodes' },
      { id: 'settings', label: 'Settings', to: '/settings' },
      { id: 'model-usage', label: 'Model usage', to: '/model-usage' },
    ],
  },
]

/** The item whose page, or a page below it, the address is: `/decisions/0142` is Decisions. */
export function activeItem(pathname: string): NavId | undefined {
  const items = NAV.flatMap((group) => group.items)
  if (pathname === '/') return 'overview'
  const matches = items.filter((item) => item.to !== '/' && (pathname === item.to || pathname.startsWith(`${item.to}/`)))
  matches.sort((a, b) => b.to.length - a.to.length)
  return matches[0]?.id
}
