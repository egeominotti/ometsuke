import { AssistLink } from '@/features/assistant/AssistLink'
import { useSearchParams } from 'react-router'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Menu, MenuChoice, MenuChoiceItem } from '@/components/Menu'
import { PageHeader } from '@/components/PageHeader'
import { SectionSeal } from '@/components/SectionSeal'
import { Desk } from './Desk'
import { KernelPolicies } from './KernelPolicies'
import { LatestEntries } from './LatestEntries'
import { Watch } from './Watch'

const DEFAULT_WINDOW = { seconds: '900', label: 'Last 15 minutes' } as const
const WINDOWS = [
  { seconds: 'live', label: 'Real time' },
  { seconds: '60', label: 'Last 1 minute' },
  { seconds: '300', label: 'Last 5 minutes' },
  DEFAULT_WINDOW,
  { seconds: '1800', label: 'Last 30 minutes' },
  { seconds: '3600', label: 'Last 60 minutes' },
] as const

/** Overview (Main:25-149): the watch, the desk, the policies in the kernel and the latest entries. */
export function OverviewPage() {
  const [params, setParams] = useSearchParams()
  const requested = params.get('watch') === 'live' ? 'live' : params.get('window_seconds')
  const window = WINDOWS.find(({ seconds }) => seconds === requested) ?? DEFAULT_WINDOW

  const realtime = window.seconds === 'live'
  const windowSeconds = realtime ? 60 : window === DEFAULT_WINDOW ? undefined : Number(window.seconds)

  function selectWindow(seconds: string) {
    const next = new URLSearchParams(params)
    next.delete('watch')
    if (seconds === 'live') next.set('watch', 'live')
    if (seconds === 'live' || seconds === DEFAULT_WINDOW.seconds) next.delete('window_seconds')
    else next.set('window_seconds', seconds)
    setParams(next)
  }
  return (
    <>
      <PageHeader seal={<SectionSeal icon="watch" size={32} />} title="Overview">
        <AppLink href="/threats">Threat signals</AppLink>
        <AssistLink section="overview" />
        <Menu label="Watch window" trigger={<Button variant="outline">{window.label}</Button>}>
          <MenuChoice label="Event window" value={window.seconds} onValueChange={selectWindow}>
            {WINDOWS.map(({ seconds, label }) => (
              <MenuChoiceItem key={seconds} value={seconds}>{label}</MenuChoiceItem>
            ))}
          </MenuChoice>
        </Menu>
      </PageHeader>
      <Watch windowSeconds={windowSeconds} realtime={realtime} />
      <div className="flex flex-wrap items-start gap-[16px]">
        <Desk />
        <KernelPolicies />
      </div>
      <LatestEntries realtime={realtime} windowSeconds={windowSeconds} />
    </>
  )
}
