import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { CopyButton, cx, Panel, Tag } from '@/components/Primitives'
import { IsometricScenarioStage } from './IsometricScenarioStage'
import { SCENARIOS_PART_1 } from './scenariosPart1'
import { SCENARIOS_PART_2 } from './scenariosPart2'
import { SCENARIOS_PART_3 } from './scenariosPart3'
import type { ScenarioDef } from './scenarioTypes'

export const ALL_SCENARIOS: ScenarioDef[] = [...SCENARIOS_PART_1, ...SCENARIOS_PART_2, ...SCENARIOS_PART_3]

export type ScenarioId = ScenarioDef['id']

export interface ScenarioSimulatorProps {
  initialScenario?: ScenarioId
  heading?: string
}

export function ScenarioSimulator({
  initialScenario = 'ai-prompt-injection',
  heading = 'Interactive Isometric Architecture Simulators',
}: ScenarioSimulatorProps) {
  const [scenarioId, setScenarioId] = useState<ScenarioId>(initialScenario)
  const [stepIdx, setStepIdx] = useState(0)
  const [playing, setPlaying] = useState(false)

  useEffect(() => {
    setScenarioId(initialScenario)
    setStepIdx(0)
    setPlaying(false)
  }, [initialScenario])

  const scenario = ALL_SCENARIOS.find((s) => s.id === scenarioId) ?? ALL_SCENARIOS[0]
  const step = scenario.steps[stepIdx] ?? scenario.steps[0]
  const total = scenario.steps.length

  useEffect(() => {
    if (!playing) return
    const timer = window.setInterval(() => {
      setStepIdx((cur) => {
        if (cur >= total - 1) {
          setPlaying(false)
          return cur
        }
        return cur + 1
      })
    }, 2800)
    return () => window.clearInterval(timer)
  }, [playing, total])

  const selectScenario = (id: ScenarioId) => {
    setScenarioId(id)
    setStepIdx(0)
    setPlaying(false)
  }

  const togglePlay = () => {
    if (!playing && stepIdx >= total - 1) setStepIdx(0)
    setPlaying((p) => !p)
  }

  return (
    <Panel ticks className="overflow-hidden">
      {/* Header & scenario selector */}
      <div className="flex flex-wrap items-start justify-between gap-[12px] border-b border-border bg-surface-sunken px-[18px] py-[14px]">
        <div className="space-y-[4px]">
          <div className="flex flex-wrap items-center gap-[8px]">
            <Tag tone="live">Visual Isometric Walkthrough</Tag>
            <Tag tone="info">{scenario.audience}</Tag>
          </div>
          <h2 className="m-0 font-display text-heading font-medium text-ink">{heading}</h2>
          <p className="m-0 font-mono text-code-sm text-ink">{scenario.title}</p>
          <p className="m-0 max-w-[78ch] text-caption text-ink-muted">{scenario.tagline}</p>
        </div>
        <Link
          to={scenario.docRoute}
          className="inline-flex h-[30px] items-center border border-border-strong bg-surface px-[10px] text-label uppercase tracking-[0.06em] text-ink hover:bg-surface-raised rounded-sm"
        >
          {scenario.docLabel} →
        </Link>
      </div>

      {/* Scenario tabs + playback controls */}
      <div className="flex flex-wrap items-center justify-between gap-[10px] border-b border-border bg-surface px-[18px] py-[10px]">
        <div className="flex flex-wrap gap-[6px]" role="tablist" aria-label="Architecture scenarios">
          {ALL_SCENARIOS.map((item, idx) => (
            <button
              key={item.id}
              type="button"
              role="tab"
              aria-selected={item.id === scenario.id}
              onClick={() => selectScenario(item.id)}
              className={cx(
                'inline-flex h-[30px] items-center gap-[6px] border px-[10px] text-label uppercase tracking-[0.06em] rounded-sm',
                item.id === scenario.id
                  ? 'border-live bg-surface-raised text-ink'
                  : 'border-border bg-transparent text-ink-muted hover:border-border-strong hover:text-ink',
              )}
            >
              <span className="font-mono text-[10px] text-live">0{idx + 1}</span>
              <span>{item.shortTitle}</span>
            </button>
          ))}
        </div>

        <div className="flex flex-wrap items-center gap-[6px]">
          <button
            type="button"
            onClick={togglePlay}
            className="h-[30px] bg-accent px-[12px] text-label font-semibold uppercase tracking-[0.06em] text-on-accent hover:opacity-90 rounded-sm"
          >
            {playing ? 'Pause' : stepIdx >= total - 1 ? 'Replay walkthrough' : 'Play walkthrough'}
          </button>
          <button
            type="button"
            disabled={stepIdx === 0}
            onClick={() => {
              setPlaying(false)
              setStepIdx((i) => Math.max(0, i - 1))
            }}
            className="h-[30px] border border-border-strong bg-transparent px-[10px] text-label uppercase tracking-[0.06em] text-ink disabled:opacity-40 rounded-sm"
          >
            ← Prev
          </button>
          <button
            type="button"
            disabled={stepIdx >= total - 1}
            onClick={() => {
              setPlaying(false)
              setStepIdx((i) => Math.min(total - 1, i + 1))
            }}
            className="h-[30px] border border-border-strong bg-transparent px-[10px] text-label uppercase tracking-[0.06em] text-ink disabled:opacity-40 rounded-sm"
          >
            Next →
          </button>
          <button
            type="button"
            onClick={() => {
              setPlaying(false)
              setStepIdx(0)
            }}
            className="h-[30px] border border-border bg-surface-sunken px-[10px] text-label uppercase tracking-[0.06em] text-ink-muted hover:text-ink rounded-sm"
          >
            Reset
          </button>
        </div>
      </div>

      {/* Main simulator body */}
      <div className="space-y-[14px] bg-bg p-[16px]">
        {/* Interactive 5-step progress rail */}
        <ol className="m-0 grid list-none grid-cols-1 gap-[6px] p-0 sm:grid-cols-5">
          {scenario.steps.map((s, idx) => {
            const active = idx === stepIdx
            const visited = idx < stepIdx
            return (
              <li key={s.index}>
                <button
                  type="button"
                  aria-current={active ? 'step' : undefined}
                  onClick={() => {
                    setPlaying(false)
                    setStepIdx(idx)
                  }}
                  className={cx(
                    'flex w-full items-center gap-[8px] border px-[10px] py-[7px] text-left transition-colors rounded-sm',
                    active
                      ? 'border-live bg-surface-raised text-ink'
                      : visited
                        ? 'border-border-strong bg-surface text-ink'
                        : 'border-border bg-surface-sunken text-ink-muted hover:border-border-strong hover:text-ink',
                  )}
                >
                  <span
                    className={cx(
                      'inline-flex h-[20px] w-[20px] shrink-0 items-center justify-center border font-mono text-[11px] font-semibold',
                      active
                        ? 'border-live bg-live text-(--figure-on-filled)'
                        : visited
                          ? 'border-success text-success'
                          : 'border-border-strong text-ink-muted',
                    )}
                  >
                    {s.index}
                  </span>
                  <span className="truncate font-mono text-code-sm">{s.label}</span>
                </button>
              </li>
            )
          })}
        </ol>

        {/* Isometric 3D architectural stage */}
        <IsometricScenarioStage step={step} scenarioTitle={scenario.title} />

        {/* Under-the-hood developer explanation & real artifact */}
        <div className="grid grid-cols-1 gap-[14px] lg:grid-cols-12">
          <div className="corner-ticks flex flex-col justify-between gap-[10px] border border-border bg-surface p-[16px] lg:col-span-6">
            <div className="space-y-[8px]">
              <div className="flex flex-wrap items-center gap-[8px]">
                <Tag tone={step.tone}>
                  Step {step.index} of {total} · {step.label}
                </Tag>
                <span className="font-mono text-code-sm text-ink-muted">{step.codeRef}</span>
              </div>
              <h3 className="m-0 text-title font-semibold text-ink">{step.title}</h3>
              <p className="m-0 text-body text-ink-muted">{step.summary}</p>
            </div>
            <div className="border-t border-border pt-[10px] text-caption text-ink">
              <span className="font-mono text-label uppercase text-live">Developer invariant · </span>
              {step.whyItMatters}
            </div>
          </div>

          <div className="flex flex-col border border-border bg-surface-sunken lg:col-span-6">
            <div className="flex items-center justify-between gap-[8px] border-b border-border bg-surface px-[12px] py-[7px]">
              <span className="font-mono text-label uppercase tracking-[0.06em] text-ink-muted">
                {step.artifactTitle}
              </span>
              <CopyButton text={step.artifactCode} label="Copy snippet" />
            </div>
            <pre
              tabIndex={0}
              aria-label={step.artifactTitle}
              className="m-0 flex-1 overflow-x-auto px-[14px] py-[12px] font-mono text-code-sm leading-[19px] text-ink focus:outline-none focus:ring-1 focus:ring-live"
            >
              <code>{step.artifactCode}</code>
            </pre>
          </div>
        </div>
      </div>
    </Panel>
  )
}
