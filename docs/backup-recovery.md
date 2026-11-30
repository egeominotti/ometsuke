# Back up and recover a single-host installation

## Copy the running ledger

Run the command as the service account or an administrator with read access to the database and its WAL. The command must also be able to list and traverse the data directory and its subdirectories to detect alternate mounts of the same files. Choose a new file outside that tree on a private filesystem with room for a second copy of the ledger.

```sh
umask 077
backup_dir=$(mktemp -d /var/backups/ometsuke.XXXXXXXX)
ometsuke backup-ledger -data /var/lib/ometsuke -out "$backup_dir/ometsuke.db"
(cd "$backup_dir" && sha256sum ometsuke.db > SHA256SUMS)
```

Use a backup parent writable by the service account or run as the host administrator. The command reads a consistent SQLite snapshot, including committed writes still in the WAL. It checks database integrity before publishing one mode-0600 file. An existing destination is refused. Allow space for WAL growth while copying a busy database. The default timeout is five minutes. Set `-timeout` to a positive duration appropriate for the database and available space. Transfer completed backups through your existing encrypted backup system and restrict access like the original event data.

The ledger includes events, audit history, cases, queued alerts and saved firewall reviews. Provider configuration and credentials can also live in private files. The kernel owns active firewall attachments. A ledger snapshot alone cannot reproduce either the full provider setup or the active kernel state.

During a live backup the service coordinates opening the SQLite read transaction with startup and shutdown. If the running binary predates this coordination, stop it before using the command. Keep the instance lock files in place.

The command also accepts an initialized data directory while Ometsuke is stopped. An offline copy holds the instance lock until it finishes. Run offline backups one at a time and wait for completion before starting the daemon. If a crash left a WAL or rollback journal, allow additional temporary space for a private copy of the database and journal. Keep the original files together for recovery.

## Preserve the installation before an upgrade

Use a maintenance window to stop the console cleanly and pause other writers to its data directory, including local recovery commands. Keep a copy of the installed binary or its verified release archive. Archive the entire data directory while the process is stopped so the provider files and database agree on the same configuration revision.

```sh
umask 077
backup_dir=$(mktemp -d /var/backups/ometsuke-full.XXXXXXXX)
tar -C /var/lib/ometsuke --exclude='./operator.url' --exclude='./.operator-link-*' \
  -czf "$backup_dir/state.tar.gz" .
(cd "$backup_dir" && sha256sum state.tar.gz > SHA256SUMS)
```

Also preserve any external `-config`, policy directory, graph directory, unit overrides and environment credentials using the same access controls. Keep `providers.json.pending` when present. The startup journal selects the file matching the ledger revision. Set a retention period and keep a protected copy outside the host. Deploy the newer binary only after checking that the latest backup can be read.

## Rehearse recovery

Verify the checksums from a trusted backup location. Extract a trusted archive as the service account into a **new, empty** mode-0700 directory. For a ledger-only drill, copy the snapshot into that directory as `ometsuke.db` with mode 0600. If the ledger records dashboard provider edits, use the matching private provider files from a coordinated full backup.

```sh
(cd "$backup_dir" && sha256sum -c SHA256SUMS)
restore_dir=$(mktemp -d)
tar -xzf "$backup_dir/state.tar.gz" -C "$restore_dir"
```

Use a disposable, network-isolated Linux environment for the rehearsal. Use the matching application version, an empty local replay file, Docker disabled and a separate loopback port. Keep live agent sockets and external receivers inaccessible. Replaying a restored database can resume queued deliveries or model work. Compare event counts, case IDs, recent audit entries and saved provider settings against the original. Verify that an operator link issued by the old process is refused.

For an actual rollback, stop the newer binary and preserve its data directory separately. Restore the pre-upgrade files and matching binary at the original trusted locations with their owner and modes. Check Health, the last audit entries, the alert outbox and current kernel coverage after startup. Review active workload identities and each enforcement decision separately. A database rollback does not rewind the kernel or recall a delivered webhook. [Workload firewall recovery](workload-egress.md#recover-locally)

## Active-Passive HA Hot Standby Sync

For warm standby failover without external database clustering, an authenticated admin endpoint (`GET /api/v1/admin/ledger-snapshot`) streams an online, integrity-checked (`PRAGMA integrity_check(1)`) SQLite snapshot with `X-Ometsuke-Snapshot-SHA256` and `X-Ometsuke-Signature` (Ed25519) headers.

Run `ometsuke standby-sync` on the standby hub to pull snapshots periodically, verify SHA-256 and SQLite header magic, and atomically swap the local database file:

```sh
OMETSUKE_STANDBY_TOKEN="<admin-token>" \
  ometsuke standby-sync \
    -hub https://primary-hub.internal:7070 \
    -dest /var/lib/ometsuke-standby/ledger.db \
    -interval 60s
```
