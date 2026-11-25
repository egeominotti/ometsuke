# Tetragon event model and process tracking

Source: Tetragon `main` at `262aef5`. The packages `pkg/grpc`, `pkg/eventcache`, `pkg/observer`, `pkg/defaults`, `pkg/fieldfilters`, `pkg/reader` and `cmd/tetragon` were not read, so the userspace exec/exit handlers, the event cache and the ring-buffer reader are covered only indirectly. Anything depending on them is marked *(inferred)*.

## 1. Event types

- **Full set:** `process_exec`, `process_exit`, `process_kprobe`, `process_tracepoint`, `process_loader`, `process_uprobe`, `process_throttle`, `process_lsm`, `process_usdt`, `test`, `rate_limit_info` (`api/v1/tetragon/events.proto`).
- **Emitted with no policy loaded:** `process_exec` and `process_exit` (`docs/…/concepts/events.md`).
  - Base sensor hooks: `sched_process_exec`, `wake_up_new_task`, `acct_process` (fallback `disassociate_ctty`), `security_bprm_committing_creds` (`pkg/sensors/base/base.go`).
  - Exec is reported only after a successful exec (`pkg/api/ops/ops.go`).
  - Exit fires once per thread group, when the last thread exits (`bpf/process/bpf_exit.c`).
- **Clone is internal.** It only adds a cache entry; there is no clone event type (`bpf/process/bpf_fork.c`, `pkg/process/process.go`).
- **`process_throttle`:** needs `--cgroup-rate`, no policy. Carries `THROTTLE_START`/`STOP` and the cgroup name; per CPU; covers exec and exit only (`docs/…/concepts/cgroup-rate.md`).
- **`rate_limit_info`:** only when `--export-rate-limit` is above 0. Written to the export encoder once per interval if there were drops (`pkg/ratelimit/ratelimit.go`), so it appears in the file only *(inferred)*.
- **Policy-driven:** kprobe, tracepoint, uprobe, lsm and usdt events carry `policy_name`, `message`, `tags`, `action`.
- **`process_loader`:** needs `spec.loader: true`. Hooks `perf_event_mmap_output`, with a 1024-entry pid+path LRU (`pkg/sensors/tracing/loader_linux.go`).

## 2. Process identity

- **`exec_id`** is base64 of `<node_name>:<ktime>:<pid>` (`pkg/process/process_id_linux.go`). `ktime` is boot time in nanoseconds, falling back to monotonic (`bpf/include/bpf_ktime.h`).
- **Forked children** get their own `exec_id` (from the clone time) and inherit the parent's binary and arguments (`process.go`). Such IDs can appear in exit or kprobe events with no earlier `process_exec` *(inferred)*.
- **`parent_exec_id`:**
  - Exec after clone (flag `clone`): the real parent.
  - Exec without clone: the previous image in the same PID.
  - Parent PID 0: a pseudo-kernel ID.
  - The BPF side walks at most 4 `real_parent` levels in `execve_map`; beyond that it sets `ktime=0` and the `miss` flag, leaving a dangling parent ID (`bpf/lib/bpf_task.h`).
- **`ancestors`:** off by default. Enabled with `--enable-ancestors base[,kprobe,tracepoint,loader,uprobe,lsm,usdt]`. The chain runs up to PID 1 or 2 and is cut at the first cache miss.
- **`refcnt`:** snapshot of the cache reference count. Debug value only.
- **`tid`:** cached processes have `tid == pid`; non-exec events overwrite it with the real thread.
- **`pid`** is in the host namespace; `pod.container.pid` is the in-container PID.
- **`uid`** is the effective UID at exec. **`auid`** is the login UID (4294967295 reads as unset *(inferred)*).
- **Opt-in fields:** `cap` and `process_credentials` need `--enable-process-cred`; `ns` needs `--enable-process-ns`.
- **`binary_properties`:** on `process_exec` only, and gated behind the credentials flag in code.
- **`flags`:** documented as debugging only and not reliable. Useful values: `procFS`, `clone`, `miss`, `unknown`, `error*`, `dataArgs`. `truncArgs` is documented, but no code that sets it was found.
- **`docker`:** a 31-character container ID prefix in code (`pkg/sensors/exec/procevents/proc.go`); the docs say 15.

### Rebuilding a process tree

Key nodes on `exec_id`, link by `parent_exec_id`, close on `process_exit`. What breaks it:

- **Pre-existing processes** are loaded from procfs at startup (flag `procFS`), with arguments from `/proc/<pid>/cmdline` and kernel threads shown as `[comm]`. Their time comes from `/proc`, so the same live process probably gets a different `exec_id` after an agent restart *(inferred)*.
- **Missed clone or exec:** no clone message is sent if the parent is not in `execve_map`, which defaults to 32768 entries.
- **PID reuse** does not affect `exec_id`, but does affect the `pid` and `pid_set` filters.
- **Cache eviction** leaves parent and ancestors missing.

## 3. Process cache

- **Size:** LRU, 65536 entries (`--process-cache-size`). `--disable-process-cache` exists.
- **Garbage collection:** an entry at reference count 0 is queued and removed two GC ticks later; if the count rises it returns to use (`pkg/process/cache.go`). The Helm GC interval is 30s.
- **Capacity eviction** also drops the parent reference.
- **Metrics:** `tetragon_process_cache_{size,capacity,evictions_total,misses_total,early_deletions_total}`.
- **Event cache** (implementation not read):
  - `--event-cache-retries` and `--event-cache-retry-delay`; Helm sets 15 retries at 2s.
  - `tetragon_event_cache_fetch_{retries,failures}_total`, labelled `process_info`, `parent_info`, `ancestors_info` or `pod_info`.
  - `tetragon_events_missing_process_info_total`.
  - *(Inferred)* incomplete events are held for up to about 30s, then emitted partial and out of order.
- **Pod lookup:** by container ID at exec, retried at clone. A deleted-pod cache exists.
- **Oversize arguments** travel as separate data events through a 1024-entry data cache.

## 4. Kubernetes vs standalone

- **`pod` is Kubernetes-only.** It is set only if `--enable-k8s-api` is on and a container ID was found. The binary default is off; Helm turns it on.
- **Standalone or plain Docker gives:**
  - `docker`, parsed from the cgroup name (handles `/docker/<hex>`, libpod and systemd scopes).
  - `in_init_tree`, `ns`, capabilities and credentials, `node_name`.
  - `user.name` only with `--username-metadata=unix`, for host-namespace processes.
  - **No container name or image.**
- **Filters:** `namespace: ""` matches processes without a pod; `labels` never matches them.

## 5. Export and filtering

- **One pipeline.** The file exporter is itself a `GetEvents` listener (`pkg/exporter/exporter.go`). Order: allow and not deny, then field filters, then send (`pkg/server/server.go`, `pkg/filters/filters.go`).
- **gRPC clients send their own filters.** `--export-allowlist` and `--export-denylist` apply to the file only (`docs/…/concepts/events.md`).
- **Helm defaults for the file:** allowlist of exec, exit, kprobe, uprobe, tracepoint and LSM events; denylist of health checks and the namespaces `""`, `cilium` and `kube-system`. The default Kubernetes log therefore omits host processes and loader, usdt and throttle events. The binary defaults are empty.
- **Redaction** is applied to exec arguments and environment variables when the process record is created, before caching, so it reaches both sinks *(inferred)*. No redaction of kprobe arguments was found.
- **Rate limit:** `--export-rate-limit` N per minute, file exporter only.
- **Aggregation:** removed; the fields are reserved in the proto.
- **File sink:** 10 MB rotation, 5 backups; adjustable at runtime.
- **In-kernel reducers:** the `Post` action's `rateLimit`, and `--cgroup-rate`.

## 6. Volume and loss

- **Transport:** BPF ring buffer `tg_rb_events` on kernels 5.11 and later; perf event array `tcpmon_map` on older kernels or with `--use-perf-ring-buffer` (`bpf/lib/bpf_event.h`, `bpf/lib/process.h`).
- **Kernel overflow:** the failed output is counted per message type and errno, surfacing as `tetragon_bpf_missed_events_total`. There is no in-band marker.
- **Userspace drops:**
  - `tetragon_observer_ringbuf_events_lost_total`.
  - `tetragon_observer_ringbuf_queue_events_lost_total` (`--rb-queue-size`, 65535).
  - `tetragon_notify_overflowed_events_total`: each listener has a channel of `--event-queue-size` (10000) and drops without blocking. This applies to gRPC clients and the exporter alike.
  - `tetragon_export_ratelimit_events_dropped_total`, `tetragon_events_export_failed_total`, `tetragon_missed_{link,prog}_probes_total`.
- **In-band loss signals:** only `process_throttle` and `rate_limit_info`.
- **Guidance:** no numeric event-rate guidance. The docs say to filter in the kernel. The threat model treats event floods as denial of service and lists metrics to alert on.

## 7. Trustworthiness

- **Root on the node:** "no security observability data… can be considered trustworthy". Socket or policy access lets an attacker inject misleading events (`docs/…/threat-model/_index.md`).
- **Credentials and capabilities** are recorded at exec only, for the main thread; later changes are not reflected.
- **Syscall hooks with user pointers** are open to time-of-check/time-of-use races; prefer LSM or `security_*` hooks (`docs/…/concepts/tracing-policy/hooks.md`).
- **The command line is user-controlled**; `matchCmdArgs` sees only the first 256 bytes.
- **Size limits:**
  - Exec arguments: 1024-byte inline buffer, otherwise data events of 32736 bytes, up to 10.
  - `char_buf`: 4096 bytes, or 327360 with `maxData`.
  - Paths: 256 components on kernels older than 5.3.
- **`binary`** is the filename passed to exec, not symlink-resolved *(inferred)*; the docs example shows `/usr/bin/id` for busybox.
- **Socket tracking** can misattribute after LRU overflow or file-descriptor sharing.
- **`user.name`** is resolved later in userspace and can be stale.

## Not found

- Event-cache and exit/reference-count logic, and binary defaults for GC interval and retries.
- Whether processes scanned from procfs are emitted as `process_exec`.
- How `node_name` is derived.
- Which event type fentry and raw-tracepoint hooks emit.
- Whether the daemon's `--field-filters` affects gRPC clients.
