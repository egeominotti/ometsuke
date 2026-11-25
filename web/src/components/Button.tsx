import type { AnchorHTMLAttributes, ButtonHTMLAttributes, ReactNode } from 'react'
import { isAppHref } from '../domain/links'
import { AppLink } from './AppLink'
import { cx } from './cx'
import { SEAL_FONT } from './sealFont'

interface Look {
  variant: 'primary' | 'outline'
  /** The box's height: 28, 32 or 36; 36 is the sealed action, 32 the default. */
  size?: 28 | 32 | 36
  /** The character on the chip of a sealed action: 可 approves, 否 rejects. */
  seal?: '可' | '否'
  icon?: ReactNode
  /**
   * The outline button that does a form's work: 14px sides and semibold, where the quiet one that
   * changes a view has 12px and regular (DecisionDetail:131, AuditLog, Graphs; Main:28, Events:29).
   */
  strong?: boolean
}

const HEIGHT = { 28: 'h-[28px]', 32: 'h-[32px]', 36: 'h-[36px]' }

// A button and a link differ the way the mockups' do, and are not unified: a link is content-box
// (an outlined one with its 1px border is 34px tall, Main:98) and takes its type from the page; a
// button is border-box (32px, Main:28) and sets its own.
function classes(kind: 'button' | 'link', { variant, size, seal, icon, strong = false }: Look): string {
  const height = size ?? (seal === undefined ? 32 : 36)
  const primary = variant === 'primary'
  const flex = kind === 'link' || seal !== undefined || icon !== undefined
  let padding: string
  if (seal !== undefined) padding = primary ? 'pl-[4px] pr-[14px]' : 'pl-[3px] pr-[14px]'
  else if (height === 28) padding = 'px-[10px]'
  else padding = kind === 'button' && !primary && height === 32 && !strong ? 'px-[12px]' : 'px-[14px]'
  return cx(
    HEIGHT[height],
    padding,
    'py-0 rounded-sm',
    primary ? 'bg-accent text-on-accent' : 'border border-border-strong text-ink',
    // Only the unsealed 28 and 32px outline buttons paint `bg` (Main:28, PolicyDetail:42, Events:29);
    // the sealed and 36px ones sit on a surface and have no ground of their own (DecisionDetail:155).
    kind === 'button' && (primary ? 'border-0' : height === 36 || seal !== undefined ? 'bg-transparent' : 'bg-bg'),
    kind === 'button' ? 'box-border cursor-pointer [font-family:inherit]' : 'no-underline',
    // Border-box wherever the mockup says so: every outline link of 36px (DecisionDetail:155, ConfirmEnforce:70).
    kind === 'link' && !primary && height === 36 && 'box-border',
    kind === 'button' && (height === 28 ? 'text-[13px] leading-5' : 'text-body'),
    kind === 'link' && height === 28 && 'text-[13px] leading-5',
    (primary || kind === 'link' || seal !== undefined || strong) && 'font-semibold',
    flex && 'inline-flex items-center',
    seal !== undefined ? 'gap-[10px]' : icon !== undefined && 'gap-[8px]',
  )
}

function Chip({ seal, variant }: { seal: '可' | '否'; variant: Look['variant'] }) {
  return (
    <span
      lang="ja"
      aria-hidden="true"
      className={cx(
        'inline-flex size-[28px] items-center justify-center text-[16px] leading-none',
        variant === 'primary'
          ? 'bg-on-accent text-(color:--figure-seal-on-action)'
          : 'box-border border border-solid border-ink',
      )}
      style={{ fontFamily: SEAL_FONT }}
    >
      {seal}
    </span>
  )
}

function Content({ seal, icon, variant, children }: Look & { children?: ReactNode }) {
  return (
    <>
      {seal !== undefined && <Chip seal={seal} variant={variant} />}
      {icon}
      {children}
    </>
  )
}

export type ButtonProps = Look & Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'type'> & { type?: 'button' | 'submit' }

export function Button({ variant, size, seal, icon, strong, className, type = 'button', children, ...props }: ButtonProps) {
  return (
    <button
      type={type}
      data-variant={variant}
      data-sealed={String(seal !== undefined)}
      className={cx(classes('button', { variant, size, seal, icon, strong }), className)}
      {...props}
    >
      <Content variant={variant} seal={seal} icon={icon}>
        {children}
      </Content>
    </button>
  )
}

export type ButtonLinkProps = Look & Omit<AnchorHTMLAttributes<HTMLAnchorElement>, 'href'> & { href: string }

export function ButtonLink({ variant, size, seal, icon, strong, className, href, children, ...props }: ButtonLinkProps) {
  return (
    <AppLink
      href={href}
      data-variant={variant}
      data-sealed={String(seal !== undefined)}
      className={cx(classes('link', { variant, size, seal, icon, strong }), className)}
      {...props}
    >
      <Content variant={variant} seal={seal} icon={icon}>
        {children}
      </Content>
    </AppLink>
  )
}

export type ButtonDownloadProps = Look & Omit<AnchorHTMLAttributes<HTMLAnchorElement>, 'href' | 'download'> & { href: string }

/**
 * A download in the look of a button (AuditLog:28): a plain anchor with `download`, never the
 * router's, as the file is the server's and not a screen. A path outside this interface is shown as
 * its words alone, as `AppLink` does.
 */
export function ButtonDownload({ variant, size, seal, icon, strong, className, href, children, ...props }: ButtonDownloadProps) {
  const look = cx(classes('button', { variant, size, seal, icon, strong }), 'inline-flex items-center no-underline', className)
  if (!isAppHref(href) || !href.startsWith('/')) return <span className={look}>{children}</span>
  return (
    <a href={href} download data-variant={variant} data-sealed={String(seal !== undefined)} className={look} {...props}>
      <Content variant={variant} seal={seal} icon={icon}>
        {children}
      </Content>
    </a>
  )
}
