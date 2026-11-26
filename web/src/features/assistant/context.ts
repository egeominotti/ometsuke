import type { AssistSection } from '@/api/client'
import type { SectionIcon } from '@/components/SectionSeal'

export const CONTEXTS: Record<AssistSection, { title: string; path: string; icon: SectionIcon; example: string }> = {
  overview: { title: 'Overview', path: '/', icon: 'watch', example: 'Which recent activity warrants a closer look?' },
  events: { title: 'Events', path: '/events', icon: 'watch', example: 'What does this event show, and what evidence is missing?' },
  tree: { title: 'Process tree', path: '/tree', icon: 'watch', example: 'What do the recorded events tell us about this process?' },
  graphs: { title: 'Decision graphs', path: '/graphs', icon: 'decision', example: 'What evidence can help explain how the graph evaluated these events?' },
  policies: { title: 'Policies', path: '/policies', icon: 'enforce', example: 'Which activity on this host would be useful to monitor?' },
  health: { title: 'Health', path: '/health', icon: 'settings', example: 'Do the available health measurements show any collection gaps?' },
}

export function sectionFrom(value: string | null): AssistSection | undefined {
  return value !== null && Object.hasOwn(CONTEXTS, value) ? value as AssistSection : undefined
}
