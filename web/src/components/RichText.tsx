import { printable } from '../domain/ids'
import { clockMinutes } from '../domain/time'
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

/** One piece of text in a tone, semibold; a tone a newer server sends is drawn muted. */
function Toned({ tone, children }: { tone: Tone; children: string }) {
  return (
    <span data-tone={tone} className={`${Object.hasOwn(TONE, tone) ? TONE[tone] : 'text-ink-muted'} font-semibold`}>
      {children}
    </span>
  )
}

function Piece({ part, refTo }: { part: Part; refTo?: string }) {
  if (typeof part === 'string') return printable(part)
  // A part of no known shape (null, a newer kind) draws nothing; the rest of the sentence stands.
  if (typeof part !== 'object' || part === null) return null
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
  // A phrase with a time is told apart before a toned one: it may carry a tone too.
  if ('at' in part) {
    const text = printable(part.text).replaceAll('{at}', clockMinutes(part.at))
    return part.tone === undefined ? text : <Toned tone={part.tone}>{text}</Toned>
  }
  if ('tone' in part) return <Toned tone={part.tone}>{printable(part.text)}</Toned>
  if ('ref' in part && typeof part.ref === 'number') return <RefMark n={part.ref} to={refTo} />
  return null
}

/**
 * A sentence a view model carries, drawn part by part. Every part is React text, so markup in it
 * stays literal, and its controls are named (`printable`): a model's words quote event text.
 * `refTo` is where the numbered references point; without it they are plain.
 */
export function RichText({ value, refTo }: { value: Sentence; refTo?: string }) {
  // A view model that sent no list draws no sentence rather than failing the page.
  if (!Array.isArray(value)) return null
  return (
    <>
      {value.map((part, i) => (
        <Piece key={i} part={part} refTo={refTo} />
      ))}
    </>
  )
}
