# Run Ometsuke as a systemd service

The Linux release archives include an optional service for one host. It serves the console on `127.0.0.1:7070`, connects to an existing Tetragon Unix socket and keeps its database, policy copies and operator link under `/var/lib/ometsuke`. Systemd restarts the process after a failure.

## Install and start

Run the following from an extracted, verified Linux release. The example uses the static system account and primary group `ometsuke`. On Debian, create that identity once if the name is available. If it already exists, check its owner, group memberships and intended use before reusing it.

```sh
sudo useradd --system --user-group --home-dir /var/lib/ometsuke \
  --no-create-home --shell /usr/sbin/nologin ometsuke
sudo install -o root -g root -m 0755 ./ometsuke /usr/local/bin/ometsuke
sudo install -o root -g root -m 0644 deploy/systemd/ometsuke.service \
  /etc/systemd/system/ometsuke.service
sudo systemctl daemon-reload
sudo systemd-analyze verify /etc/systemd/system/ometsuke.service
```

For live observation, confirm that this dedicated account already has permission to traverse the parent directory and connect to `/run/tetragon/tetragon.sock`. The Tetragon v1.8.0 API exposes event streaming and policy changes on that same socket. Granting access therefore gives the account authority to manage kernel policies through Tetragon. Coordinate that decision with the host administrator. Docker access is off by default. [Tetragon v1.8.0 API](https://github.com/cilium/tetragon/blob/v1.8.0/api/v1/tetragon/sensors.proto)

```sh
sudo systemctl enable --now ometsuke.service
systemctl status ometsuke.service
curl --fail --silent --output /dev/null http://127.0.0.1:7070/
```

Systemd creates the private state directory with mode `0700`. A trusted administrator can read the current operator URL in a private terminal with `sudo cat /var/lib/ometsuke/operator.url`. Ometsuke creates the file with mode `0600`, rotates the credential on startup and removes the file on graceful shutdown. Use the ordinary loopback URL for reader access. For a remote host, forward the same port over SSH and open the operator URL locally.

```sh
ssh -N -L 127.0.0.1:7070:127.0.0.1:7070 admin@server
```

## Configure paths and credentials

Use `sudo systemctl edit ometsuke.service` for local overrides. For example, to replay a recording instead of connecting to Tetragon, add this drop-in and restart the service.

```ini
[Service]
Environment=OMETSUKE_TETRAGON=
Environment=OMETSUKE_REPLAY=/srv/ometsuke/recordings/events.jsonl
```

Give the service account read access to the recording and its adjacent container sidecar, and search access to their parent directories. The unit has a private temporary directory and hides user home directories. Use an absolute path such as `/srv/ometsuke/recordings` for shared input files.

For optional settings and provider credentials, point `OMETSUKE_CONFIG` at an absolute path such as `/etc/ometsuke/config.env`. Use Ometsuke’s `NAME=VALUE` format, make the regular file readable by the service account only (mode `0600`) and protect its parent directory. The unit’s environment takes precedence over values in the config file. Set the operator’s display name with `OMETSUKE_OPERATOR` if seals should identify a named operator.

The state directory is writable inside the systemd filesystem sandbox. For a separate data volume, mount it at `/var/lib/ometsuke` with the same ownership and mode. Extra graphs and recordings need only read access. If policy copies must be stored elsewhere, provision that directory for the service account and grant it write access in a drop-in.

```ini
[Service]
Environment=OMETSUKE_POLICIES=/srv/ometsuke/policies
ReadWritePaths=/srv/ometsuke/policies
```

## Privileges and lifecycle

The service runs with an empty Linux capability bounding set, denies direct BPF system calls, and makes the cgroup hierarchy read-only. These settings suit collection from the Tetragon socket. To enable full cross-UID read-only memory VMA (`/proc/<pid>/maps`), open FD (`/proc/<pid>/fd`) and host DFIR inspection without running as root, install the optional capability drop-in [`deploy/systemd/ometsuke-forensics.conf`](https://github.com/egeominotti/ometsuke/blob/main/deploy/systemd/ometsuke-forensics.conf) under `/etc/systemd/system/ometsuke.service.d/forensics.conf` (`CAP_SYS_PTRACE` and `CAP_DAC_READ_SEARCH`). Ometsuke’s own workload firewall attachment requires a separately reviewed privileged deployment with host root, cgroup v2 and writable bpffs and runtime ownership paths. Specify the account, syscall and mount permissions in that deployment explicitly. A protected systemd workload also needs its own invocation guard. [Forensics guide](forensics.md) · [Workload firewall and recovery](workload-egress.md) · [Systemd execution settings](https://www.freedesktop.org/software/systemd/man/latest/systemd.exec.html)

To upgrade, stop the unit, back up its state, install the verified replacement binary and start the service. To remove it, run `sudo systemctl disable --now ometsuke.service`, remove the unit file you installed and run `sudo systemctl daemon-reload`. The private state directory persists for backup or migration. [Backup and recovery](backup-recovery.md)

## Native packages & distroless container

- **Debian/Ubuntu `.deb` (zero external tools):** Run `./deploy/packaging/build-deb.sh 0.2.0 amd64 ./ometsuke` to assemble an installable `.deb` bundling `/usr/local/bin/ometsuke`, the systemd unit, the optional read-only forensics capability drop-in, and `postinst`/`prerm` maintainer scripts.
- **RPM & nFPM (`deploy/packaging/nfpm.yaml`):** Build `.deb` and `.rpm` packages with `nfpm package -f deploy/packaging/nfpm.yaml -p rpm`.
- **Distroless container (`deploy/docker/Dockerfile`):** Multi-stage `CGO_ENABLED=0` static build on `gcr.io/distroless/static-debian12:nonroot` for Kubernetes or container hosts.
