import type { Part, Sentence } from '../../domain/sentence'
import type { components } from '../generated/schema'

type WirePart = components['schemas']['SentencePart']

/** One part of the server's sentence as the console's `Part`; a kind it does not know, or a part missing its fields, is its words. */
function toPart(p: WirePart): Part {
  switch (p.kind) {
    case 'text':
      return p.text
    case 'strong':
      return { strong: p.text }
    case 'code':
      return { code: p.text }
    case 'tone':
      return p.tone === undefined ? p.text : { tone: p.tone, text: p.text }
    case 'at':
      if (p.at === undefined) return p.text
      return p.tone === undefined ? { at: p.at, text: p.text } : { at: p.at, text: p.text, tone: p.tone }
    case 'link':
      if (p.to === undefined) return p.text
      return p.code === true ? { link: p.text, to: p.to, code: true } : { link: p.text, to: p.to }
    case 'ref':
      return p.ref === undefined ? p.text : { ref: p.ref }
    default:
      return p.text
  }
}

/** The server's sentence (contract section 3) as the console's `Sentence`, part by part. */
export function toSentence(parts: WirePart[]): Sentence {
  return parts.map(toPart)
}
