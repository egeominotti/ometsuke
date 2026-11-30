import { useState, type HTMLAttributes, type ReactNode } from 'react'
import { assetUrl } from '@/data/assetUrl'
import { DecisionIcon, EnforceIcon, RecordIcon, SettingsIcon, WatchIcon } from '@/generated/icons'
import { useTheme } from '@/theme/ThemeContext'
import type { SectionIconKey } from '../../scripts/manifest.ts'

export function cx(...parts: (string | false | null | undefined)[]): string {
  return parts.filter(Boolean).join(' ')
}

export function Panel({
  ticks = false,
  className,
  children,
  ...rest
}: HTMLAttributes<HTMLDivElement> & { ticks?: boolean }) {
  return (
    <div
      className={cx('border border-border bg-surface', ticks && 'corner-ticks', className)}
      {...rest}
    >
      {children}
    </div>
  )
}

export type TagTone = 'live' | 'success' | 'warning' | 'danger' | 'critical' | 'info' | 'accent'

const TONE_CLASS: Record<TagTone, string> = {
  live: 'border-live text-live bg-transparent',
  success: 'border-success text-success bg-success-soft',
  warning: 'border-warning text-warning bg-warning-soft',
  danger: 'border-danger text-danger bg-danger-soft',
  critical: 'border-danger bg-danger text-(--figure-on-filled)',
  info: 'border-border-strong text-ink-muted bg-transparent',
  accent: 'border-accent bg-accent text-on-accent',
}

export function Tag({
  tone = 'info',
  children,
  className,
}: {
  tone?: TagTone
  children: ReactNode
  className?: string
}) {
  return (
    <span
      className={cx(
        'inline-flex items-center border px-[6px] py-[1px] font-sans text-label uppercase tracking-[0.06em]',
        TONE_CLASS[tone],
        className,
      )}
    >
      {children}
    </span>
  )
}

export function SectionIcon({ kind, size = 16, className }: { kind: SectionIconKey; size?: number; className?: string }) {
  const props = { size, className }
  switch (kind) {
    case 'watch':
      return <WatchIcon {...props} />
    case 'decision':
      return <DecisionIcon {...props} />
    case 'enforce':
      return <EnforceIcon {...props} />
    case 'record':
      return <RecordIcon {...props} />
    case 'settings':
      return <SettingsIcon {...props} />
  }
}

export function SectionSeal({ kind }: { kind: SectionIconKey }) {
  return (
    <span
      aria-hidden="true"
      className="inline-flex h-[32px] w-[32px] shrink-0 items-center justify-center border border-border-strong bg-surface-sunken text-ink"
    >
      <SectionIcon kind={kind} size={18} />
    </span>
  )
}

export function PolicyBlock({ mode = 'monitor', size = 20 }: { mode?: string; size?: number }) {
  const enforcing = mode === 'enforce'
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" aria-hidden="true" strokeWidth={1.2} strokeLinejoin="round">
      {enforcing ? (
        <>
          <path d="M12 3l8 4.5-8 4.5-8-4.5z" className="fill-(--figure-block-top)" />
          <path d="M4 7.5l8 4.5v9l-8-4.5z" className="fill-success" />
          <path d="M20 7.5l-8 4.5v9l8-4.5z" className="fill-(--figure-block-side)" />
        </>
      ) : (
        <>
          <path d="M12 3l8 4.5-8 4.5-8-4.5z" fill="none" className="stroke-live" />
          <path d="M4 7.5l8 4.5v9l-8-4.5z" fill="none" className="stroke-live" />
          <path d="M20 7.5l-8 4.5v9l8-4.5z" fill="none" className="stroke-live" />
        </>
      )}
    </svg>
  )
}

export function CopyButton({ text, label = 'Copy', className }: { text: string; label?: string; className?: string }) {
  const [copied, setCopied] = useState(false)
  const copy = () => {
    void navigator.clipboard?.writeText(text).then(() => {
      setCopied(true)
      window.setTimeout(() => setCopied(false), 1600)
    })
  }
  return (
    <button
      type="button"
      onClick={copy}
      className={cx(
        'border border-border-strong bg-transparent px-[10px] py-[3px] text-label uppercase tracking-[0.06em] text-ink hover:bg-surface-raised rounded-sm',
        className,
      )}
    >
      {copied ? 'Copied' : label}
    </button>
  )
}

export function ThemeScreenshot({
  base,
  caption,
  priority = false,
}: {
  base: string
  caption: string
  priority?: boolean
}) {
  const { theme } = useTheme()
  const src = assetUrl(`screenshots/${base}-${theme}.png`)
  return (
    <figure className="m-0 border border-border bg-surface">
      <img
        src={src}
        alt={caption}
        loading={priority ? 'eager' : 'lazy'}
        className="block w-full border-b border-border"
      />
      <figcaption className="flex items-center justify-between gap-[12px] bg-surface-sunken px-[12px] py-[8px] text-caption text-ink-muted">
        <span>{caption}</span>
        <span className="shrink-0 font-mono text-code-sm uppercase">{theme} theme</span>
      </figcaption>
    </figure>
  )
}
