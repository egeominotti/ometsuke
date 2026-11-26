import { expect, it } from 'vitest'
import { createHttpDesk, toCaseStep } from './desk'

it('maps each route step, including a probability of zero', () => {
  const base = { kind: 'Read', question: 'What happened?', note: 'Recorded' }
  expect(toCaseStep({ ...base, probability: 0, low: 0.1, high: 0.9 })).toEqual({ ...base, probability: 0, low: 0.1, high: 0.9 })
  expect(toCaseStep({ ...base, target: 'container' })).toEqual({ ...base, target: 'container' })
  expect(toCaseStep({ ...base, answer: 'yes' })).toEqual({ ...base, answer: 'yes' })
})

it('asks the backend for insights and sends only the human verdict and reason when sealing', async () => {
  sessionStorage.setItem('ometsuke-token', 'Q2VYHBRK7TZ3M5XWJ4DNPAFLC6')
  const requests: Request[] = []
  const api = createHttpDesk({ fetch: (input) => {
    const request = new Request(input)
    requests.push(request)
    return Promise.resolve(request.method === 'POST' ? new Response(null, { status: 204 }) : Response.json({}))
  } })
  expect(await api.forEntry('id=1')).toEqual({})
  expect(await api.forProcess('abc/def=')).toEqual({})
  await api.seal('0001', 'approved', 'I reviewed it.')
  expect(new URL(requests[1]!.url).searchParams.get('exec_id')).toBe('abc/def=')
  expect(new URL(requests[2]!.url).pathname).toBe('/api/v1/decisions/0001/seal')
  expect(await requests[2]!.json()).toEqual({ verdict: 'approved', reason: 'I reviewed it.' })
})
