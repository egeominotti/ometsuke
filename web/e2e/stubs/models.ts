import { createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import { expect, test as binary } from '../binary.ts'
import { LAB } from '../paths.ts'

/** Both protocols are served by one loopback-only stub, with distinct dummy credentials. */
export const test = binary.extend<{ liveAgent: boolean }>({
  liveAgent: [false, { option: true }],
  replay: async ({ liveAgent }, provide) => {
    const stub = createServer((req, res) => {
      const chunks: Buffer[] = []
      req.on('data', (chunk: Buffer) => chunks.push(chunk))
      req.on('end', () => {
        res.setHeader('Content-Type', 'application/json')
        if (req.url === '/v1/systemone' && req.headers.authorization === 'Bearer test-judge') {
          res.end(JSON.stringify({ model: 'jev-1.14.0', answers: { q: { type: 'noul', noul: 0.94 } } }))
          return
        }
        if (req.url?.split('?')[0] === '/v1/messages' && req.headers['x-api-key'] === 'test-model') {
          const body = JSON.parse(Buffer.concat(chunks).toString('utf8')) as { output_config: { format: { schema: { properties: Record<string, unknown> } } } }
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
      await provide({ file: LAB, live: liveAgent, env: { TYPESAFE_BASE_URL: url, TYPESAFE_API_KEY: 'test-judge', ANTHROPIC_BASE_URL: url,
        ANTHROPIC_API_KEY: 'test-model', OMETSUKE_LLM_MODEL: 'test-model', OMETSUKE_JUDGE: 'jev' } })
    } finally {
      await new Promise<void>((ok) => stub.close(() => ok()))
    }
  },
})

export { expect }
