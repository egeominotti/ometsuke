# Architecture: domain

Domain packages import only the Go standard library and sibling domain packages. All business rules, security invariants, and DFIR classifiers live here so handlers, MCP tools, and the web console never re-implement logic. [Architecture overview](README.md)

## Core runtime security packages

- **`ledger`:** `Entry`, `Kind`, `Severity` (single classification function from policy tags and kernel actions), `Gap` (truncated args, missing parents, unknown process), `ProcessRef`, `Lineage` (keyed by exec ID, never PID), `Container`, `Query`, threat signals, and `BuildIncidentTimelines` (chronological MITRE ATT&CK kill-chain correlation per workload).
- **`decision`:** `Thresholds` (`0 <= No < Yes <= 1`), `Graph` (`NewGraph` validates acyclicity, reachability, exits, and exact judge pins), `Step` (`read`, `judged`, `investigated`, `check`, `action`), `Route` (multiplicative confidence), and `Walk` (shared across live, replay, and comparative replay). [Decision graph specification](../decision-graph.md)
- **`casework`:** `Case` lifecycle (`waiting` → `sealed` via `Case.SealWith`, producing an audit record), and `Explanation` (`NewExplanation` enforces bounded claims and valid entry citations).
- **`policy`:** `Mode` (`watch`, `watch-only`, `enforce`), `Standing`, `Proof` (`SameLoad`, `CanEnforce` requiring verified watch load, all hooks attached, and enforcing action), `NewLoad`, and `NewModeChange` requiring an explicit operator seal.
- **`audit`:** Immutable `Record`, `NewSeal`, `Sealed`, `ByOmetsuke`, actor kind (`operator`, `ometsuke`, `agent`), and reason provenance (`written`, `draft-accepted`, `draft-edited`).
- **`disclosure`:** `Redact`, `Screen`, and `NewDocument` bound, redact credentials, detect prompt injection, and fence every event-derived string as untrusted data prior to any external judge, LLM, or MCP output.
- **`budget` & `health`:** UTC daily spend reservations (`Day.Reserve`, microdollar `Price.Cost`), kernel capability models, and stage-separated loss counters (`Delta`, `AddLossCounts`).

## Observability, hardening and DFIR packages

- **`hardening`:** Evaluates live Linux CIS/KSPP sysctl and LSM controls (`kptr_restrict`, `dmesg_restrict`, `yama.ptrace_scope`, `unprivileged_bpf_disabled`, `bpf_jit_harden`, `kexec_load_disabled`, `modules_disabled`, `io_uring_disabled`, `kernel_lockdown`, etc.) into hardened, exposed, and unavailable states.
- **`kernelmap`:** Classifies Ring 0 kernel threads (`core`, `scheduler`, `workqueue`, `irq`, `rcu`, `memory`, `storage`, `network`) and Ring 3 roles (`security`, `runtime`, `container`, `system`, `user`), and enriches snapshots with live Tetragon eBPF hook bridges (`EnrichWithLedger`).
- **`firewallmap`:** Classifies outbound destinations (`cloud-imds`, `c2-stratum`, `ssh-lateral`, `external`, `private-lan`, `loopback`), deduplicates server-side accepted halves of listening sockets, and derives per-flow verdicts (`blocked`, `flagged`, `observed`, `allowed`) and workload gate summaries.
- **`memmap`:** Read-only per-process virtual memory forensics (`ClassifyRegion`, `AnalyzeProcess`, `AnalyzeProcessArtifacts`, `BuildHostOverview`). Detects W^X violations (`rwx`), fileless `memfd` mappings, anonymous executable maps, executable heap/stack, unlinked `(deleted)` executables/libraries, `/tmp` `.so` loads, suspicious open FDs (`/etc/shadow`, `docker.sock`, memfd, deleted files), container host-namespace sharing against PID 1, and privileged capabilities without Seccomp/NoNewPrivs.
- **`forensics`:** Host-wide DFIR sweep (`DecodeKernelTaint` for Linux taint bits 0–17, `ClassifyPersistence`, `ClassifySUID` against GTFOBins and temp paths, `BuildSweepReport` with SHA-256 chain-of-custody digest) and multi-pillar IOC hunting (`RunIOCScan` across ledger, memory, network, persistence, and SUID artifacts).

## Control-plane, fleet and catalog packages

- **`catalog`:** Typed domain metadata for curated TracingPolicies, starter packs, and decision graph templates.
- **`proposal`:** Non-enforcing agent policy drafts (`Unproven`, isolated from managed `kept_policies`) and case recommendations.
- **`action`:** Validated operator-sealed response actions (`kill-process`, `isolate-container`), explicitly refusing PID 1 and kernel threads.
- **`alert`, `defense`, `egress`:** Alert routing rules and delivery receipts, autonomous directory watch profiles, and cgroup v2 workload egress allowlist/trial/enforcement state machines.
- **`auth`, `fleet`:** OIDC/token identity models, RBAC roles (`viewer`, `operator`, `admin`), and managed fleet node desired-policy state.
- **`errs`:** Canonical domain errors (`ErrNotFound`, `ErrInvalid`, `ErrConflict`, `ErrSealRequired`, `ErrBudgetExhausted`) mapped once to HTTP problem documents and MCP errors.
