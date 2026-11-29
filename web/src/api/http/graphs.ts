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
    async compare(body) {
      return unwrap('graphs', await http.POST('/api/v1/graphs/compare', { body }))
    },
    async source(graph) {
      return unwrap('graphs', await http.GET('/api/v1/graphs/{name}/source', { params: { path: { name: graph } } }))
    },
    async validate(yaml) {
      return unwrap('graphs', await http.POST('/api/v1/graphs/validate', { body: { yaml } }))
    },
    async save(graph, yaml, reason) {
      return unwrap('graphs', await http.PUT('/api/v1/graphs/{name}', { params: { path: { name: graph } }, body: { yaml, reason } }))
    },
  }
}
