# Tetragon gRPC API

Read directly from `api/v1/tetragon/sensors.proto`, `events.proto` and `tetragon.proto` at commit `262aef5`. This is the contract Ometsuke depends on.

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

## Event stream

`GetEventsRequest`: `allow_list`, `deny_list` (result is allow minus deny; within a list, filters are ORed), `field_filters`.

`Filter` fields: `binary_regex`, `namespace`, `health_check`, `pid`, `pid_set` (testing only; PID reuse makes it unreliable), `event_set`, `pod_regex`, `arguments_regex`, `labels` (never matches host processes), `policy_names`, `capabilities`, `parent_binary_regex`, `cel_expression` (with the Kubernetes IP and CIDR extensions), `parent_arguments_regex`, `container_id`, `in_init_tree`, `ancestor_binary_regex`, `container_name_regex`, `namespace_regex`. Regexes use RE2 syntax.

`FieldFilter`: `event_set`, `fields` (a field mask), `action` (`INCLUDE` or `EXCLUDE`; exclusion wins), `invert_event_set`.

`RedactionFilter`: `redact` (RE2; capture groups are redacted), `binary_regex`, `redact_str` (default `*****`).

`GetEventsResponse`: a `oneof event` plus `node_name`, `time`, `cluster_name`, `node_labels`.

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
