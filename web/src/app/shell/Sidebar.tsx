import { sectionFrom } from '@/features/assistant/context'
import { useLocation } from 'react-router'
import { AppLink } from '@/components/AppLink'
import { cx } from '@/components/cx'
import { SectionSeal } from '@/components/SectionSeal'
import { activeItem, type NavId, NAV } from './nav'
import { useInstruments } from './useInstruments'

// Sidebar:22-27
const ITEM = 'flex h-[32px] items-center gap-[8px] pr-[16px] pl-[48px] no-underline'
const CURRENT = 'bg-(--figure-selected) font-semibold text-ink shadow-[inset_2px_0_0_var(--live)]'
const OTHER = 'font-normal text-ink-muted shadow-[inset_2px_0_0_transparent]'

/** The sidebar (Sidebar:16-33). `active` pins the current item; otherwise the address decides. */
export function Sidebar({ active }: { active?: NavId }) {
  const { pathname, search } = useLocation()
  const { instruments, loading } = useInstruments()
  const current = active ?? (pathname === '/assist' ? sectionFrom(new URLSearchParams(search).get('section')) : activeItem(pathname))
  return (
    <nav
      aria-label="Main"
      aria-busy={loading}
      className="box-border flex min-h-[320px] w-full flex-col gap-[24px] bg-surface py-[20px] font-sans text-body text-ink"
    >
      {NAV.map((group) => (
        <div key={group.label} className="flex flex-col">
          <div className="flex items-center gap-[10px] px-[16px] pb-[8px]">
            <SectionSeal icon={group.seal} size={22} />
            <span className="text-[11px] leading-[16px] font-semibold tracking-[0.08em] text-ink-muted uppercase">{group.label}</span>
          </div>
          {group.items.map((item) => (
            <AppLink
              key={item.id}
              href={item.to}
              aria-current={item.id === current ? 'page' : undefined}
              className={cx(ITEM, item.id === current ? CURRENT : OTHER)}
            >
              <span className="grow">{item.label}</span>
              {item.id === 'decisions' && instruments.waiting ? (
                <span className="box-border min-w-[18px] border border-warning px-[5px] text-center font-mono text-[11px] leading-[16px] font-medium text-warning">
                  {instruments.waiting}
                </span>
              ) : null}
            </AppLink>
          ))}
        </div>
      ))}
    </nav>
  )
}
