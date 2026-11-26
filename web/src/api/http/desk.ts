import type { components } from '../generated/schema'
import type { CaseStep, DeskApi } from '../pending/desk'
import { createApi } from './api'
import { unwrap } from './problem'
import { toSentence } from './sentence'

type Wire = components['schemas']

export function toCaseStep(step: Wire['CaseStep']): CaseStep {
  const base = { kind: step.kind, question: step.question, note: step.note }
  if (step.probability !== undefined) {
    if (step.low === undefined || step.high === undefined) throw new Error('A judged step is missing its thresholds.')
    return { ...base, probability: step.probability, low: step.low, high: step.high }
  }
  if (step.target !== undefined) return { ...base, target: step.target }
  return { ...base, answer: step.answer ?? '' }
}

function toAnswer(row: Wire['CaseAnswer']) {
  return { question: row.question, answer: toSentence(row.answer) }
}

export function createHttpDesk(deps: { fetch?: typeof fetch } = {}): DeskApi {
  const http = createApi((input, init) => (deps.fetch ?? globalThis.fetch)(input, init))
  function params(id: string) { return { path: { id } } }
  return {
    async overview() {
      const row = unwrap('decisions', await http.GET('/api/v1/decisions/overview'))
      return { clause: toSentence(row.clause), cases: row.cases }
    },
    async list() {
      const row = unwrap('decisions', await http.GET('/api/v1/decisions'))
      return { summary: toSentence(row.summary), waiting: row.waiting, sealed: row.sealed }
    },
    async case(id) {
      const row = unwrap('decisions', await http.GET('/api/v1/decisions/{id}', { params: params(id) }))
      return {
        id: row.id, label: row.label, status: row.status, severity: row.severity, openedAt: row.opened_at,
        container: row.container, host: row.host, title: row.title, command: row.command,
        explanation: toSentence(row.explanation), explanationNote: row.explanation_note,
        confidence: row.confidence, graph: row.graph, steps: row.steps.map(toCaseStep), backing: row.backing,
        evidence: row.evidence, evidenceNote: row.evidence_note,
        ask: { ...row.ask, answers: row.ask.answers.map(toAnswer) },
        seal: { note: row.seal.note, reasonDraft: row.seal.reason_draft, approveLabel: row.seal.approve_label, lineageTo: row.seal.lineage_to },
        canSeal: row.can_seal, ...(row.sealed !== undefined && { sealed: row.sealed }),
      }
    },
    async seal(id, verdict, reason) {
      const result = await http.POST('/api/v1/decisions/{id}/seal', { params: params(id), body: { verdict, reason } })
      if (result.response.status !== 204) unwrap('decisions', result)
    },
    async ask(id, question) {
      return toAnswer(unwrap(undefined, await http.POST('/api/v1/decisions/{id}/questions', { params: params(id), body: { question } })))
    },
    async forEntry(id) {
      const row = unwrap('decisions', await http.GET('/api/v1/entries/{id}/insight', { params: params(id) }))
      return {
        ...(row.title !== undefined && { title: row.title }),
        ...(row.explanation !== undefined && { explanation: toSentence(row.explanation) }),
        ...(row.ask_to !== undefined && { askTo: row.ask_to }),
        ...(row.case_to !== undefined && { caseTo: row.case_to }),
      }
    },
    async forProcess(execId) {
      const row = unwrap('decisions', await http.GET('/api/v1/insights/process', { params: { query: { exec_id: execId } } }))
      return {
        ...(row.case_label !== undefined && { caseLabel: row.case_label }),
        ...(row.case_to !== undefined && { caseTo: row.case_to }),
        ...(row.facts !== undefined && { facts: row.facts }),
      }
    },
  }
}
