/**
 * Instant client-side eBPF / Tetragon v1.8.0 safety linter for Policy Studio.
 * Flags common verifier limits, fail-open selectors, and Hard Rule #4 violations
 * before the operator runs full server-side schema verification.
 */

export interface PolicyLint {
  severity: 'error' | 'warning'
  line?: number
  rule: string
  message: string
}

export function lintTracingPolicyYAML(yaml: string): PolicyLint[] {
  const trimmed = yaml.trim()
  if (trimmed === '') return []
  const lines = yaml.split(/\r?\n/)
  const lints: PolicyLint[] = []

  const findLine = (re: RegExp): number | undefined => {
    const idx = lines.findIndex((l) => re.test(l))
    return idx >= 0 ? idx + 1 : undefined
  }

  // 1. Hard Rule #4: Always load in monitor mode first.
  const enforceLine = findLine(/policy-mode:\s*["']?enforce["']?/u)
  if (enforceLine !== undefined) {
    lints.push({
      severity: 'error',
      line: enforceLine,
      rule: 'monitor-first',
      message: 'Hard Rule #4: Policies must load with metadata.annotations["policy-mode"]: "monitor" first.',
    })
  }

  // 2. Tetragon v1.8.0 quirk: Override on security_* kprobe requires disable-kprobe-multi: "1".
  const hasSecurityKprobe = /call:\s*["']?security_/u.test(yaml)
  const hasOverride = /action:\s*["']?Override["']?/u.test(yaml)
  const hasDisableMulti = /disable-kprobe-multi:\s*["']?1["']?/u.test(yaml)
  if (hasSecurityKprobe && hasOverride && !hasDisableMulti) {
    lints.push({
      severity: 'error',
      line: findLine(/action:\s*["']?Override["']?/u),
      rule: 'kprobe-multi-override',
      message: 'Tetragon v1.8.0: Override on security_* kprobes fails silently unless metadata.annotations["disable-kprobe-multi"] = "1".',
    })
  }

  // 3. eBPF verifier limit: max 5 selectors per kprobe/lsmhook.
  const selectorCount = (yaml.match(/^\s*-\s+match(PIDs|Args|Binaries|Capabilities|Namespaces|Actions):/gmu) ?? []).length
  if (selectorCount > 5) {
    lints.push({
      severity: 'warning',
      rule: 'ebpf-selector-limit',
      message: `Detected ${String(selectorCount)} selector blocks; Tetragon eBPF verifier supports at most 5 selectors per hook.`,
    })
  }

  // 4. syscall: true on internal kernel symbol (non-sys_*).
  for (let i = 0; i < lines.length; i++) {
    const m = /^\s*(?:-\s*)?call:\s*["']?([a-zA-Z0-9_]+)["']?/u.exec(lines[i] ?? '')
    if (m) {
      const sym = m[1] ?? ''
      const nextChunk = lines.slice(i, i + 4).join('\n')
      if (!sym.startsWith('sys_') && /^\s*syscall:\s*true/mu.test(nextChunk)) {
        lints.push({
          severity: 'error',
          line: i + 1,
          rule: 'syscall-flag',
          message: `Kernel symbol "${sym}" is not a syscall entrypoint; set syscall: false.`,
        })
      }
    }
  }

  // 5. NotIn operator fail-open warning.
  const notInLine = findLine(/operator:\s*["']?NotIn["']?/u)
  if (notInLine !== undefined) {
    lints.push({
      severity: 'warning',
      line: notInLine,
      rule: 'notin-fail-open',
      message: 'Operator NotIn matches empty/unresolved strings; verify allowlists use explicit matchBinaries + NoPost.',
    })
  }

  return lints
}

export interface StudioTemplate {
  id: string
  label: string
  yaml: string
}

export const STUDIO_TEMPLATES: StudioTemplate[] = [
  {
    id: 'ai-cred-watch',
    label: 'AI-Agent Credential Read (monitor)',
    yaml: `apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata:
  name: custom-ai-credential-watch
  annotations:
    policy-mode: monitor
spec:
  kprobes:
    - call: security_file_open
      syscall: false
      args:
        - index: 0
          type: file
      selectors:
        - matchArgs:
            - index: 0
              operator: Prefix
              values:
                - /root/.ssh/
                - /root/.aws/
`,
  },
  {
    id: 'memfd-exec-watch',
    label: 'Fileless memfd_create Exec (monitor)',
    yaml: `apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata:
  name: custom-fileless-memfd-watch
  annotations:
    policy-mode: monitor
spec:
  kprobes:
    - call: sys_memfd_create
      syscall: true
      args:
        - index: 0
          type: string
`,
  },
  {
    id: 'lsm-override-safe',
    label: 'Kprobe Security Hook + Safe Override Skeleton (monitor)',
    yaml: `apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata:
  name: custom-security-override-watch
  annotations:
    policy-mode: monitor
    disable-kprobe-multi: "1"
spec:
  kprobes:
    - call: security_file_open
      syscall: false
      return: true
      args:
        - index: 0
          type: file
      returnArg:
        index: 0
        type: int
      selectors:
        - matchArgs:
            - index: 0
              operator: Equal
              values:
                - /etc/shadow
          matchActions:
            - action: Override
              argError: -1
`,
  },
]
