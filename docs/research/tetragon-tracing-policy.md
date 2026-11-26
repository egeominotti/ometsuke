# TracingPolicy language and enforcement

The [November integration run](lab-validation-v0.1.0.md) loaded both fixtures and observed the hook state and held-back action counter on a real kernel. Its restart exercise restored the kept fixture to monitor mode. The guided file-open and TCP presets also passed real positive and negative controls for exact-path and directory matching.

Source: Tetragon `main` at `262aef5`. `pkg/selectors`, `pkg/bpf`, `pkg/k8s` and `pkg/crdutils` were not read; claims depending on them are marked *(inferred)*. "CRD" means `install/kubernetes/tetragon/crds-yaml/cilium.io_tracingpolicies.yaml`.

## 1. Structure

- `TracingPolicy` is cluster-scoped (short name `tgtp`); `TracingPolicyNamespaced` is namespaced (`tgtpn`). Both are `cilium.io/v1alpha1` with identical spec schemas.
- Top-level `spec` fields:
  - Hook sections, each at most 128 entries: `kprobes`, `fentries`, `tracepoints`, `uprobes`, `usdts`, `lsmhooks`.
  - Scoping: `podSelector`, `containerSelector`, `hostSelector`, `nodeSelector`.
  - Other: `lists`, `enforcers`, `options`, `selectorsMacros`, `state` (at most 10), `loader`.
- **Only one hook-type section per policy.** Mixing sections fails to load (`pkg/sensors/tracing/policyhandler_linux.go`).
- Hook types (`docs/…/concepts/tracing-policy/hooks.md`):

| Section | What it hooks | Notes |
|---|---|---|
| `kprobes` | Any kernel function | Kernel-version dependent |
| `fentries` | Kernel function via BTF trampoline | Faster; kernel 6.1 or later; no enforcement |
| `tracepoints` | Kernel tracepoints | More stable; `raw: true` gives raw arguments |
| `uprobes` | User-space function | `path` plus one of `symbols`, `offsets`, `addrs` |
| `usdts` | User-space static probes | `path`, `provider`, `name`; at most 5 arguments |
| `lsmhooks` | BPF LSM hooks | Names like `file_open` |

- `lists` types: `syscalls`, `generated_syscalls`, `generated_ftrace`. Referenced as `call: "list:NAME"` or as `InMap` values.

## 2. Hook definition

- **kprobe fields:** `call`, `syscall`, `return`, `returnArg`, `returnArgAction`, `args`, `data`, `selectors` (at most 5), `message` (256 characters), `tags` (at most 16), `ignore.callNotFound`.
- **`syscall` default conflict:** the CRD says `true`; `hooks.md` says `false`. Always write it explicitly.
- `return: true` requires `returnArg`.
- Write `sys_write`, not `__x64_sys_write`; the architecture prefix is added automatically.
- **Argument fields:** `index`, `type`, `label`, `sizeFromArgIndex`, `returnCopy`, `maxData`, `resolve`, `btfType`, `btfTypeModule`, `source`.
  - `maxData` raises the `char_buf` limit from 4096 to 327360 bytes (kernel 5.4 or later).
  - `resolve` follows a BTF path such as `mm.owner.real_parent.comm`, at most 10 steps.
- **Arguments plus data: at most 5 per hook.**
- **Argument types:** `auto, int, sint8, int8, uint8, sint16, int16, uint16, uint32, sint32, int32, ulong, uint64, size_t, long, sint64, int64, char_buf, char_iovec, skb, sock, sockaddr, socket, sockaddr_un, string, fd, file, filename, path, nop, bpf_attr, perf_event, bpf_map, user_namespace, capability, kiocb, iov_iter, cred, const_buf, load_info, module, syscall64, kernel_cap_t, cap_inheritable, cap_permitted, cap_effective, linux_binprm, data_loc, net_device, bpf_cmd, dentry, bpf_prog`. `auto` and `syscall64` are rejected for kprobes.

## 3. Selectors

**Semantics** (`docs/…/concepts/tracing-policy/selectors.md`):

- Filters within a selector are ANDed.
- Selectors are ORed with short-circuit: only the first matching selector's actions run.
- No selectors, or no actions, means `Post`.
- Values are ORed for positive operators and ANDed for negative ones.

**Kinds:**

| Selector | Operators and fields |
|---|---|
| `matchArgs`, `matchData`, `matchReturnArgs` | `Equal, NotEqual, Prefix, NotPrefix, Postfix, NotPostfix, GreaterThan/GT, LessThan/LT, Mask, SPort, NotSPort, SPortPriv, NotSportPriv, DPort, NotDPort, DPortPriv, NotDPortPriv, SAddr, NotSAddr, DAddr, NotDAddr, Protocol, Family, State, InMap, NotInMap, CapabilitiesGained, InRange, NotInRange, SubString, SubStringIgnCase, CelExpr, FileType, NotFileType` |
| `matchCmdArgs` | `Equal/NotEqual/Prefix/NotPrefix/Postfix/NotPostfix`; `index` 0–31; at most 5 filters; first 256 bytes |
| `matchPIDs` | `In/NotIn`; `followForks`, `isNamespacePID`; at most 4 values |
| `matchBinaries`, `matchParentBinaries` | `In/NotIn/Prefix/NotPrefix/Postfix/NotPostfix`; `followChildren`; **at most 1 entry per selector** |
| `matchNamespaces` | `Uts, Ipc, Mnt, Pid, PidForChildren, Net, Time, TimeForChildren, Cgroup, User`; `In/NotIn`; inode numbers or `host_ns` |
| `matchNamespaceChanges` | `In/NotIn` |
| `matchCapabilities`, `matchCapabilityChanges` | `Effective/Inheritable/Permitted`; `In/NotIn`; `isNamespaceCapability` |
| `matchWorkloads` | `podSelector`, `containerSelector`, `hostSelector`; Kubernetes only |
| `matchCEL` | `expr` over `argN`/`dataN`; pool of 8 expressions per policy |
| `matchUserCallers` | uprobes only; at most 5 |
| `matchStates` | `Equal/NotEqual`; at most 4 |
| `matchActions`, `matchReturnActions` | at most 3 actions each |

**Spelling traps:**

- The CRD has `NotSportPriv` and `SubStringIgnCase`; the docs write `NotSPortPriv` and `SubStringIgnoreCase`.
- The docs mention `returnMatchArgs` once and `MatchCel:` in an example; the real fields are `matchReturnArgs` and `matchCEL`.
- `CelExpr` is deprecated, with removal announced for v1.9.0.

**Other constraints:**

- `matchParentBinaries` needs `--parents-map-enabled`.
- `matchBinaries` matches the interpreter for shebang scripts.
- **`matchBinaries` never matches a process whose binary is unknown**, whatever the operator (`match_binaries` in `bpf/process/types/basic.h`). A selector using `NotIn` to mean "everyone except these" therefore lets an unidentified process through. To fail closed, put an allow selector first (`In` plus `NoPost`) and a blocking selector with no `matchBinaries` after it.
- `matchReturnArgs` and `matchReturnActions` need `return: true`.
- **A `dentry` argument's path stops at its mount point** (`path_from_dentry` in the BPF code, as read at the `v1.8.0` tag). A match on `/etc/shadow` through a `dentry` argument assumes `/etc` is on the root filesystem; `file` and `path` arguments resolve the full path.

**Policy options** (`spec.options`, `pkg/sensors/tracing/options.go`): `policy-mode` (`enforce` or `monitor`) and `disable-kprobe-multi` are the two that matter when writing enforcement policies.

**Limits:**

- 5 selectors per hook; 3 actions per selector.
- 5 `matchArgs` per selector; 4 values per filter.
- File-argument values: 8 (kernel 5.3 or later) or 2.
- Prefix up to 256 characters; postfix up to 127.
- `InMap` and `NotInMap` are unbounded.
- `SubString` needs kernel 6.17 or later, the ignore-case variant 6.19 or later.
- `Sigkill`, rate limiting, sock tracking and several filters need "large program" support (kernel 5.3 or later).

## 4. Actions

CRD enum: `Post, Sigkill, Override, GetUrl, DnsLookup, NoPost, Signal, TrackSock, UntrackSock, NotifyEnforcer, CleanupEnforcerNotification, Set, UpdateState`.

- **Post:** `rateLimit` (`5`, `5m`, `1h`), `rateLimitScope` (`thread`, `process`, `global`), `kernelStackTrace`, `userStackTrace`, `imaHash` (LSM hooks only, kernel 5.11 or later).
- **NoPost:** suppresses the event; other actions still run.
- **Sigkill / Signal (`argSig`):** kernel 5.3 or later.
- **Override (`argError`):**
  - Syscalls need the `bpf_override_return` helper (`CONFIG_BPF_KPROBE_OVERRIDE`).
  - `security_*` functions need `fmod_ret`, and the load is rejected if `kprobe_multi` is in use: "can't override '…' function with kprobe_multi". The policy must set the option `disable-kprobe-multi` (`validateOverride` in `pkg/sensors/tracing/generickprobe.go`).
  - Any other function is rejected: "override action can be used only with syscalls and security_ hooks" (`generickprobe.go`). The docs' note about error-injectable functions is wider than the code.
  - On tracepoints it appears to be silently ineffective *(inferred)*.
- **NotifyEnforcer (`argError`, `argSig`):** requires `spec.enforcers`; not allowed on uprobes.
- **GetUrl (`argUrl`), DnsLookup (`argFqdn`):** run in userspace after the event.
- **TrackSock / UntrackSock (`argSock`).**
- **Set (`argIndex`, `argValue`):** uprobe and USDT only.
- **UpdateState:** pairs with `matchStates`.
- **LSM hooks accept only** Post, NoPost, Sigkill, Signal, Override and UpdateState.

## 5. Enforcement semantics

- **Sigkill / Signal:** sent in-kernel from the hook. The process is terminated, but the in-flight operation is not guaranteed to be stopped; a `write()` may still land (`docs/…/concepts/enforcement/_index.md`). Combine with `Override` to prevent the operation.
- **Override:** the hook records an error for the task; a second program on the same function returns it, so the function body never runs.
- **Enforcer:** for kernels without `kprobe_multi`. A hook writes a per-thread record; the enforcer program on the listed functions then signals and overrides. `calls` must be syscalls or `security_*`.
- **LSM enforcement:** needs `CONFIG_BPF_LSM`, `bpf` in the `lsm=` boot list, and the hook present in BTF.
- **arm64:** `kprobe_multi` is disabled when overriding.
- **Documented caveats:**
  - Time-of-check/time-of-use races on syscall hooks with user pointers; prefer `security_*` or LSM.
  - Path policies can be bypassed through hard links.
  - `matchCmdArgs` is user-controlled.
  - `followChildren` misses children that already existed.
  - `nodeSelector` fails open; relabelling a node unloads the policy.
  - Enforcement stops when the agent exits unless `--keep-sensors-on-exit` is set.
- **32-bit:** `sys_` names resolve to the 64-bit ABI; 32-bit calls need explicit list entries.

## 6. Modes

Defined in `docs/…/concepts/tracing-policy/mode.md`: `enforce`, `monitor`, and `monitor_only` (no enforcement actions; cannot be switched).

Ways to set, lowest to highest priority:

1. `spec.options: [{name: policy-mode, value: enforce|monitor}]`.
2. `tetra tracingpolicy add --mode monitor`.
3. `tetra tracingpolicy set-mode <name> enforce|monitor`, i.e. gRPC `ConfigureTracingPolicy`.

- **Default:** `enforce` if the policy has enforcement actions, otherwise `monitor_only`.
- **In monitor mode** the BPF side skips Signal, Sigkill, Override, NotifyEnforcer and Set and counts them as `monitor_*`. Post, rate limiting, TrackSock, UpdateState, GetUrl and DnsLookup still run.
- On v1.8.0 the lab marker read completed in monitor mode. Its event carried `KPROBE_ACTION_SIGKILL`, with one held-back signal and zero signals delivered. This was observed for this action on 2026-11-26. [Policy call measurements](tetragon-api.md#policy-calls-as-run-on-v180).

## 7. Scoping

**Kubernetes** (`docs/…/concepts/tracing-policy/k8s-filtering.md`):

- A namespaced policy applies to that namespace's pods only.
- `podSelector` uses labels; `containerSelector` supports `name` and `repo`; `nodeSelector` decides which agents load the policy.
- Filtering needs `--enable-policy-filter` (binary default off, Helm on).
- uprobes and USDTs are rejected in namespaced policies.

**Standalone:**

- `--tracing-policy <file>` and `--tracing-policy-dir` (default `/etc/tetragon/tetragon.tp.d/`) load into the `static` domain.
- `tetra tracingpolicy add` (gRPC `AddTracingPolicy`) loads into the `grpc` domain.
- `podSelector`, `containerSelector` and `matchWorkloads` fail to load outside Kubernetes.

## 8. Validation

- **Schema:** CRD OpenAPI plus CEL rules. The agent applies the same schema to file and gRPC policies.
- **Bundled JSON schemas.** Ometsuke uses the cluster-scoped schema from tag v1.8.0. The copy was checked byte for byte against the versioned Go module on 2026-11-26. [Pinned copy and provenance](../../internal/adapter/policyschema/schema/README.md)
- **No `tetra tracingpolicy validate` and no dry run.**
- **Helpers:** `tetra explain tracingpolicy.spec…`, `tetra probe`, `tetra probe config`, `tetra policytest`.
- **Kernel checks happen only at load on the node.** Results are in `TracingPolicyStatus`: `state`, `error`, `hook_statuses`.
- **Common load failures:** no BTF; function not found (escape hatch `ignore.callNotFound`); tracepoint missing; LSM hook not in BTF or BPF LSM disabled; override helper or `fmod_ret` missing; `NotifyEnforcer` without `enforcers`; unsupported argument type or more than 5 arguments; uprobe digest mismatch.

## 9. Examples

File access monitoring with an LSM hook (`examples/tracingpolicy/filename_monitoring_filtered.yaml` has a fuller version):

```yaml
spec:
  lsmhooks:
  - hook: "file_open"
    args: [{index: 0, type: "file"}]
    selectors:
    - matchBinaries: [{operator: "In", values: ["/usr/bin/cat"]}]
      matchArgs: [{index: 0, operator: "Equal", values: ["/etc/passwd", "/etc/shadow"]}]
```

Blocking (`examples/other/file-block-kubectl-exec-access.yaml`):

```yaml
spec:
  podSelector: {matchLabels: {app: "bigsecret"}}
  kprobes:
  - call: "security_file_open"
    syscall: false
    args: [{index: 0, type: "file"}]
    selectors:
    - matchArgs: [{index: 0, operator: "Equal", values: ["/secretfile"]}]
      matchPIDs: [{operator: NotIn, followForks: true, isNamespacePID: true, values: [1]}]
      matchActions: [{action: Override, argError: -1}, {action: Sigkill}]
```

Network (`examples/tracingpolicy/tcp-connect-only-private-addrs.yaml`):

```yaml
spec:
  kprobes:
  - call: "tcp_connect"
    syscall: false
    args: [{index: 0, type: "sock"}]
    selectors:
    - matchArgs: [{index: 0, operator: "NotDAddr", values: ["10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "127.0.0.0/8"]}]
      matchActions: [{action: Sigkill}]
```

## Not found

- Exact kernel versions for `bpf_send_signal`, `fmod_ret` and `kprobe_multi` as Tetragon probes them.
- Which actions count as "enforcement actions" when choosing the default mode.
- The release that introduced policy modes.
- Documented `io_uring` or thread-specific enforcement caveats.
