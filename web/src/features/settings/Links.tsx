import type { SettingsLink } from '@/api/pending/settings'
import { Panel } from '@/components/Panel'
import { StatusWord } from '@/components/StatusWord'
import { printable } from '@/domain/ids'

// Every class is written whole so Tailwind finds it (Settings:33).
const GRID = 'grid grid-cols-1 sm:grid-cols-[180px_minmax(0,1fr)_150px] gap-x-[16px] gap-y-[8px] sm:gap-y-[4px]'

function Link({ link }: { link: SettingsLink }) {
  return (
    <div className={`${GRID} items-center border-b border-border px-[20px] py-[12px]`}>
      <div className="flex flex-col">
        <span className="font-semibold">{printable(link.name)}</span>
        <span className="text-caption text-ink-muted">{printable(link.role)}</span>
      </div>
      <div className="rounded-sm border border-border-strong bg-surface-sunken px-[10px] py-[6px] font-mono text-code wrap-anywhere">
        {printable(link.address)}
      </div>
      <StatusWord tone={link.tone}>{printable(link.state)}</StatusWord>
    </div>
  )
}

/**
 * Service connections (Settings:30-40): each service, where it is reached and how it stands,
 * then what the judge and the language model may do. An address names where a key comes from, never the key.
 */
export function Links({ links, note }: { links: SettingsLink[]; note: string }) {
  return (
    <Panel as="section" aria-label="Service connections">
      <div className="border-b border-border px-[20px] py-[14px]">
        <h2 className="m-0 text-subtitle">Service connections</h2>
      </div>
      {links.map((link, index) => (
        <Link key={`${index}:${link.name}`} link={link} />
      ))}
      <div className="px-[20px] py-[12px] text-caption text-ink-muted">{printable(note)}</div>
    </Panel>
  )
}
