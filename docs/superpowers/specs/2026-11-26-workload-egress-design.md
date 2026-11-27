# Outbound TCP control for a Linux workload

Approved product design, 26 November 2026. The first operator runs one Linux host with Docker or systemd. The objective is to let a particular workload reach its approved destinations and investigate a deviation through the existing console.

## Operator workflow

1. Select a running Docker container or systemd service. Show its name, underlying identity, observed coverage and when observation began. An operator explicitly enables observation for a workload.
2. Show outbound TCP connection attempts grouped by destination IP and port, with first and last observation, count and a link to supporting evidence. A connect attempt alone establishes neither success nor bytes transferred.
3. Define permitted destination pairs. The proposed first release accepts literal IPv4 or IPv6 addresses and individual TCP ports. The operator may add an unobserved dependency or approve a time-limited exception. Learning an address never authorizes it.
4. Preview the current revision against a selected, bounded observation window. Show allowed, outside policy and unknown counts, with the interval, sampling limits and loss. A new worker with no evidence shows insufficient history. Show at least one known allowed and outside-policy example in the guided lab.
5. Apply a candidate in observe mode. The operator can then authorize a short enforcement trial after checking the exact target, destinations, expiry, expected impact and recovery. A separate confirmation keeps that exact revision in force. Returning to observation is available from the console and from a local operator command during a lost browser session.

An example is a backup service allowed to reach a database on TCP 5432 and a backup endpoint on TCP 443. Connecting to a different IP on port 443, or to the database on another port, falls outside that policy. An unrelated workload remains subject to its own controls.

## Coverage

The first control governs new outbound IPv4 and IPv6 TCP connects made using sockets belonging to the selected workload cgroup or its descendants. It leaves established connections, UDP, forwarded traffic, inbound listeners, Unix sockets and communication made through an external broker outside its coverage. A shared proxy counts as the observed destination. DNS aliases, HTTP paths and the names behind shared endpoints cannot be enforced by an IP-and-port rule.

This scope is suitable for ordinary workloads on a trusted Linux host. Document limitations for sockets acquired from another cgroup, host-privileged workloads and alternative packet paths. Show unsupported workloads explicitly. Host-wide exposure inventory, inbound rules, DNS policy and model traffic inspection are separate product decisions.

## Workload identity

- Docker discovery resolves a selection against a fresh local Engine inspection. Bind the full container ID, running generation, host boot identity and dedicated cgroup object. Use the leader's pinned process identity to resolve its cgroup, then revalidate both against the current runtime. Cached names and shortened ledger IDs remain display data.
- Systemd discovery resolves a running service through the local manager, captures its unit, invocation ID and dedicated cgroup, then verifies the open cgroup descriptor against the current unit. Refuse broad slice or root targets. Refuse overlapping active scopes in either direction. Evaluate sockets in descendants consistently.
- Keep handles to the verified cgroup and owned links for the lifetime of the attachment. Reusing a pathname must never retarget an existing link. State the boundary explicitly if two service invocations share a surviving cgroup. Offer observation only when exclusive enforcement attribution cannot be established.
- Ometsuke keeps the saved allowlist as a draft after replacement and requires a fresh seal for a new runtime instance. A future Compose deployment policy could follow a logical service after redeploy under a separately approved identity contract.

## Observation and decision

Use one versioned policy definition for preview and for the kernel representation. Normalize addresses with Go's `net/netip`. Include explicit family and network-order port handling, including an acceptance case for IPv4-mapped IPv6. Reject unspecified or ambiguous destinations, port zero, conflicting duplicate entries and accidental empty allowlists. Show loopback, DNS-over-TCP, proxies and remote management dependencies in the preview when observed. Only an explicit allow entry grants them.

Use workload-scoped cgroup socket-address hooks as the proposed Linux control. Each IP family tests the same immutable rule revision and shared mode. Attach both families in observation before offering a trial. Collect compact decision metadata from these hooks so a refused connect can be represented even if it never reaches a later TCP observation. Record the workload generation, observation time, destination, revision and verdict. Link to a Tetragon entry only when identity and timing can establish the relationship. Older ledger display strings do not supply destination proof. Replay may preview saved evidence. It has no host mutation path.

The Ometsuke domain owns the policy, preview and state transitions. A privileged Linux adapter behind an application port resolves and attaches to validated workloads. Keep link and map descriptors local to the smallest privileged component, never expose a generic attach or command endpoint, and retain loopback and mutation-token checks. Provide the shared port fake and the same adapter contract for real Linux and replay/unsupported behavior. macOS builds continue to support replay.

Publish the first outside-policy observation for a target, tuple and revision in the existing Alert workflow. Subsequent attempts update its count and last observation within the selected window. Learning traffic before a policy exists does not raise a deviation. Label what observation would have denied separately from what an active control refused. Reuse opt-in webhook delivery. An operator may investigate an alert without automatically opening a case or changing policy.

Historical preview evaluates the selected revision at each attempt's recorded UTC time for exception eligibility. The live evaluator translates fixed UTC exception deadlines into a bounded boot-time deadline at activation. A new boot invalidates the mapping. Explicitly label coverage gaps and intervals of unknown volume. Count an unclassified recorded observation individually only when a record exists.

## Activation, failure and recovery

Confirmed enforcement survives the daemon exiting while its original workload is running. A new container or unit generation requires fresh review. Persist the allowlist as a draft for operator reuse. Pin owned links and maps per host boot and cgroup generation. Local recovery must work with the daemon down.

- Bind every mutation to the reviewed policy revision and workload generation. Enabling a trial also requires the operator's seal and reason. Reject stale or competing updates. Write the operation and audit intent durably before activation, read back the result, and reconcile any incomplete intent after interruption.
- Stage a complete replacement before switching a single active-generation selector shared by both families. Stage failure leaves the old state intact. When the target or attachments change, disable the pending transition and surface uncertainty. Never remove another owner's program, firewall table or rules.
- The initial trial lasts 60 seconds. Enforce its deadline in the kernel using a boot-relative clock, independent of HTTP, database writes and a userspace timer. Expiry returns the trial to observation. For a change to an already enforced revision, expiry restores the preceding approved revision. Time-limited exceptions expire in the evaluator even while the browser is closed.
- On restart reconcile confirmed state with the pinned kernel objects and their generation. Never attach a saved enforcement decision to a replacement. A reboot destroys kernel attachments. Show a saved policy requiring fresh review separately from verified effective enforcement.
- During an approved revision, loss of one family keeps the verified family protected, reports the uncovered family and prevents new trials or confirmation. Loss of confidence in workload ownership instead releases all provably owned links for that binding, leaves any foreign link alone and marks the workload for fresh review. Telemetry loss alone does not change either kernel decision. Surface ring-buffer drops, sampling window bounds and interrupted observation periods.
- The privileged local recovery command independently verifies the pinned generation and ownership before restoring observation. Verify effective state before reporting recovery. Other network controls can still refuse a connection that this evaluator allows.

## API, storage and console

Extend the OpenAPI source with typed operations to list candidate workloads, read observation coverage and destinations, save an allowlist, preview, start a sealed trial, confirm, and restore. Return the effective state and revision after each mutation. Return conflict on stale review, and unavailable when the live control cannot be verified. Use bounded pages and idempotent operation identifiers for retries.

SQLite stores policy revisions, exceptions, scope identity, observation windows, bounded destination evidence and operation audit. Specify retention and report evictions. Keep data local. Reuse the existing audit, authenticated mutation path and Protection navigation. Add dark and light reference boards before modifying the operator-facing screens. Follow existing accessibility and visual verification in both themes.

## Evidence and release checks

- In the current mapper, socket arguments are formatted for display. The v1.8.0 protobuf carries typed family, protocol, address and port. Check new input at the boundary before storing proof. [Ometsuke mapper](../../../internal/adapter/shared/tetragonmap/args.go) · [Tetragon v1.8.0 schema](https://github.com/cilium/tetragon/blob/v1.8.0/api/v1/tetragon/tetragon.proto)
- Linux 6.12 source connects the IPv4 and IPv6 TCP pre-connect functions to the corresponding cgroup hooks. The lab preflight on 26 November found Debian kernel 6.12.118, cgroup v2, Docker 26.1.5 with the systemd driver, enabled cgroup BPF and bpffs. Monitor-only acceptance verified both families, mapped IPv4, scoped observations and isolation. The separately gated service trial verified real socket refusals, expiry with the daemon stopped and local recovery. [IPv4 TCP](https://github.com/torvalds/linux/blob/v6.12/net/ipv4/tcp_ipv4.c) · [IPv6 TCP](https://github.com/torvalds/linux/blob/v6.12/net/ipv6/tcp_ipv6.c) · [Guest results](../plans/2026-11-26-workload-egress.md#guest-verification)
- On 26 November the guest ran `go test -count=1 -v -run '^TestLabThreatToProtection$' ./e2e` against source revision `0bd9510`, with its live socket, the protection test enabled and the enforcement opt-in unset. The existing temporary-executable monitor scenario passed in 3.66 seconds. This is the baseline for the new work. It exercises the existing pathname-based monitor.
- Run a real binary and two disposable workloads on the Proxmox guest. In observation mode exercise allowed and outside-policy tuples on both families, exceptions, a second workload using the same destination, restart/recreation and observer loss. Include child processes, mapped addresses, missing credentials, missing hooks, native Linux services and Docker containers.
- Exercise seal, activation, failure after each state write, full rollback, stale retries, deadline and concurrent edits with the shared fake and binary e2e. A separately authorized private lab trial must demonstrate an actual scoped refusal, successful controls, exception expiry, rollback with an unavailable console and removal of only owned attachments before claiming prevention.
