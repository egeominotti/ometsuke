import { printable } from '../domain/ids'
import { isAppHref } from '../domain/links'
import type { Part, Sentence, Tone } from '../domain/sentence'
import { AppLink } from './AppLink'
import { RefMark } from './RefMark'

const TONE: Record<Tone, string> = {
  danger: 'text-danger',
  warning: 'text-warning',
  info: 'text-info',
  live: 'text-live',
  success: 'text-success',
}

function Piece({ part, refTo }: { part: Part; refTo?: string }) {
  if (typeof part === 'string') return printable(part)
  // A link may carry `code` too, so it is told apart first. Only a place inside the interface is
  // followed; a link anywhere else is shown as its words (the text is a model's, not ours).
  if ('link' in part) {
    const look = part.code === true ? 'font-mono text-[13px]' : undefined
    if (!isAppHref(part.to)) return look === undefined ? printable(part.link) : <span className={look}>{printable(part.link)}</span>
    return (
      <AppLink href={part.to} className={look}>
        {printable(part.link)}
      </AppLink>
    )
  }
  if ('strong' in part) return <strong className="font-semibold">{printable(part.strong)}</strong>
  if ('code' in part) return <code className="font-mono">{printable(part.code)}</code>
  if ('tone' in part) {
    return (
      <span data-tone={part.tone} className={`${Object.hasOwn(TONE, part.tone) ? TONE[part.tone] : 'text-ink-muted'} font-semibold`}>
        {printable(part.text)}
      </span>
    )
  }
  return <RefMark n={part.ref} to={refTo} />
}

/**
 * A sentence a view model carries, drawn part by part. Every part is React text, so markup in it
 * stays literal, and its controls are named (`printable`): a model's words quote event text.
 * `refTo` is where the numbered references point; without it they are plain.
 */
export function RichText({ value, refTo }: { value: Sentence; refTo?: string }) {
  return (
    <>
      {value.map((part, i) => (
        <Piece key={i} part={part} refTo={refTo} />
      ))}
    </>
  )
}
