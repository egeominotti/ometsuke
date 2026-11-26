import { printable } from '@/domain/ids'

const protocols = new Map([['anthropic', 'Anthropic Messages'], ['openai-chat', 'OpenAI Chat Completions'], ['openai-responses', 'OpenAI Responses'],
  ['gemini', 'Gemini'], ['ollama', 'Ollama'], ['jev', 'jev'], ['liquid', 'Liquid AI']])

export function protocolName(value: string) { return protocols.get(value) ?? printable(value) }

export function words(raw: string) {
  const value = printable(raw).replace(/[-_]/gu, ' ')
  return value.charAt(0).toUpperCase() + value.slice(1)
}
