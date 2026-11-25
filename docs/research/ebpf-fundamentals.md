# eBPF fundamentals and Tetragon's BPF code

Sources: docs.kernel.org (`K`), docs.ebpf.io/linux (`E`), ebpf.io, the kernel source on GitHub (`L`), and Tetragon `main` at `262aef5`. Four files were compared against the `v1.8.0` tag; other differences in `bpf/` are possible.

## Part A — eBPF fundamentals

### 1. Execution model

- **Load path:** `bpf(BPF_PROG_LOAD)` → verifier → JIT → attach.
- **Verifier:** checks the control-flow graph, then simulates every path. It rejects unreachable code, reads of uninitialised registers or stack, unchecked map-lookup results, out-of-bounds access and unreleased references (K `bpf/verifier.html`).
- **What it guarantees:** termination and memory safety only. It does not judge what a program does.
- **Size:** 4096 instructions until kernel 5.2, 1 million processed instructions after (E `concepts/verifier/`).
- **Stack:** 512 bytes.
- **Loops:** none before 5.3; bounded loops from 5.3; `bpf_loop` from 5.17; open-coded iterators from 6.4.
- **Tail calls:** 33 programs per chain. Each is verified separately and no stack state carries over, so state passes through per-CPU maps.
- **bpf-to-bpf calls:** from 4.16, depth 8; mixing with tail calls on x86 from 5.10, arm64 from 6.0.

### 2. Attach points

| Hook | Minimum kernel | Stability | Overhead | Can block? |
|---|---|---|---|---|
| kprobe / kretprobe | 4.1 | Not ABI; inlined copies are missed | Higher; kretprobe more | No, except via override or signal |
| kprobe.multi | 5.18 | As kprobe | Lower than kprobe (from memory) | As kprobe |
| fentry / fexit | 5.5 | Not ABI; needs BTF | Trampoline, very low | No |
| fmod_ret | 5.7 | As fentry | Trampoline | Yes, on `security_*` and error-injectable functions only |
| tracepoint / raw tracepoint | 4.7 / 4.17 | Not ABI, steadier in practice (inferred) | Low | No |
| uprobe / USDT | 4.1 | Tied to binary offsets | Trap per hit, the most expensive (from memory) | No |
| LSM BPF | 5.7 | Hook set changes between releases (inferred) | Trampoline | Yes, by return value |
| cgroup / socket hooks | 3.19–5.3 | Stable contexts | Low | Yes, within a cgroup-v2 subtree; network, device, sysctl only |

- kretprobes can silently miss hits.
- LSM BPF needs `CONFIG_BPF_LSM` and `bpf` in the `lsm=` boot list.
- Tetragon's own fentry support requires kernel 6.1 or later.

### 3. Blocking

- **`bpf_send_signal`** (5.3): targets the current task only. SIGKILL does not guarantee the in-flight operation is stopped; a `write()` may still land.
- **`bpf_override_return`** (4.16): runs from an entry kprobe; the function body is skipped and the given value returned. Requires `CONFIG_BPF_KPROBE_OVERRIDE`, and the target must be tagged for error injection. In practice: syscalls plus a few others.
- **fmod_ret** (5.7): a non-zero return skips the function. Allowed only on error-injectable functions or names starting `security_`.
- **LSM:** a negative errno denies before the operation, on kernel-resident objects (K `bpf/prog_lsm.html`).
- **Cannot block:** kretprobe, fexit and tracepoints only react after the fact.

### 4. Data path to userspace

- **Perf buffer:** one ring per CPU, so no ordering across CPUs. When full, samples are dropped and the kernel later reports a lost count.
- **BPF ring buffer** (5.8): one shared, ordered buffer. When full, the reservation fails; nothing is overwritten and the kernel emits no lost record, so the program must count failures itself (K `bpf/ringbuf.html`).
- **Slow userspace means lost events in both designs, never backpressure on the kernel.**
- **LRU maps** evict silently and approximately.

### 5. Portability

- BTF is the kernel's type metadata, exposed at `/sys/kernel/btf/vmlinux`.
- CO-RE records field relocations that the loader resolves against the target kernel's BTF.
- Without BTF, an external BTF file per kernel is needed; BTFHub supplies these for older distribution kernels.
- Tetragon refuses to start without BTF.

### 6. Pitfalls for security monitoring

- **Time-of-check/time-of-use:** user memory read at syscall entry can be rewritten before the kernel copies it. Hook LSM or later functions instead.
- **Unreadable user memory:** non-sleepable programs cannot read paged-out memory.
- **Truncation:** stack and complexity limits force caps on arguments and path walks.
- **Missed events:** kretprobe misses, recursion protection, full buffers, LRU eviction of state ([Trail of Bits](https://blog.trailofbits.com/2023/09/25/pitfalls-of-relying-on-ebpf-for-security-monitoring-and-some-solutions/)).
- **`io_uring`:** operations bypass syscall-entry hooks; LSM or deeper kprobes still see them. ARMO's proof of concept found Tetragon detects it only if policies hook those points ([ARMO](https://www.armosec.io/blog/io_uring-rootkit-bypasses-linux-security/)).
- **32-bit compatibility syscalls:** separate entry points and syscall numbers.
- **Attribution:** PIDs are namespace-relative and reused; cgroup IDs differ between v1 and v2. Tetragon keys on thread-group ID plus start time and runs its own cgroup tracker.
- **Root attacker:** can detach programs, rewrite maps, kill the agent or load their own BPF.
- **Kernel lockdown:** confidentiality mode blocks kprobes and BPF kernel reads, which breaks tracing tools themselves.
- **Signed BPF programs:** exist in mainline (merged in 6.18 per [LWN](https://lwn.net/Articles/1038961/)). Signatures are not mandatory, and enforcing them needs an LSM (K `bpf/signing.html`).

### 7. Privileges

- Before 5.8 everything needed `CAP_SYS_ADMIN`. `CAP_BPF` and `CAP_PERFMON` arrived in 5.8.
- Tracing program types (kprobe, tracepoint, fentry, LSM) need `CAP_BPF` and `CAP_PERFMON`.
- Network and cgroup program types also need `CAP_NET_ADMIN`.
- Unprivileged BPF is limited to socket filters and is off by default on most distributions.
- BPF tokens (6.9) delegate chosen operations into a user namespace.

## Part B — Tetragon's BPF implementation

### 8. Organisation (`bpf/Makefile` lists every object)

**Base sensor** (`pkg/sensors/base/base.go`):

| Function | Source | Hook |
|---|---|---|
| exec | `bpf_execve_event.c` | raw tracepoint `sched_process_exec` |
| fork | `bpf_fork.c` | kprobe `wake_up_new_task` |
| exit | `bpf_exit.c` | kprobe `acct_process`, fallback `disassociate_ctty` |
| credential changes | `bpf_execve_bprm_commit_creds.c` | kprobe `security_bprm_committing_creds` |

**Generic sensors:** `bpf_generic_{kprobe,retkprobe,tracepoint,rawtp,uprobe,retuprobe,usdt,fentry,fexit,lsm_core,lsm_output}.c`. Shared logic is in `generic_calls.h`, `pfilter.h` and `types/basic.h`.

**Tail-call chain** for a generic hook:

1. The entry program checks the policy filter (cgroup membership).
2. `FILTER` runs the process selectors: PID, namespace, capabilities, binaries.
3. `SETUP` and `PROCESS` read the arguments.
4. `ARGS` runs argument filters, one tail call per selector.
5. `ACTIONS`, then `SEND`.

**Selectors** are compiled by userspace into a 4096-byte blob. This is where the limits come from: 5 selectors per hook, 5 arguments, 3 actions (`bpf/lib/generic.h`, `bpf/process/types/basic.h`).

**Actions** (`generic_calls.h`):

- Signal is sent inline.
- Override stores the error for the task; a second program on the same function consumes it.
- LSM sensors return the error from the LSM program itself.
- NotifyEnforcer writes a per-task record that a separate enforcer program (`bpf_enforcer.c`) acts on.

### 9. Identity and event maps

- **`execve_map`:** hash keyed by thread-group ID. Holds the process key (PID, start time), parent key, namespaces, capabilities, binary path and arguments. The agent sizes it at 32768 entries by default (`--execve-map-entries`).
- **Events to userspace:** BPF ring buffer `tg_rb_events` on kernels 5.11 and later, sized 64 KiB per possible CPU; perf event array `tcpmon_map` on older kernels or with `--use-perf-ring-buffer`.
- **Loss accounting:** output failures are counted per message type and errno in `tg_stats_map`.
- **Truncation caps:**
  - Generic events are capped at 9000 bytes; larger arguments go out as separate data events of up to 32736 bytes.
  - Strings are capped at about 4096 bytes on 5.11 and later, 512 below.
  - Path walks are capped by kernel variant, and flagged when cut (`bpf/lib/bpf_d_path.h`).

### 10. Kernel variation

- Each source is compiled several times: a 4.19 baseline with small programs, then `_v53`, `_v511` and `_v61` variants with progressively larger programs.
- The variant is chosen at runtime by kernel version and feature probes.
- **Feature probes** cover: the override helper, the signal helper, `kprobe.multi`, `uprobe.multi`, fentry, `fmod_ret`, LSM, and others. `tetra probe` reports them.
- **Documented minimum:** kernel 4.19, with BTF.

## Not verified

- Whether `bpf_override_return` is available on arm64.
- Which arm64 release first supports fentry and LSM attachment (memory says 6.0–6.4).
- Relative overhead of `kprobe.multi` and uprobes: from memory, no authoritative figures fetched.
- The exact release that merged BPF signing rests on LWN and a vendor blog.
- Tetragon's userspace handling of lost perf records and its BTF search code were outside the checkout.
