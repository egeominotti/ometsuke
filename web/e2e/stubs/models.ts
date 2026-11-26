import { createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import { expect, test as binary } from '../binary.ts'
import { LAB } from '../paths.ts'

const anthropicKey = 'fixture-anthropic-credential'

/** Both protocols are served by one loopback-only stub, with distinct dummy credentials. */
export const test = binary.extend<{ liveAgent: boolean; firstRun: boolean; modelRecording: string; refusedQuestion: string; answerRequests: string[] }>({
  liveAgent: [false, { option: true }],
  firstRun: [false, { option: true }],
  modelRecording: [LAB, { option: true }],
  refusedQuestion: ['', { option: true }],
  // eslint-disable-next-line no-empty-pattern -- Playwright requires destructuring even when a fixture has no dependencies.
  answerRequests: async ({}, provide) => { await provide([]) },
  replay: async ({ liveAgent, firstRun, modelRecording, refusedQuestion, answerRequests }, provide) => {
    const stub = createServer((req, res) => {
      const chunks: Buffer[] = []
      req.on('data', (chunk: Buffer) => chunks.push(chunk))
      req.on('end', () => {
        res.setHeader('Content-Type', 'application/json')
        if (req.url === '/v1/systemone' && req.headers.authorization === 'Bearer test-judge') {
          res.end(JSON.stringify({ model: 'jev-1.14.0', answers: { q: { type: 'noul', noul: 0.94 } } }))
          return
        }
        if (req.url?.split('?')[0] === '/v1/messages' && req.headers['x-api-key'] === anthropicKey) {
          const request = Buffer.concat(chunks).toString('utf8')
          const body = JSON.parse(request) as { output_config: { format: { schema: { properties: Record<string, unknown> } } } }
          if (!('title' in body.output_config.format.schema.properties)) answerRequests.push(request)
          if (refusedQuestion && request.includes(refusedQuestion)) {
            res.writeHead(401).end(JSON.stringify({ type: 'error', error: { type: 'authentication_error', message: 'Synthetic provider failure' } }))
            return
          }
          const claims = [{ text: 'The first entry records a process.', refs: [1] }]
          const output = 'title' in body.output_config.format.schema.properties
            ? { title: 'A process was recorded in the container', reason: 'Review the recorded process.', claims } : { claims }
          res.end(JSON.stringify({ id: 'local-message', type: 'message', role: 'assistant', model: 'test-model', stop_reason: 'end_turn',
            content: [{ type: 'text', text: JSON.stringify(output) }], usage: { input_tokens: 8, output_tokens: 4 } }))
          return
        }
        res.writeHead(404).end()
      })
    })
    await new Promise<void>((ok, fail) => { stub.once('error', fail); stub.listen(0, '127.0.0.1', ok) })
    const url = 'http://127.0.0.1:' + String((stub.address() as AddressInfo).port)
    try {
      await provide({ file: modelRecording, live: liveAgent, firstRun, env: { TYPESAFE_BASE_URL: url, TYPESAFE_API_KEY: 'test-judge', ANTHROPIC_BASE_URL: url,
        ANTHROPIC_API_KEY: anthropicKey, OMETSUKE_LLM_MODEL: 'test-model', OMETSUKE_JUDGE: 'jev' } })
    } finally {
      await new Promise<void>((ok) => stub.close(() => ok()))
    }
  },
})

export { expect }
