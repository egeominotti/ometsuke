import { Tag } from '@/components/Tag'

/** The strip above the public demo: the data is synthetic, and the real console is one install away. */
export function DemoNotice({ installHref }: { installHref: string }) {
  return (
    <section
      aria-label="Public demo"
      className="flex flex-wrap items-center gap-x-[12px] gap-y-[4px] border-b border-border bg-surface-sunken px-[16px] py-[6px] text-caption text-ink-muted"
    >
      <Tag tone="warning">Demo</Tag>
      <span className="grow">Demo · synthetic data, nothing leaves your browser</span>
      <a href={installHref} rel="noopener noreferrer" className="font-semibold text-link">
        Install Ometsuke
      </a>
    </section>
  )
}
