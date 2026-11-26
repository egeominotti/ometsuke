# Research notes: Tetragon and eBPF

The [v0.1.0 lab report](lab-validation-v0.1.0.md) records the host, access paths and direct observations from the integrated console.

Study notes taken before designing Ometsuke. They record what Tetragon and eBPF actually do, with the source of each claim, so design decisions rest on facts rather than memory.

The [defensive evaluation](defensive-evaluation.md) compares an incident-like program with an authorized maintenance job, tests the correlation rules and records a real DeepSeek assessment on synthetic evidence.

## Provenance

- **Tetragon source:** `cilium/tetragon`, branch `main`, commit `262aef5` (2026-11-24). The Helm chart and image at that commit are pinned to **1.8.0**.
- **Not the release tag.** A few features seen on `main` (gRPC TLS flags, `persist-grpc-policies`, deprecation of the Enable/Disable RPCs) were not confirmed in the `v1.8.0` tag.
- **Partial checkout.** Only `docs/content`, `api/v1/tetragon`, `bpf`, `examples`, `cmd/tetra`, `install` and some of `pkg/` were read. Claims that depend on code outside that set are marked *(inferred)*.
- **eBPF sources:** kernel documentation (docs.kernel.org), docs.ebpf.io, ebpf.io, kernel source on GitHub. Statements from memory are marked as such.
- **`v1.8.0` tag:** the claims that cite a `v1.8.0` path were read in the release source from the Go module cache (`github.com/cilium/tetragon@v1.8.0`), complete, on 2026-11-25.
- **A real agent:** `tetragon-events.md` §8 records what Tetragon v1.8.0 exported on a Debian 13 VM (kernel 6.12.118) on 2026-11-25.
- **Date of study:** 2026-11-25.

File paths in these notes are relative to the Tetragon repository root. `docs/…/` abbreviates `docs/content/en/docs/`.

## Refreshing these notes

To check a claim, or to redo the study for a newer Tetragon, read the source rather than relying on memory. A partial checkout is enough and takes about 25 MB:

```
git clone --depth 1 --filter=blob:none --sparse https://github.com/cilium/tetragon.git <dir>
git -C <dir> sparse-checkout set docs/content api/v1/tetragon bpf examples cmd/tetra pkg install
```

Add `--branch <tag>` to study a release instead of `main`. Put the checkout outside this repository. When a note changes, update the commit and date under Provenance, and keep the *(inferred)* markers honest.

## Files

| File | Contents |
|---|---|
| [tetragon-api.md](tetragon-api.md) | The gRPC API: methods, policy states and modes, event filters, event messages |
| [tetragon-events.md](tetragon-events.md) | Event types, process identity, the process cache, export and filtering, loss, trustworthiness |
| [tetragon-tracing-policy.md](tetragon-tracing-policy.md) | The TracingPolicy language: hooks, selectors, actions, enforcement, modes, validation |
| [tetragon-operations.md](tetragon-operations.md) | Installation, requirements, the gRPC server, the `tetra` CLI, configuration, metrics, threat model |
| [ebpf-fundamentals.md](ebpf-fundamentals.md) | eBPF execution model, attach points, blocking, data path, pitfalls, and how Tetragon's BPF code is organised |
| [decision-models.md](decision-models.md) | The two judges Ometsuke must support, jev and Liquid AI d1-ultra: the wire they share as their API references give it, how Ometsuke calls them, and what is unverified |

## Consequences for Ometsuke

| Finding | Consequence |
|---|---|
| The gRPC socket has no authentication; any client can add or remove policies | The UI is root-equivalent on the node. Keep it on the same host, over the Unix socket |
| Policies added over gRPC are lost on restart unless `--persist-grpc-policies` is set | Ometsuke must store policies itself and reload them, or enable that option |
| There is no validate command and no dry run; errors appear only at load time on the node | The UI can offer one: bundled JSON Schema, load in monitor mode, read per-hook status |
| Three policy modes, and counters for enforcement actions skipped in monitor mode | The monitor-then-enforce workflow is already supported by the API |
| Lost events are not marked in the stream, only in Prometheus metrics | The UI needs a data-loss indicator fed by metrics |
| Without Kubernetes an event carries only a container ID prefix, no name or image | Ometsuke must ask Docker for container name and image |
| `ancestors` is off by default; forked children have an `exec_id` that never appears in a `process_exec` event | Process-tree reconstruction needs care, and `--enable-ancestors` should be on |
| Hard in-kernel limits: 5 selectors per hook, 5 arguments, 3 actions, one hook type per policy | Only simple branches of the decision graph can be compiled into kernel policy |
| Docs and CRD schema disagree in several places (operator names, defaults) | AI-written policies must always be validated against the schema and a real load |
| A workload can flood events | Calls to jev and the LLM need a spending cap |
| Credentials are recorded at exec only; arguments are user-controlled; with root on the node no event is trustworthy | Each event should carry a trust level that the decision graph can use |
| `Sigkill` does not guarantee the in-flight operation is stopped | Blocking needs `Override`, which works only on syscalls and `security_*` functions |
| Syscall-entry hooks are bypassable (TOCTOU, `io_uring`) | Security policies should hook LSM or `security_*` functions |

## Open questions

- **`Override` on arm64.** Not confirmed to work. The development VM on an Apple Silicon Mac is arm64, so enforcement tests there may need another approach.
- **Release vs `main`.** Re-check the features listed under Provenance against the release actually installed.
- **Unread code.** The event cache, the ring-buffer reader and the userspace exec/exit handlers were outside the checkout.
- **Sizing.** The project publishes no CPU, memory or event-rate guidance. Measure it.
