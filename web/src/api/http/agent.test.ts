import { describe, expect, it, vi } from 'vitest'
import { MissingTokenError, NotAvailableError, ProblemError } from '../client'
import { createHttpAgent } from './agent'

const TOKEN = 'Q2VYHBRK7TZ3M5XWJ4DNPAFLC6'

function json(body: unknown, status = 200, type = 'application/json'): Response {
  return new Response(JSON.stringify(body), { status, headers: { 'content-type': type } })
}

function agentWith(answer: () => Response) {
  const fetch = vi.fn((input: Request | string | URL) => {
    void input
    return Promise.resolve(answer())
  })
  return { agent: createHttpAgent({ fetch: fetch as unknown as typeof globalThis.fetch }), fetch }
}

const state = (s: string, filter = '') => ({ state: s, socket: s === 'none' || s === 'replay' ? '' : 'unix:///run/t.sock', filter })

describe('the agent over HTTP', () => {
  it('answers the filter while connected', async () => {
    const { agent, fetch } = agentWith(() => json(state('connected', "process_exec.process.binary == '/bin/sh'")))
    expect(await agent.filter()).toBe("process_exec.process.binary == '/bin/sh'")
    expect(new URL((fetch.mock.calls[0]?.[0] as Request).url).pathname).toBe('/api/v1/agent')
  })

  it('is not available in every other state, in the words of the contract', async () => {
    for (const s of ['none', 'connecting', 'reconnecting']) {
      const { agent } = agentWith(() => json(state(s)))
      const error = await agent.filter().catch((e: unknown) => e)
      expect(error).toBeInstanceOf(NotAvailableError)
      expect((error as NotAvailableError).area).toBe('agent')
      expect((error as NotAvailableError).why.heading).toBe('Not connected to Tetragon')
    }
    const { agent } = agentWith(() => json(state('replay')))
    const error = (await agent.filter().catch((e: unknown) => e)) as NotAvailableError
    expect(error.why.heading).toBe('This instance replays a recording')
  })

  it('posts the socket as JSON with the token', async () => {
    sessionStorage.setItem('ometsuke-token', TOKEN)
    const { agent, fetch } = agentWith(() => new Response(null, { status: 204 }))
    await agent.connect('unix:///var/run/tetragon/tetragon.sock')
    const request = fetch.mock.calls[0]?.[0] as Request
    expect(request.method).toBe('POST')
    expect(new URL(request.url).pathname).toBe('/api/v1/agent/connect')
    expect(request.headers.get('content-type')).toBe('application/json')
    expect(request.headers.get('Ometsuke-Token')).toBe(TOKEN)
    expect(await request.json()).toEqual({ socket: 'unix:///var/run/tetragon/tetragon.sock' })
    sessionStorage.clear()
  })

  it('rejects with the problem the server answered', async () => {
    sessionStorage.setItem('ometsuke-token', TOKEN)
    const problem = { status: 502, code: 'unavailable', title: 'Tetragon did not answer', detail: 'no socket at /run/t.sock: is Tetragon running?' }
    const { agent } = agentWith(() => json(problem, 502, 'application/problem+json'))
    const error = (await agent.connect('unix:///run/t.sock').catch((e: unknown) => e)) as ProblemError
    expect(error).toBeInstanceOf(ProblemError)
    expect(error.message).toBe('Tetragon did not answer')
    expect(error.problem.detail).toBe('no socket at /run/t.sock: is Tetragon running?')
    sessionStorage.clear()
  })

  it('sends nothing without a token', async () => {
    sessionStorage.clear()
    localStorage.clear()
    const { agent, fetch } = agentWith(() => new Response(null, { status: 204 }))
    await expect(agent.connect('unix:///run/t.sock')).rejects.toBeInstanceOf(MissingTokenError)
    expect(fetch).not.toHaveBeenCalled()
  })
})
