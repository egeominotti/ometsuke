import { describe, expect, it } from 'vitest'
import type { components } from '../generated/schema'
import { toSentence } from './sentence'

type Wire = components['schemas']['SentencePart']

describe('a sentence over HTTP', () => {
  it('maps every kind of part to its Part', () => {
    const parts: Wire[] = [
      { kind: 'text', text: 'Tetragon is connected. ' },
      { kind: 'strong', text: '1 enforces' },
      { kind: 'code', text: '/usr/bin/curl' },
      { kind: 'tone', text: 'None were lost.', tone: 'success' },
      { kind: 'at', text: '3 events were lost, the last at {at}', tone: 'warning', at: '2026-11-25T13:41:00Z' },
      { kind: 'at', text: 'what you see ends at {at}', at: '2026-11-25T13:41:00Z' },
      { kind: 'link', text: 'ometsuke-lab-exec', to: '/policies/ometsuke-lab-exec', code: true },
      { kind: 'link', text: 'Open the ledger', to: '/events', code: false },
      { kind: 'ref', text: '', ref: 4 },
    ]
    expect(toSentence(parts)).toEqual([
      'Tetragon is connected. ',
      { strong: '1 enforces' },
      { code: '/usr/bin/curl' },
      { tone: 'success', text: 'None were lost.' },
      { at: '2026-11-25T13:41:00Z', text: '3 events were lost, the last at {at}', tone: 'warning' },
      { at: '2026-11-25T13:41:00Z', text: 'what you see ends at {at}' },
      { link: 'ometsuke-lab-exec', to: '/policies/ometsuke-lab-exec', code: true },
      { link: 'Open the ledger', to: '/events' },
      { ref: 4 },
    ])
  })

  it('turns a part it does not know, or one missing its fields, into its words', () => {
    const parts = [
      { kind: 'blink', text: 'new words' },
      { kind: 'tone', text: 'no tone' },
      { kind: 'at', text: 'no time' },
      { kind: 'link', text: 'nowhere' },
      { kind: 'ref', text: '' },
    ] as unknown as Wire[]
    expect(toSentence(parts)).toEqual(['new words', 'no tone', 'no time', 'nowhere', ''])
  })
})
