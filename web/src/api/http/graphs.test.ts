import { expect, it } from 'vitest'
import { createHttpGraphs } from './graphs'

it('sends the chosen graph and maps the question and seven-day answer readings', async () => {
  let selected: string | null = null
  const api = createHttpGraphs({ fetch: (input) => {
    selected = new URL(new Request(input).url).searchParams.get('graph')
    return Promise.resolve(Response.json({ graphs: [], intro: '', steps: [], question: { title: 'Q', judge_note: 'Pinned', judges: [], judge: '', low: '', high: '', between: '', proposition: '' }, answers: { title: 'A', reached: '3', bar_label: '2 yes', parts: [], note: '' } }))
  } })
  const view = await api.view('exec-in-container')
  expect(selected).toBe('exec-in-container')
  expect(view.question.judgeNote).toBe('Pinned')
  expect(view.answers.barLabel).toBe('2 yes')
})
