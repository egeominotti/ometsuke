import { describe, expect, it } from 'vitest'
import {
  actionTone,
  actionWords,
  budgetWords,
  caseStatusLook,
  exitStatusWords,
  gapWords,
  headline,
  hookArgsLabel,
  lineageWords,
  lostWords,
  policyStandingLook,
} from './words'
import { severityLook, severityRank } from './severity'

describe('words', () => {
  it('names every gap and joins several with a semicolon', () => {
    expect(gapWords(['truncated'])).toBe('Arguments were truncated')
    expect(gapWords(['parent-missing'])).toBe('Parent not found in the process cache')
    expect(gapWords(['from-procfs'])).toBe('Read from procfs at startup, not observed')
    expect(gapWords(['process-unknown'])).toBe('Tetragon did not know this process')
    expect(gapWords(['read-error'])).toBe('Part of the entry could not be read')
    expect(gapWords(['truncated', 'read-error'])).toBe(
      'Arguments were truncated; Part of the entry could not be read',
    )
    expect(gapWords([])).toBe('')
  })

  it('says what the kernel did', () => {
    expect(actionWords('sigkill')).toBe('Killed the process')
    expect(actionWords('override')).toBe('Refused the operation')
    expect(actionWords('signal')).toBe('Sent the process a signal')
    expect(actionWords('post')).toBe('Recorded it')
    expect(actionWords('')).toBe('Recorded it')
  })

  it('colours only the actions that stopped something', () => {
    expect(actionTone('sigkill')).toBe('danger')
    expect(actionTone('override')).toBe('danger')
    expect(actionTone('signal')).toBe('danger')
    expect(actionTone('post')).toBeUndefined()
    expect(actionTone('')).toBeUndefined()
    expect(actionTone('teleport')).toBeUndefined()
  })

  it('writes the headline of an entry', () => {
    expect(headline('exec')).toBe('A program started')
    expect(headline('exit', '')).toBe('A process ended')
    expect(headline('kprobe', 'tcp_connect')).toBe('A kprobe event on tcp_connect')
    expect(headline('lsm')).toBe('A lsm event')
    expect(headline('lsm', '')).toBe('A lsm event')
  })

  it('labels the hook arguments', () => {
    expect(hookArgsLabel('tcp_connect')).toBe('Destination')
    expect(hookArgsLabel('security_file_open')).toBe('Arguments')
  })

  it('says whether a process descends from the first one', () => {
    expect(lineageWords(true)).toBe("Descends from the container's first process")
    expect(lineageWords(false)).toBe("Does not descend from the container's first process")
  })

  it('counts the steps below the first process only inside its lineage', () => {
    expect(lineageWords(true, 0)).toBe("The container's first process")
    expect(lineageWords(true, 1)).toBe("1 step below the container's first process")
    expect(lineageWords(true, 3)).toBe("3 steps below the container's first process")
    // A process started by docker exec is a root of its own in the tree, at any depth.
    expect(lineageWords(false, 0)).toBe("Does not descend from the container's first process")
    expect(lineageWords(false, 2)).toBe("Does not descend from the container's first process")
  })

  it('gives an exit code only for a process that exited without a signal', () => {
    expect(exitStatusWords({ exit_status: 127, exit_signal: '' })).toBe('127')
    expect(exitStatusWords({ exit_status: 0, exit_signal: '' })).toBe('0')
    expect(exitStatusWords({ exit_status: 0, exit_signal: 'SIGKILL' })).toBeUndefined()
    expect(exitStatusWords({ exit_status: null, exit_signal: '' })).toBeUndefined()
  })

  it('ranks severities as the contract orders them', () => {
    expect(['low', 'medium', 'high', 'critical'].map(severityRank)).toEqual([1, 2, 3, 4])
    expect(severityRank('urgent')).toBe(0)
  })

  it('looks up the tone of a severity', () => {
    expect(severityLook('critical')).toEqual({ tone: 'danger', filled: true })
    expect(severityLook('high')).toEqual({ tone: 'danger', filled: false })
    expect(severityLook('medium')).toEqual({ tone: 'warning', filled: false })
    expect(severityLook('low')).toEqual({ tone: 'info', filled: false })
  })

  it('unknown words pass through', () => {
    expect(gapWords(['novel'])).toBe('novel')
    expect(gapWords(['truncated', 'novel'])).toBe('Arguments were truncated; novel')
    expect(actionWords('teleport')).toBe('teleport')
    expect(headline('quantum', 'x')).toBe('A quantum event on x')
    expect(severityLook('urgent')).toEqual({ tone: 'info', filled: false })
  })

  it('names where a case stands, and an unknown or inherited status by its own word in the neutral tone', () => {
    expect(caseStatusLook('waiting')).toEqual({ words: 'Waiting for your seal', tone: 'warning' })
    expect(caseStatusLook('sealed')).toEqual({ words: 'Sealed', tone: 'info' })
    expect(caseStatusLook('escalated')).toEqual({ words: 'escalated', tone: 'info' })
    expect(caseStatusLook('toString')).toEqual({ words: 'toString', tone: 'info' })
    expect(caseStatusLook('__proto__')).toEqual({ words: '__proto__', tone: 'info' })
  })

  it('draws a policy standing as its tag: filled only while it enforces, an unknown one neutral', () => {
    expect(policyStandingLook('enforcing')).toEqual({ tone: 'success', filled: true })
    expect(policyStandingLook('watching')).toEqual({ tone: 'live', filled: false })
    expect(policyStandingLook('partly attached')).toEqual({ tone: 'warning', filled: false })
    expect(policyStandingLook('not loaded')).toEqual({ tone: 'danger', filled: false })
    expect(policyStandingLook('unproven')).toEqual({ tone: 'warning', filled: false })
    expect(policyStandingLook('retired')).toEqual({ tone: 'info', filled: false })
    expect(policyStandingLook('constructor')).toEqual({ tone: 'info', filled: false })
  })

  it('says what a stage lost, with the minute of its last loss in UTC', () => {
    expect(lostWords({ count: 0, at: null })).toBe('0')
    expect(lostWords({ count: 3, at: '2026-11-25T13:41:59.900Z' })).toBe('3 at 13:41')
    expect(lostWords({ count: 12480, at: '2026-11-25T23:30:00-01:00' })).toBe('12,480 at 00:30')
    expect(lostWords({ count: Number.NaN, at: null })).toBe('not known')
    expect(lostWords({ count: 1, at: 'later\u202e' })).toBe('1 at later⟨U+202E⟩')
  })

  it('says how much of the budget is used, honestly past the end and when it is no number', () => {
    expect(budgetWords(12)).toEqual({ used: '12% used', label: '12 percent of the daily budget used' })
    expect(budgetWords(0)).toEqual({ used: '0% used', label: '0 percent of the daily budget used' })
    expect(budgetWords(100)).toEqual({ used: '100% used', label: '100 percent of the daily budget used' })
    expect(budgetWords(12.6).used).toBe('13% used')
    expect(budgetWords(150)).toEqual({ used: 'over budget', label: 'More than the daily budget used', tone: 'warning' })
    for (const odd of [Number.NaN, Number.POSITIVE_INFINITY, -5]) {
      expect(budgetWords(odd)).toEqual({ used: 'not available', label: 'The share of the daily budget used is not available', tone: 'muted' })
    }
  })
})
