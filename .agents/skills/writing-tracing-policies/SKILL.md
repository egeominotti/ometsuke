---
name: writing-tracing-policies
description: Use when writing, generating, reviewing or fixing a Tetragon TracingPolicy (kprobes, lsmhooks, selectors, Sigkill or Override actions), or when a policy fails to load, shows partially_enabled, or blocks nothing after switching to enforce.
---

# Writing Tetragon TracingPolicies

## Overview

A policy is unproven until it has loaded on a Linux kernel. Schema-valid YAML can still be rejected at load, or load and block nothing. Pick the hook by what must be stopped, start in monitor mode, and prove the policy with its counters.

## Decisions

| Need | Do |
|---|---|
| Block an operation | `Override` with `argError` on a `security_*` kprobe or an LSM hook. `Sigkill` alone kills the process, but the operation may still complete |
| `Override` on `security_*` | Add option `disable-kprobe-multi: "1"`, or the load is rejected |
| `Override` anywhere else | Allowed only on syscalls (`syscall: true`); any other function is rejected |
| Catch file writes | `security_file_permission`, argument 1 is the mask (`2` write, `4` read). Add truncate, writable mmap and rename hooks when replacing the file matters |
| Allow only some binaries | First selector: `matchBinaries` `In` plus `NoPost`. Second selector: block, with no `matchBinaries`. `NotIn` never matches a process whose binary is unknown, so it fails open |
| Two hook types | Two policies. One hook-type section per policy |
| Standalone host | No `podSelector`, `containerSelector` or `matchWorkloads`; they fail outside Kubernetes |

## Always

- Write `syscall:` explicitly on every kprobe; docs and schema disagree on the default.
- Set option `policy-mode: monitor`.
- Stay inside the limits: 5 selectors per hook, 5 arguments plus data, 3 actions per selector, one `matchBinaries` entry per selector.
- Only the first matching selector's actions run. Order selectors accordingly.
- Take operator and field names from the schema, not the docs: `NotSportPriv`, `SubStringIgnCase`, `matchReturnArgs`, `matchCEL`.
- Do not inspect user pointers at syscall entry; they can be rewritten after the check, and `io_uring` skips the hook.

## Prove it

1. **Schema.** Validate against `pkg/tracingpolicy/schemas/tracingpolicy-cilium.io.json` from the Tetragon tag in use. There is no `tetra` validate command and no dry run.
2. **Load in monitor.** `tetra tracingpolicy add --mode monitor <file>`
3. **Read the status.** `tetra tracingpolicy list -o json`: state enabled, no error, every hook loaded. `partially_enabled` is a coverage gap unless that hook has `ignore.callNotFound` on purpose.
4. **Trigger it.** Run cases that must match and cases that must not, watching `tetra getevents --policy-names <name>`. In monitor mode the operations really happen, so use harmless commands.
5. **Read the counters.** Monitor counters rise; enforce counters stay at zero.
6. **Enforce only with explicit human approval.** `tetra tracingpolicy set-mode <name> enforce`, then repeat step 4.

## Report

Say which of steps 1–6 you actually ran. A policy that has not loaded on Linux is labelled UNPROVEN. List the bypasses you know it does not cover.

Details and sources are in `docs/research/tetragon-tracing-policy.md`. Check anything not covered here against the Tetragon source at the version in use.
