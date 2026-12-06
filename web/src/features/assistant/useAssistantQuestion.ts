import { useEffect, useRef, useState, type FormEvent } from 'react'
import { ProblemError, type AssistRequest, type AssistResponse } from '@/api/client'
import { messageOf } from '@/api/hooks/loadable'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { useClient } from '@/api/provider'
import { printable } from '@/domain/ids'

export function useAssistantQuestion(context: Omit<AssistRequest, 'question'>) {
  const client = useClient()
  const access = useOperatorAccess()
  const busy = useRef(false)
  const mounted = useRef(true)
  const reqSeq = useRef(0)
  const [pending, setPending] = useState(false)
  const [question, setQuestion] = useState('')
  const [answer, setAnswer] = useState<{ response: AssistResponse; question: string }>()
  const [failure, setFailure] = useState<{ message: string; configuration: boolean }>()

  useEffect(() => {
    mounted.current = true
    return () => {
      mounted.current = false
    }
  }, [])

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!access.data || busy.current || !question.trim()) return
    const seq = ++reqSeq.current
    busy.current = true
    setPending(true)
    setFailure(undefined)
    setAnswer(undefined)
    try {
      const text = question.trim()
      const response = await client.assist({ ...context, question: text })
      if (!mounted.current || seq !== reqSeq.current) return
      setAnswer({ response, question: text })
    } catch (error) {
      if (!mounted.current || seq !== reqSeq.current) return
      if (error instanceof ProblemError && error.problem.status === 403) void access.refetch()
      setFailure({
        message: printable(error instanceof ProblemError && error.problem.detail ? error.problem.detail : messageOf(error)),
        configuration: error instanceof ProblemError && ['not_configured', 'budget_exhausted'].includes(error.problem.code ?? ''),
      })
    } finally {
      if (seq === reqSeq.current) {
        busy.current = false
        if (mounted.current) setPending(false)
      }
    }
  }

  return { access, pending, question, setQuestion, answer, failure, submit }
}
