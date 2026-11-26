# Tetragon gRPC API

The [November integration run](lab-validation-v0.1.0.md) checked GetInfo, healthy and broken connections and monitor-mode policy status against the guest agent.

Read directly from `api/v1/tetragon/sensors.proto`, `events.proto` and `tetragon.proto` at commit `262aef5`. The event stream, `GetInfo` and `GetHealth` were re-read at tag `v1.8.0` (commit `a5a6678`) on 2026-11-25, with the agent code behind them (`pkg/server/server.go`, `pkg/tetragoninfo/info.go`, `pkg/health`, `pkg/bpf/detect_linux.go`, `pkg/filters/cel_expression.go`), and run against Tetragon v1.8.0 on the lab VM; what that changed is marked "v1.8.0". This is the contract Ometsuke depends on.

## Service `FineGuidanceSensors`

| Method | Purpose |
|---|---|
| `GetEvents(GetEventsRequest) → stream GetEventsResponse` | Event stream, with per-client filters |
| `GetHealth` | Health status with details |
| `AddTracingPolicy{yaml, domain}` | Load a policy from YAML text |
| `DeleteTracingPolicy{name, namespace, domain}` | Unload a policy |
| `ListTracingPolicies{domain}` | Status of every policy (see below) |
| `ConfigureTracingPolicy{name, namespace, enable?, mode?, domain}` | Enable/disable and change mode. Not atomic: partial updates can remain on error |
| `ListDomains` | Policy domains currently loaded |
| `GetVersion`, `GetInfo` | Version; agent name, build info, probed kernel features, agent configuration |
| `GetDebug`, `SetDebug` | Log level; dump the process cache |
| `RuntimeHook{createContainer}` | Called by OCI/NRI runtime hooks before a container starts |

Deprecated: `EnableTracingPolicy`, `DisableTracingPolicy` (use `ConfigureTracingPolicy`), and `ListSensors`, `EnableSensor`, `DisableSensor`, `RemoveSensor`.

## Policy status

`TracingPolicyStatus` fields: `id`, `name`, `namespace`, `info`, `sensors`, `filter_id`, `error`, `state`, `kernel_memory_bytes`, `mode`, `stats`, `domain`, `hook_statuses`.

**States** (`TracingPolicyState`): `ENABLED`, `DISABLED`, `LOAD_ERROR`, `ERROR` (failed during lifetime), `LOADING`, `UNLOADING`, `SKIPPED` (tracked but not loaded on this node, e.g. `nodeSelector` mismatch), `PARTIALLY_ENABLED` (some hooks not loaded).

**Modes** (`TracingPolicyMode`): `ENFORCE`, `MONITOR`, `MONITOR_ONLY`.

**Hook status** (`HookStatus`): `section`, `state`, `hook_description`, `hook_idx`. States: `LOADED`, `DIGEST_REJECTED`, `CALL_NOT_FOUND`, `PARTIAL_CALL_NOT_FOUND`.

**Action counters** (`TracingPolicyActionCounters`), per policy and per selector (with hook, hook index, selector index and optional selector label):

| Counter | Meaning |
|---|---|
| `post` | Events generated |
| `signal` / `monitor_signal` | Signals sent / not sent because of monitor mode |
| `override` / `monitor_override` | Return overrides done / skipped in monitor mode |
| `notify_enforcer` / `monitor_notify_enforcer` | Enforcer notifications done / skipped |
| `set` / `monitor_set` | Set actions done / skipped |
| `nopost` | Events suppressed by `NoPost` |

The `monitor_*` counters answer "what would this policy have blocked?" before it is switched to enforce.

## Policy calls, as run on v1.8.0

On 2026-11-26 the Debian lab VM initially listed zero policies. Both project fixtures passed validation against the tagged v1.8.0 schema and were added with the CLI's monitor option. An unfiltered list then returned both in domain `grpc`, also through the gateway's empty list request. Both had state `ENABLED`, one loaded kprobe and zero action counters. The post-only fixture was `MONITOR_ONLY`. The fixture containing a signal action was `MONITOR`. List order varied between requests.

The CLI reported the following gRPC results. The gateway matches the full missing-name message for the requested policy.

| Request | Result |
|---|---|
| Add the loaded watch fixture again | `Unknown`, `failed to add tracing policy {ometsuke-lab-watch  grpc}, a sensor collection with the key already exists` |
| Set the missing policy to monitor, or delete it | `Unknown`, `tracing policy {ometsuke-lab-absent-probe-9  grpc} does not exist` |
| Set the post-only fixture to monitor | `Unknown`, `cannot set policy mode on a policy that is monitor only` |
| Delete each fixture added by the test | Success. The final unfiltered list was empty. |

After reading back both modes and hook states, a different file and a connection from the system shell left both counters at zero. Reading the synthetic marker succeeded and yielded one `KPROBE_ACTION_SIGKILL` event with `monitor_signal=1`, `post=1` and `signal=0`. A loopback connection from the synthetic probe yielded `post=1` on the post-only policy.

The live run issued no enforce request. From v1.8.0 `pkg/policyconf/policyconf.go`, `SetPolicyMode` checks the current mode and rejects a monitor-only policy before writing a new mode. The expected refusal for an enforce target on that policy comes from this source. The API mapping follows `api/v1/tetragon/sensors.proto` and `pkg/sensors/handler.go` at the same tag.

## Event stream

`GetEventsRequest`: `allow_list` (1), `deny_list` (2) (result is allow minus deny; within a list, filters are ORed), `aggregation_options` (3; v1.8.0: only `process_accept` and `process_connect` are aggregated, and only when set), `field_filters` (4).

A stream sends only what the agent observes after it opened: the server registers the listener, then forwards each new event (v1.8.0, `GetEventsListener`). A filter that does not compile fails the stream before any event, with gRPC code `UNKNOWN` and the compiler's message, such as `error compiling CEL expression: ERROR: <input>:1:21: undefined field 'no_such_field'` (v1.8.0, run on the lab VM). The CEL environment names each event by its field, as in `process_exec.process.arguments.contains("x")`, which the lab ran.

When the agent restarts (`sudo systemctl restart tetragon` on the lab VM, v1.8.0, 2026-11-25, two runs), an open stream fails either with gRPC code `CANCELED`, `context canceled` (the listener returns the server's context error on shutdown, `pkg/server/server.go` `GetEventsListener`, which grpc-go sends as `CANCELED`), or with `UNAVAILABLE`, `error reading from server: EOF` (the connection went first); each run saw one. For the next few seconds the socket is missing (a dial fails with `ENOENT`), then a new stream works. Nothing is resent: the new stream carries only what the agent observes after it opened, so the events of the restart window are not in the ledger. Ometsuke's supervisor treats both, and a stream that ends cleanly, as a broken stream and dials again (`e2e/agent_lab_test.go`).

`Filter` fields: `binary_regex`, `namespace`, `health_check`, `pid`, `pid_set` (testing only; PID reuse makes it unreliable), `event_set`, `pod_regex`, `arguments_regex`, `labels` (never matches host processes), `policy_names`, `capabilities`, `parent_binary_regex`, `cel_expression` (`repeated string`, field 13, with the Kubernetes IP and CIDR extensions), `parent_arguments_regex`, `container_id`, `in_init_tree`, `ancestor_binary_regex`, `container_name_regex`, `namespace_regex`. Regexes use RE2 syntax.

`FieldFilter`: `event_set`, `fields` (a field mask), `action` (`INCLUDE` or `EXCLUDE`; exclusion wins), `invert_event_set`.

`RedactionFilter`: `redact` (RE2; capture groups are redacted), `binary_regex`, `redact_str` (default `*****`).

`GetEventsResponse`: a `oneof event` plus `node_name` (1000), `time` (1001), `aggregation_info` (1002, only on an aggregated response), `cluster_name` (1003), `node_labels` (1004).

| Event | Number | Notes |
|---|---|---|
| `process_exec` | 1 | `process`, `parent`, `ancestors` |
| `process_exit` | 5 | adds `signal`, `status`, `time` |
| `process_kprobe` | 9 | `function_name`, `args`, `return`, `action`, `return_action`, `kernel_stack_trace`, `user_stack_trace`, `policy_name`, `message`, `tags`, `data` |
| `process_tracepoint` | 10 | `subsys`, `event`, `args`, `action`, `policy_name`, `message`, `tags` |
| `process_loader` | 11 | `path`, `buildid` |
| `process_uprobe` | 12 | `path`, `symbol` or `offset`, `args`, `action`, `data`, `user_stack_trace` |
| `process_throttle` | 27 | `type` (`START`/`STOP`), `cgroup` |
| `process_lsm` | 28 | `function_name`, `args`, `action`, `ima_hash` |
| `process_usdt` | 29 | `path`, `provider`, `name`, `args`, `action` |
| `test` | 40000 | `arg0`…`arg3`; not a process event |
| `rate_limit_info` | 40001 | `number_of_dropped_process_events` |

## The `Process` message

| Field | Notes |
|---|---|
| `exec_id` | Unique over time across nodes |
| `pid`, `tid` | Host PID namespace; `tid == pid` for the thread-group leader |
| `uid` | Effective UID; full set needs `--enable-process-cred` |
| `cwd`, `binary`, `arguments` | |
| `flags` | Debugging only, "not a reliable source". Values include `execve`, `procFS`, `clone`, `miss`, `unknown`, `truncFilename`, `truncArgs`, `taskWalk`, `errorFilename`, `errorArgs`, `rootCWD`, `noCWDSupport`. The export writes some differently: `rootcwd`, `nocwd`, plus `dataArgs` and `inInitTree` (see `tetragon-events.md` §2) |
| `start_time`, `auid` | `auid` is the audit (login) user ID |
| `pod` | Kubernetes only: namespace, name, uid, labels, annotations, workload and kind, container (id, name, image, start time, in-container pid, `maybe_exec_probe`, `security_context.privileged`) |
| `docker` | The first 31 characters of the container ID, although the comment says 15 (see `tetragon-events.md` §2) |
| `parent_exec_id`, `refcnt` | |
| `cap`, `process_credentials` | Need `--enable-process-cred` |
| `ns` | Needs `--enable-process-ns`; each namespace has `inum` and `is_host` |
| `binary_properties` | Only on `process_exec`: `setuid`, `setgid`, `privileges_changed`, and `file` for memfd, shm or deleted binaries |
| `user` | Username; only on host installs with `--username-metadata=unix` |
| `in_init_tree` | True if the process descends from PID 1 of its PID namespace; false suggests `docker exec`, `kubectl exec` or `nsenter`. Seen on a real host: only the container's pid 1 was true, every `docker exec` process false (`tetragon-events.md` §8) |
| `environment_variables` | Opt-in |

## Arguments and actions

`KprobeArgument` is a `oneof` over: string, int/size variants, bytes, truncated bytes, `skb`, `sock`, `sockaddr`, `sockaddr_un`, `path`, `file`, `cred`, `bpf_attr`, `bpf_map`, `bpf_prog`, `bpf_cmd`, `perf_event`, `user_namespace`, `capability`, `process_credentials`, `module`, capability sets, `linux_binprm`, `net_dev`, `syscall_id`, `error`. Each can carry a `label`.

`KprobeAction`: `POST`, `SIGKILL`, `OVERRIDE`, `GETURL`, `DNSLOOKUP`, `NOPOST`, `SIGNAL`, `TRACKSOCK`, `UNTRACKSOCK`, `NOTIFYENFORCER`, `CLEANUPENFORCERNOTIFICATION`, `SET`, `UPDATE_STATE`. `FOLLOWFD`, `UNFOLLOWFD` and `COPYFD` are deprecated.

`StackTraceEntry`: `address`, `offset`, `symbol`, `module`.

## Agent information (v1.8.0)

- `GetVersion` answers `version`, `v1.8.0` on the lab VM.
- `GetHealth` answers one `HealthStatus` of type `HEALTH_STATUS_TYPE_STATUS`: `INITIALIZING` with details `initializing` until the agent is ready, then `RUNNING` with `running` (`pkg/health`; the lab VM answered `RUNNING`, `running`).
- `GetInfo.probes` lists `bpf.FeatureProbes` in its order (`pkg/tetragoninfo/info_linux.go`), each with `Enabled` set; off Linux the list is empty. The lab VM's 23 probes, in order, are in `testdata/tetragon/info.json`.
- `GetInfo.conf` walks `viper.AllSettings()`, a Go map, so its order changes from call to call. Each value is an `Any`: `StringValue` for a string or a duration (`"15s"`), `BoolValue`, `Int64Value` for an int, `DoubleValue`, and a `structpb.ListValue` for a list of strings or of ints. A value of another type is sent as its key without a value, and the error is ignored (`encodeConf`, `Gather`). Decoding needs the wrapper and struct types registered in the client.
- `tetra info` decodes the answer into maps before printing it (`Decode`), so it prints the probes sorted by name; the order is only in the raw answer. `tetra version` prints only the CLI's version; `--server` adds the agent's.
