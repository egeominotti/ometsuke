import { describe, expect, it } from 'vitest'
import { STUDIO_TEMPLATES, lintTracingPolicyYAML } from './policyLints'

describe('Policy Studio eBPF safety linter', () => {
  it('flags monitor-first, Override without disable-kprobe-multi, syscall mismatch, and NotIn', () => {
    const bad = `apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata:
  name: bad-policy
spec:
  options:
    - name: policy-mode
      value: enforce
  kprobes:
    - call: security_file_open
      syscall: true
      selectors:
        - matchArgs:
            - index: 0
              operator: NotIn
              values: ["/etc/hosts"]
          matchActions:
            - action: Override
              argError: -1
`
    const lints = lintTracingPolicyYAML(bad)
    const rules = lints.map((l) => l.rule)
    expect(rules).toContain('monitor-first')
    expect(rules).toContain('kprobe-multi-override')
    expect(rules).toContain('syscall-flag')
    expect(rules).toContain('notin-fail-open')
  })

  it('produces zero lint errors on all built-in Policy Studio templates', () => {
    for (const tpl of STUDIO_TEMPLATES) {
      const lints = lintTracingPolicyYAML(tpl.yaml)
      expect(lints.filter((l) => l.severity === 'error')).toEqual([])
    }
  })
})
