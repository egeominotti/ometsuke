import type { components } from '../generated/schema'

// Decision graphs. Fed by the decisions plan; editing a graph is requirement J-9, so nothing here
// changes one. Every word is the graph file's or the judge's: a screen prints it through printable().

/** One graph of the tabs (Graphs:31-38): its name, a note on its revision and use, and whether it is the one shown. */
export interface GraphTab {
  to: string
  name: string
  note: string
  selected: boolean
}

/** Where a step sends the event on an answer other than the onward one (Graphs:50-52). */
export interface GraphExit {
  when: string
  then: string
}

/** One step of the graph (Graphs:44-54), in the order the graph runs them. */
export interface GraphStep {
  /** The step's kind in the label style: `Read from the event`, `Judged by jev`. */
  kind: string
  question: string
  /** The rule or the predicate that answers it, as the graph file writes it. */
  rule: string
  /** The answer that carries the event on to the next step; empty on the action that ends the graph. */
  onward: string
  exits: GraphExit[]
  /** The step whose question the page shows below the graph. */
  selected: boolean
  /** The step is the action the graph ends in: a square mark and no line on. */
  action: boolean
}

/** The selected question and how it is judged (Graphs:59-86). */
export interface QuestionView {
  title: string
  /** The pinned judge and version: `judged by jev 1.13.0, pinned`. */
  judgeNote: string
  /** The proposition the judge is asked about, sent with the entries. */
  proposition: string
  /** The judges a graph may name, in the order the API sent them; `judge` is one of them. */
  judges: string[]
  judge: string
  /** The thresholds as the graph file writes them: no at or below `low`, yes at or above `high`. */
  low: string
  high: string
  /** What happens between the thresholds. */
  between: string
}

/** One answer of the selected question and how many events took it. */
export interface AnswerPart {
  label: string
  value: number
  tone: 'muted' | 'warning' | 'live'
}

/** How the selected question answered over a period (Graphs:88-100). */
export interface AnswersView {
  title: string
  /** How many events reached the question, as a sentence. */
  reached: string
  /** The share bar's name: `41 no, 6 uncertain, 11 yes`. */
  barLabel: string
  parts: AnswerPart[]
  note: string
}

/** The Decision graphs screen: the graphs, the one shown with its steps, and its selected question. */
export type GraphTopology = components['schemas']['GraphTopology']

export interface GraphsView {
  topology?: GraphTopology
  graphs: GraphTab[]
  /** What the shown graph is for. */
  intro: string
  steps: GraphStep[]
  question: QuestionView
  answers: AnswersView
}

export type GraphReplay = components['schemas']['GraphReplay']
export type GraphCompareRequest = components['schemas']['GraphCompareRequest']
export type GraphCompareResult = components['schemas']['GraphCompareResult']
export type GraphSource = components['schemas']['GraphSource']
export type GraphValidation = components['schemas']['GraphValidation']
export type GraphSaveResult = components['schemas']['GraphSaveResult']

export interface GraphsApi {
  replay(graph: string): Promise<GraphReplay>
  view(graph?: string): Promise<GraphsView>
  compare(request: GraphCompareRequest): Promise<GraphCompareResult>
  source(graph: string): Promise<GraphSource>
  validate(yaml: string): Promise<GraphValidation>
  save(graph: string, yaml: string, reason: string): Promise<GraphSaveResult>
}
