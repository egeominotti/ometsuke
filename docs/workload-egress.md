# Outbound TCP control for one workload

Choose **Firewall** under **Enforce** in the main menu to see which destinations a Linux service or container attempts to reach. The console groups attempts by IP and TCP port. You can review a destination list, see which recorded attempts fall outside it, and authorize a trial for the selected workload generation.

The page identifies its data source. A live view uses the local host. Archived workloads and hosts without the Linux adapter show stored firewall records. A replay shows saved evidence. The bundled demo includes read-only sample connections for `checkout-demo.service`. The interactive demo simulates a workload and its firewall changes.

## Observe and review

1. Select a running Docker container or systemd service. Check the full workload key, generation and cgroup. Privileged containers and services without the invocation guard below support observation only.
2. Use the operator link for this run and enable observation. The link is in standard error by default, or in the private data directory’s `operator.url` file for the systemd installation. Check that IPv4 and IPv6 both report coverage. Observation allows connections to proceed. A record means the workload attempted a connection. It does not establish that the peer answered or that data was transferred.
3. Save the permitted destinations and apply the revision in observation. Enter literal unicast IPv4 or IPv6 addresses and individual ports. A list holds 1–128 pairs. An optional UTC expiry limits an exception. IPv4-mapped IPv6 addresses use the same entry as their IPv4 equivalents. Include any required loopback services, proxies and DNS-over-TCP endpoints.
4. Choose an observation interval of up to 24 hours. Compare the proposal against past attempts at their recorded times. Expand a destination to see the captured verdict and policy revision. Unknown attempts, lost samples and gaps affect the confidence of a preview. An empty window provides insufficient evidence.
5. Open **Alert** to investigate an outside-policy destination. The finding carries the workload generation, IP, port, revision and count. Subsequent matching attempts update the finding. The existing optional webhook uses the same delivery settings as other alerts. [Alert delivery](alerts.md)

## Activate a reviewed revision

Review the target, exact revision, expected impact and recovery command. Give the reason for a **60-second trial**. A second seal confirms the trial for this generation. A confirmed rule persists when Ometsuke exits. A trial that expires restores observation, or the preceding confirmed policy when testing a replacement. The kernel evaluates trial and exception deadlines even while the console is unavailable.

Stopping and recreating a workload requires a new review. A replacement Docker container with the same name can inherit the saved list as a draft. The host boot, workload identity and cgroup identify the effective binding. A host reboot requires fresh observation and approval. A missing IP-family attachment produces partial coverage and prevents another trial or confirmation. Restore observation for a partially enforced workload, then apply observation again to repair the hooks.

## Linux prerequisites and service identity

This adapter uses Linux cgroup v2, the cgroup IPv4 and IPv6 connect hooks, mounted bpffs at `/sys/fs/bpf`, and an owner-only Ometsuke data directory. Activation requires host root with access to the host cgroup and BPF mounts. Keep the binary, the data directory and the local manager under trusted administrator control. Ometsuke reads Docker identities from the configured local Engine socket. Systemd identity checks use the local system manager and its `ExecConditionEx` property.

For enforcement on a systemd service, install the following as its **first effective ExecCondition**, using the absolute installed binary, canonical data directory and literal unit name for this instance. The example protects `backup.service`. Preserve any existing conditions and their order after this guard.

```ini
[Service]
ExecCondition=+/usr/local/bin/ometsuke egress-prepare -data /var/lib/ometsuke -target systemd:backup.service
```

When the service starts, this guard releases the prior invocation's owned binding before the service's own commands can run. It must see the host's `/run`, bpffs and cgroup hierarchy. Keep it installed while protection is in use. A missing guard or an ambiguous cgroup makes enforcement unavailable. Overlapping workloads cannot both be activated.

## Recover locally

From a host root shell, supply the full key and generation shown in the workload detail. Keep these values with the approved change so they remain available during a console outage.

```sh
/usr/local/bin/ometsuke egress-restore -data /var/lib/ometsuke \
  -target systemd:backup.service -generation "$reviewed_generation"
```

For a container, use `docker:` followed by its full 64-character ID. The command verifies the owned pins, workload generation and resulting state. It reports observation when a verified hook remains and reports inactive when it has removed an interrupted installation. It works with the daemon stopped and leaves other workloads' programs in place. The canonical data-directory path identifies the Ometsuke owner. Keep it stable. Registry records under `/run/ometsuke-egress` and pins under `/sys/fs/bpf/ometsuke_egress` belong to the running kernel control. Preserve them during recovery.

Local recovery records the request and verified result for the audit log. The daemon imports receipts on its next live run. If the data volume is unavailable, supply its original canonical absolute path. The fallback receipts in `/run/ometsuke-egress-recovery` last for the current host boot. If the recovery command stops between changing the kernel and recording the result, the audit shows a request with an unverified outcome.

## Coverage and evidence

The control evaluates **new outbound TCP connection attempts** by sockets belonging to the workload cgroup or a descendant. Established connections, inbound traffic, UDP, Unix sockets, forwarded packets and sockets obtained from a different cgroup fall outside this scope. A connection through a proxy exposes the proxy's IP and port. The control cannot distinguish hostnames, encrypted content or individual HTTP requests to a shared endpoint.

On the Debian lab guest, a private service received `EPERM` on a denied connection while another process reached the same destination. With Ometsuke stopped, the unconfirmed trial expired after 60 seconds. A separately confirmed rule kept blocking IPv4 and IPv6 until local recovery. [Lab results](superpowers/plans/2026-11-26-workload-egress.md#guest-verification)

SQLite retains up to 1,024 recent evidence records per generation, pruning live observations older than 24 hours when sampled. The preview reports known losses and evictions. The ledger and the egress evidence have separate sources. A recording can show saved egress evidence from the same data directory. Opening a JSONL recording alone does not reconstruct missing egress observations. Replay is read-only.

The HTTP surface is `GET` and `PUT /api/v1/egress`. A mutation requires the current operator token, generation, review revision, reason and operation ID. Reuse an operation ID only to retry that exact request. Review conflicts in a fresh detail view before issuing a new change. [API contract](../api/openapi/egress.yaml)
