# Tetragon deployment, configuration and operations

The [November integration run](lab-validation-v0.1.0.md) also exercised a bounded post-start wait for socket ownership, the metrics endpoint and automatic reconnection after a service restart.

Source: Tetragon `main` at `262aef5`, Helm chart 1.8.0. `pkg/defaults` and `cmd/tetragon` were not read, so default constants, the init-info file path, the socket permissions in code, policy-directory watching and the dual gRPC listener are unverified in code. The lab paragraph of section 6 was run on the lab VM and read in the source at tag `v1.8.0` on 2026-11-25.

## 1. Installation modes

**Kubernetes** (`docs/…/installation/kubernetes.md`, `install/kubernetes/tetragon/templates/`)

- `helm install tetragon cilium/tetragon -n kube-system`.
- DaemonSet `tetragon` with two containers: `tetragon` and an `export-stdout` sidecar that tails the JSON log.
- Deployment `tetragon-operator`, non-root, 1 replica.
- CRDs: `TracingPolicy`, `TracingPolicyNamespaced`, `PodInfo`.
- Optional `tetragon-rthooks` DaemonSet, off by default.
- Configuration is the ConfigMap `tetragon-config`, mounted at `/etc/tetragon/tetragon.conf.d/`.
- `hostNetwork: true`. The only Service exposes metrics; **there is no gRPC Service**.

**Container** (`docs/…/installation/container.md`)

```
docker run --name tetragon --rm -d --pid=host --cgroupns=host --privileged \
  -v /sys/kernel/btf/vmlinux:/var/lib/tetragon/btf quay.io/cilium/tetragon:<version>
```

Optional mounts: `/sys/kernel`, `/etc/tetragon`, `/var/log/tetragon`. Configure with trailing arguments, `TETRAGON_<FLAG>` environment variables, or mounted drop-in files.

**Package / systemd** (`docs/…/installation/package.md`, `install/linux-tarball/`)

- `install.sh` puts `tetragon` and `tetra` in `/usr/local/bin` and the BPF objects in `/usr/local/lib/tetragon/bpf/`.
- Unit `/usr/lib/systemd/system/tetragon.service`, running as root.
- Creates `/etc/tetragon/tetragon.conf.d/` and `/etc/tetragon/tetragon.tp.d/`.

**Windows:** an install based on eBPF for Windows exists (`install/windows/README.md`).

**Defaults**

| Item | Compiled default | Helm / tarball |
|---|---|---|
| gRPC | `localhost:54321` | `unix:///var/run/tetragon/tetragon.sock` |
| Policy directory | `/etc/tetragon/tetragon.tp.d/` | same |
| JSON export | disabled | `/var/log/tetragon/tetragon.log`, mode 600 |
| BPF pins | `/sys/fs/bpf/tetragon` | same |
| BPF objects | `/var/lib/tetragon/` | tarball: `/usr/local/lib/tetragon/bpf/` |
| Metrics | disabled | Helm `:2112/metrics`, operator `:2113` |
| Health (gRPC) | `:6789` | same |
| gops / pprof | disabled | when enabled: `localhost:8118` / `localhost:6060` |

Configuration precedence, highest first: `--config-dir`, `/etc/tetragon/tetragon.conf.d/*`, `/etc/tetragon/tetragon.yaml`, then the drop-in directories under `/usr/local/lib/tetragon/` and `/usr/lib/tetragon/`. Each drop-in is one file per flag.

## 2. Requirements (`docs/…/installation/faq.md`)

- **Kernel:** 4.19 or later; tested on 4.19, 5.4, 5.10, 5.15 and bpf-next. Not every feature works on old kernels. arm64 needs 5.10 or later for full function.
- **Kernel configuration:** `CONFIG_BPF`, `BPF_SYSCALL`, `BPF_JIT`, `BPF_JIT_DEFAULT_ON`, `BPF_EVENTS`, `FTRACE_SYSCALLS`, `DEBUG_INFO_BTF`, `DEBUG_INFO_BTF_MODULES`, `BPF_KPROBE_OVERRIDE` (for enforcement), plus the cgroup options.
- **BTF is mandatory.** The agent looks in `/sys/kernel/btf/vmlinux`, then `/var/lib/tetragon/btf`, then `--btf`; without it startup is fatal.
- **Kernel lockdown** in confidentiality mode makes BPF loading fail.
- **Architectures:** amd64 and arm64.
- **Privileges:**
  - Helm: not privileged; drops all capabilities and adds `SYS_ADMIN`, `SYS_PTRACE`, `SYS_RESOURCE`, `DAC_OVERRIDE`, `SYSLOG`.
  - Docker: `--privileged`.
  - systemd: root.
- **Container runtime integration:**
  - `enable-k8s-api` gives pod association.
  - `enable-cri` with `cri-endpoint`, plus `enable-cgidmap`, resolves pods by cgroup ID.
  - Runtime hooks (`tetragon-oci-hook`, via CRI-O hooks or containerd NRI) set up filter state before a container starts (`docs/…/concepts/runtime-hooks.md`).
  - `enable-policy-filter` is required for namespace and pod-label filtering.

## 3. The gRPC server

- **Address:** `--server-address` takes `unix://<absolute path>` or `host:port`; empty disables the server (`pkg/server/addr.go`, `pkg/option/flags.go`).
- **Authentication: none in the API.** `pkg/server/server.go` has no authorization checks *(inferred from reading it)*, so any client that connects can add, delete or configure policies, change the log level and trigger runtime hooks.
- **Unix socket:** mode `0660`, restricted to the agent's user and group (`docs/…/threat-model/_index.md`).
- **TLS / mTLS:** TCP only, via `--server-tls-cert-file`, `--server-tls-key-file`, `--server-tls-require-client-cert`, `--server-tls-client-ca-files`. Certificates reload without restart (`docs/…/installation/grpc-tls.md`).
- **Documented warnings:**
  - TCP without client verification "allows unprivileged users with network access to modify Tetragon's configuration".
  - The threat model calls network gRPC "generally unsuitable for production environments unless robust authentication is implemented" and recommends the Unix socket.
- **Reaching it remotely** *(inferred)*: with no gRPC Service and host networking, a remote UI must reach each node's agent separately, through a node-local proxy on the socket or TCP with mTLS.
- **Per-listener queue:** each `GetEvents` listener has a queue of `event-queue-size` (10000); overflow is dropped and counted in `tetragon_notify_overflowed_events_total`.

## 4. The `tetra` CLI (from `cmd/tetra/`)

Global flags: `--server-address`, `--timeout`, `--retries`, `--max-recv-size`, and TLS client flags.

| Command | Purpose |
|---|---|
| `getevents` | Stream events. Output `-o json\|compact`; filters `--event-types`, `--namespace`, `--process`, `--pod`, `--host`, `--policy-names`, `--cel-expression`; field selection `--include-fields`, `--exclude-fields`; `--reconnect` |
| `tracingpolicy add <yaml> [--mode] [--domain]` | Load a policy |
| `tracingpolicy delete <name>` | Unload a policy |
| `tracingpolicy enable` / `disable <name>` | Toggle a loaded policy |
| `tracingpolicy set-mode <name> <mode>` | Switch between enforce and monitor |
| `tracingpolicy list [-o text\|json]` | ID, name, domain, state, namespace, sensors, kernel memory, mode, action counters |
| `tracingpolicy domains` | List policy domains |
| `tracingpolicy modify <yaml> --mode` | Rewrite a YAML file locally |
| `tracingpolicy generate …` | Emit policy YAML: `empty`, `all-syscalls`, `all-syscalls-list`, `ftrace-list`, `uprobes`, `usdts` |
| `status` | Health |
| `info` | Agent information as JSON |
| `version` | CLI and server versions |
| `loglevel get\|set` | Read or change the log level at runtime |
| `eventlog get\|set` | Export-file rotation at runtime |
| `bugtool` | Debug archive |
| `probe`, `probe config` | Runtime BPF feature probe; kernel configuration check |
| `cri version\|cgroup_path` | Query the container runtime |
| `explain RESOURCE[.FIELD]` | CRD field documentation |
| `policytest list\|dump-policy\|run\|run-multi` | Policy tests |
| `debug progs\|maps\|dump …\|enable-stats` (hidden) | BPF program overhead, map memory, map and cache dumps |

- `sensors …` is deprecated.
- **Node-only commands** *(inferred)*: `bugtool`, `probe`, `debug progs|maps`, and most of `debug dump` read host BPF state directly and are not gRPC calls.
- **macOS build:** only the base commands, `tracingpolicy` and `loglevel`.

## 5. Daemon configuration (`pkg/option/flags.go`)

- **Export:** `export-filename`, `export-file-max-size-mb` (10), `export-file-rotation-interval`, `export-file-max-backups` (5), `export-file-compress`, `export-file-perm`, `export-rate-limit` (per minute), `export-allowlist`, `export-denylist`, `field-filters`, `redaction-filters`.
- **Caches and buffers:** `process-cache-size` (65536), `process-cache-gc-interval`, `data-cache-size` (1024), `event-queue-size` (10000), `rb-size`, `rb-size-total`, `rb-queue-size` (65535), `use-perf-ring-buffer`, `execve-map-entries`, `event-cache-retries`, `event-cache-retry-delay`.
- **Enrichment:** `enable-process-cred`, `enable-process-ns`, `enable-ancestors`, `enable-process-environment-variables`, `enable-pod-annotations`, `username-metadata`, `cluster-name`.
- **Kubernetes:** `enable-k8s-api`, `enable-policy-filter`, `enable-tracing-policy-crd`, `enable-pod-info`, `enable-cri`, `enable-cgidmap`.
- **Policy:** `tracing-policy`, `tracing-policy-dir`, `keep-sensors-on-exit`, `release-pinned-bpf`, `persist-grpc-policies`, `persist-grpc-policies-dir`.
- **Throttling:** `cgroup-rate` as `events,interval`; exec and exit only.
- **Observability:** `metrics-server`, `enable-event-metrics`, `metrics-label-filter`, `enable-msg-handling-latency`, `health-server-address`, `gops-address`, `pprof-address`, `log-level`, `log-format`.
- **Changeable at runtime** (all over gRPC): log level, export rotation, policy add/delete/enable/disable/mode, TLS file reload.
- **Everything else needs a restart.**

## 6. Observing Tetragon itself

Metrics (`docs/…/reference/metrics.md`):

- **Events:** `tetragon_events_total`, `tetragon_policy_events_total`, `tetragon_syscalls_total`.
- **Loss:** `tetragon_observer_ringbuf_events_lost_total`, `tetragon_observer_ringbuf_queue_events_lost_total`, `tetragon_bpf_missed_events_total`, `tetragon_missed_prog_probes_total`, `tetragon_missed_link_probes_total`, `tetragon_notify_overflowed_events_total`, `tetragon_export_ratelimit_events_dropped_total`, `tetragon_events_export_failed_total`.
- **Errors:** `tetragon_errors_total`, `tetragon_handler_errors_total`, `tetragon_bpf_error_metrics_total`, `tetragon_watcher_errors_total`.
- **Policy:** `tetragon_tracingpolicy_loaded{state}`, `tetragon_tracingpolicy_kernel_memory_bytes`, `tetragon_tracingpolicy_selector_actions_total`.
- **Caches and maps:** `tetragon_process_cache_size`, `tetragon_process_cache_capacity`, `tetragon_process_cache_evictions_total`, `tetragon_process_cache_misses_total`, `tetragon_event_cache_*`, `tetragon_map_entries`, `tetragon_map_capacity`.
- **Overhead:** `tetragon_overhead_program_runs_total`, `tetragon_overhead_program_seconds_total`; these need `kernel.bpf_stats_enabled=1`.
- **Other:** `tetragon_handling_latency`, `tetragon_cgroup_rate_total`, `tetragon_build_info`.

**On the lab VM** (Tetragon v1.8.0 from the tarball, Debian 13, run on 2026-11-25): the server is off until the drop-in `/etc/tetragon/tetragon.conf.d/metrics-server` holds an address (`localhost:2112`, then `systemctl restart tetragon`); it then serves `http://localhost:2112/metrics` in the text format. The lab keeps it on. The names Ometsuke reads, all present in the scrape and unlabelled unless noted: `tetragon_observer_ringbuf_events_received_total`, `…_events_lost_total`, `…_queue_events_received_total`, `…_queue_events_lost_total`, `tetragon_events_missing_process_info_total`, `tetragon_notify_overflowed_events_total`, `tetragon_process_cache_size`, `…_capacity` (65,536), `…_evictions_total`, and `tetragon_build_info{version="v1.8.0",…}`. **`tetragon_bpf_missed_events_total` is absent from the scrape** while nothing was missed: it is a custom counter labelled `opcode`, `opstr` and `error` (`pkg/metrics/eventmetrics/eventmetrics.go` and `pkg/metrics/labels.go` at `v1.8.0`), so a series appears only once one rose, and a reader must take its absence as zero. `tetragon_events_total` carries the `binary` of each process in a label, so a scrape holds process names. The capture Ometsuke tests on, trimmed to these lines, is `internal/adapter/metrics/testdata/metrics-v1.8.0.txt`. With the metrics server off, loss inside Tetragon (the ring buffer, the agent queue, the listener queues) is not measured at all: Ometsuke's top bar then counts only what it sees itself (the stream's rate-limit drops and the entries the ledger refused), so a 0 there does not mean the kernel lost nothing, and Health says so in contract section 5's words, "Loss inside Tetragon is not measured: its metrics server is off."

Health is a gRPC health service on `:6789` (`liveness`, `startup`). No HTTP health endpoint was found.

## 7. Policy lifecycle

- **Domains:** `k8s` (CRD watch), `grpc` (CLI or API) and `static` (startup files). Each source affects only its own domain by default.
- **Kubernetes:** policies are applied with `kubectl` and stored in etcd. Per-node load results do not appear to be written back to the custom resource *(inferred)*; they are visible only through each node's `ListTracingPolicies`, logs and metrics.
- **Standalone:** files are loaded at startup. Hot reload of the directory is not documented.
- **gRPC:** policies are **lost on restart unless `--persist-grpc-policies` is set**. The store is one JSON file per policy in `/var/run/tetragon/grpc-policies` (`docs/…/concepts/enforcement/persistent-grpc-policies.md`).
- **Errors** are returned from the call and kept on the policy record. An entry in load-error state can be overwritten by adding the policy again.

## 8. Overhead and limits

- No CPU, memory or event-rate sizing guidance exists in the docs.
- Documented limits: 5 arguments per probe, 5 selectors per hook; no events during agent downtime under persistent enforcement.

## 9. Threat model (`docs/…/threat-model/_index.md`)

- **Assumptions:** patched, hardened hosts and Kubernetes. Choosing the wrong hook point is an operator risk, not a vulnerability.
- **Workload attacker:** can only cause denial of service by flooding events. Mitigations are loss metrics and cgroup throttling.
- **Limited host attacker:** access to the socket or a TCP gRPC port lets them read and modify policies; reading export files reveals monitoring coverage. Controls: socket at 0660, logs at 0600, do not share the agent's user or group.
- **Kubernetes API attacker:** read access to the CRDs exposes posture; write access removes or alters policy cluster-wide. Control is RBAC.
- **Root attacker:** can disable or alter the agent, unload BPF programs and forge events. Nothing from that node is trustworthy.
- **Network attacker:** metrics and unencrypted exports leak information; use TLS.

## 10. Open source vs Isovalent Enterprise

The docs say nothing; the only mentions are links in the resources page.

## Inconsistencies in the docs

- `installation/metrics.md` names the drop-in `metrics-address`; the flag is `metrics-server`.
- `installation/configuration.md` uses `export-file`; the flag is `export-filename`.
- `examples/configuration/tetragon.yaml` lists defaults that contradict `flags.go`.
- The threat model cites a metric absent from the metrics reference.
