import type { SectionIcon } from '@/components/SectionSeal'

export const CONTEXTS = {
  alerts: { title: 'Alert', path: '/alerts', icon: 'watch', example: 'Which observations support this alert?' },
  threats: { title: 'Threats', path: '/threats', icon: 'decision', example: 'Which evidence supports this finding?' },
  overview: { title: 'Overview', path: '/', icon: 'watch', example: 'Which recent activity warrants a closer look?' },
  events: { title: 'Events', path: '/events', icon: 'watch', example: 'What does this event show, and what evidence is missing?' },
  tree: { title: 'Process tree', path: '/tree', icon: 'watch', example: 'What do the recorded events tell us about this process?' },
  graphs: { title: 'Decision graphs', path: '/graphs', icon: 'decision', example: 'What evidence can help explain how the graph evaluated these events?' },
  policies: { title: 'Policies', path: '/policies', icon: 'enforce', example: 'Which activity on this host would be useful to monitor?' },
  health: { title: 'Health', path: '/health', icon: 'settings', example: 'Do the available health measurements show any collection gaps?' },
} satisfies Record<string, { title: string; path: string; icon: SectionIcon; example: string }>

export function sectionFrom(value: string | null): keyof typeof CONTEXTS | undefined {
  return value !== null && Object.hasOwn(CONTEXTS, value) ? value as keyof typeof CONTEXTS : undefined
}
