# Single-host production acceptance

The deployment target is one trusted Linux server with a loopback console. Operational acceptance includes recovery from an interrupted process, installation from the release archive and restoration of operator data in isolation. The workload firewall retains its separate approval boundary. [Workload control design](../specs/2026-11-26-workload-egress-design.md)

| Area | Acceptance check |
|---|---|
| Operator access | Start the built binary with private link delivery, verify file permissions and session acceptance, terminate it abruptly, restart it and check that the old token receives HTTP 403. Verify that a shared data directory is refused before creating any application files. |
| Service supervision | Run a disposable systemd unit using the shipped service restrictions, an unprivileged account and a separate data directory. Check startup, stop, effective permissions and absence of the token in the journal. |
| Hot ledger backup | Hold committed rows in the live WAL, back up through the binary, verify the resulting SQLite file and recover those rows through a separate instance. Check concurrent publication, cancellation, unsuitable paths, corruption and existing destinations. |
| Full installation recovery | Exercise a private provider configuration and a synthetic ledger. Stop the instance and recover the cold archive in an isolated network namespace. Compare ledger entries, audit rows and provider settings after startup. |
| Firewall regressions | Verify address validation, sample preview boundaries, allowed and outside-policy observation on Docker and rollback of a systemd replacement trial with the daemon stopped. Keep Docker enforcement behind its own explicit opt-in. |
| Packaging | Rebuild the embedded console from locked sources, run the Go and browser suites and check Linux and macOS archives. Linux archives carry the example service. Published tags and public CI belong to the maintainer's release process. |

The [deployment guide](../../systemd.md), [recovery guide](../../backup-recovery.md) and [guest observations](../../research/lab-validation-v0.1.0.md#single-host-deployment-and-recovery-checks-after-v010) describe the runtime procedures and recorded results.
