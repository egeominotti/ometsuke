import type { GraphsApi } from '../pending/graphs'
import { createApi } from './api'
import { unwrap } from './problem'

export function createHttpGraphs(deps: { fetch?: typeof fetch } = {}): GraphsApi {
  const http = createApi((input, init) => (deps.fetch ?? globalThis.fetch)(input, init))
  return {
    async replay(graph) {
      return unwrap('graphs', await http.GET('/api/v1/graphs/{name}/replay', { params: { path: { name: graph } } }))
    },
    async view(graph) {
      const row = unwrap('graphs', await http.GET('/api/v1/graphs', { params: { query: graph ? { graph } : {} } }))
      const { judge_note, ...question } = row.question
      const { bar_label, ...answers } = row.answers
      return {
        ...(row.topology && { topology: row.topology }),
        graphs: row.graphs, intro: row.intro, steps: row.steps,
        question: { ...question, judgeNote: judge_note },
        answers: { ...answers, barLabel: bar_label },
      }
    },
  }
}
