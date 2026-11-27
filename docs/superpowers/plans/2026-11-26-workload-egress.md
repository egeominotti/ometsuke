# Workload egress implementation plan

Use subagent-driven development for the independent Linux, application and console tasks. The integration owner connects their interfaces and checks the complete binary.

**Goal.** Monitor outbound TCP by workload, review destinations and activate an individually approved persistent allowlist with local recovery.

**Architecture.** A cgroup v2 controller is scoped to one verified workload generation. Application state and audit are persisted in SQLite. OpenAPI and the Protection console expose the same operations. See the [approved design](../specs/2026-11-26-workload-egress-design.md).

## Contract and constraints

Go types shared between the application and operating-system adapters live in `internal/domain/egress`. Wire JSON uses snake case. Use the existing operator seal, guarded HTTP transport and migration compatibility. Develop on the feature branch, run tests on the Debian lab guest and keep existing local changes. A live denial test requires a separate, explicit opt-in for a disposable lab workload.

- `Target{Key, Name, Kind, Generation, Cgroup, BootID string; Inode uint64}`. Key is a full Docker ID prefixed with `docker:`, or a systemd unit prefixed with `systemd:`. Generation is an opaque digest of boot, workload invocation and cgroup identity. Cgroup is an absolute path below the cgroup2 mount.
- `Rule{Address string; Port uint16; ExpiresAt *time.Time}`, `Command{Action, Revision string; Rules []Rule}`. Kernel actions are observe, trial, confirm and restore. The trial lasts 60 seconds and supersedes a previously approved revision only on confirmation.
- `Status{Mode, Revision string; IPv4, IPv6 bool; Deadline *time.Time}`, `Attempt{Address string; Port uint16; At time.Time; Verdict, Revision string; Count uint64}`. A status revision is the kernel policy revision, separate from the form revision. Attempts are scoped by the target passed to the adapter.
- `port.EgressKernel`: `Apply(context.Context, egress.Target, egress.Command) (egress.Status,error)`, `Status(context.Context, egress.Target) (egress.Status,error)`, `Drain(context.Context, egress.Target) ([]egress.Attempt,uint64,error)`. Absence is a successful inactive status, uncertainty is an error. Read-only status is separate from reconciliation of interrupted installations and retirement of ended generations.
- `port.EgressTargets`: `List(context.Context) ([]egress.Target,error)`, `Resolve(context.Context,string) (egress.Target,error)`. Re-read before mutation. Discovery and recovery use local system identities and never trust caller-supplied paths.

## Tasks

1. **Linux control** (`internal/adapter/egresskernel/`). Test the expiry, previous revision, two IP families, mapped addresses, generation/ownership, concurrent mutation and independent recovery. Implement `New(owner string) *Kernel` and local `Recover(ctx,key,generation string) error`. Pins survive process exit. Run package tests and a monitor-only attachment on an isolated lab cgroup.
2. **Use cases** (`internal/domain/egress/`, `internal/app/egresscontrol/`, `internal/app/port/`). Test normalization, per-instance drafts, expiry at observed time, stale writes, idempotency, durable intent, audit, evidence retention and alert delivery. Implement view/change/poll using the existing unit of work, with a shared fake and contract. Test with the lab Go toolchain.
3. **Operator console** (`web/`, `docs/design/mockups/`). Start with the Protection reference boards. Add a dedicated workload egress review, accessible from Protection. Expose workload identity, coverage, allowed pairs, timed exceptions, preview, trial, confirmation and restore. Verify dark/light, accessibility and the binary journey on the guest.
4. **Integration** (`api/openapi/egress.yaml`, HTTP handlers, bootstrap, CLI and workload discovery). Test discovery identity and lack of replay mutation, generate wire types, wire native/replay modes, build the binary and exercise supported operator operations through HTTP. Document ownership, recovery and scope. Verify the exact sources and embedded frontend on Linux.

## Review focus

- A recreated container can reuse the previous name and cgroup pathname. Retain the draft and require new approval.
- Stopping the owner must keep a confirmed rule effective. Unconfirmed trials expire without HTTP or the daemon.
- The two IP families must agree on the active revision. Report partial coverage and disallow unsafe transitions.
- A repeated or stale request must not activate a different generation. Persistence failures must be reconciled against the live state.
- Empty evidence, missing attachment and telemetry loss must remain distinguishable from allowed traffic.

## Guest verification

The Debian guest used cgroup v2, bpffs, the local Docker Engine and the system manager. Initial service and container checks used observation. On 26 November 2026 a separately authorized run exercised the enforcing path against loopback listeners in a disposable systemd service. The guest source snapshot was `4ab8f71`. The host had no remaining test service, firewall registry entry or pinned firewall object after cleanup.

| Scenario | Observed outcome |
|---|---|
| Guarded systemd service and two loopback TCP ports | Both connections succeeded in observation. The selected rule classified one as allowed and the other as outside. The latter produced an alert with the same generation and revision. Restarting the unit produced an inactive new generation with the saved draft. |
| Docker with the local Debian image and a private network namespace | Initial observation captured an attempt to a closed port. A subsequent run used two listening loopback ports. The container reached both and the preview classified one inside and one outside its allowlist. Recreating the same name produced a different identity, preserved the draft and left the new instance inactive. The old evidence remained readable and audit recorded retirement. |
| Console stopped, data volume unavailable | Local recovery accepted the exact generation, verified observation and queued its receipt. Restarting the owner exposed the result through its audit API. |
| Chromium and a live systemd workload | An operator saved a loopback destination and approved observation in the embedded console. The browser displayed the second destination as “Would deny” and followed its alert back to the recorded generation and interval. |
| Native adapter | Real observe-only hooks covered IPv4, IPv6, mapped addresses and descendants. Tests also checked sibling isolation, missing hooks and map pins, interrupted installation, ownership across processes and independent recovery. |
| Kernel decision instructions, executed without attachment | Synthetic inputs checked trial expiry, confirmation, exception expiry, preceding-policy rollback, telemetry loss and the deny return value. |
| Enforcing trial in the private service | The service connected to the permitted IPv4 and IPv6 ports and received `EPERM` on the unlisted IPv4 port. The console recorded the denied IP and port against the approved revision. Another process reached the same port. |
| Exception and trial expiry with the daemon stopped | The 20-second IPv6 exception expired. The permanent IPv4 entry remained reachable. The unlisted port remained blocked until the 60-second trial expired, then the service could connect. |
| Confirmed rule and offline recovery | With the daemon stopped beyond the original trial deadline, the service still saw IPv4 and IPv6 refusals. The local restore command reopened both. Restarting the service retained its saved revision and left its new generation inactive. |
| Replacement trial with the owner stopped | The service reached only the newly approved IPv4 port during the candidate trial. After expiry it reached the old approved port again and the replacement port returned `EPERM`. The API then reported the old revision enforced, retained the candidate as a draft and refused late confirmation with HTTP 409. |
