# Running Ometsuke beside Tetragon

The Tetragon Unix socket grants access to kernel policy operations. Membership in the group that can open the socket grants that authority to every member. Use a dedicated account and keep Ometsuke's HTTP listener on loopback. The [lab report](research/lab-validation-v0.1.0.md) records the root and group configurations verified on Debian 13.

## Start the console

The [installation guide](installation.md) covers user-local installation. To explore a synthetic ledger first, run `ometsuke demo` and open its printed URL. Stop the temporary process with Ctrl-C.

With Tetragon already running, a local console can be started with:

```sh
ometsuke -listen 127.0.0.1:7070 -data /var/lib/ometsuke \
  -tetragon unix:///var/run/tetragon/tetragon.sock \
  -tetragon-metrics http://127.0.0.1:2112/metrics
```

Create the data directory for the account that runs the service, with mode 0700. SQLite keeps entries, cases, seals and audit records there. A second process needs its own data directory. By default, Ometsuke prints the operator link once to standard error. With `-operator-link=file` it writes the URL to `<data>/operator.url` (0600). The directory must be private (0700). Each start rotates the token and orderly shutdown removes the file. An ordinary loopback URL opens a reader. The [systemd service guide](systemd.md) describes unattended startup. The [backup and recovery guide](backup-recovery.md) covers the ledger and a full installation.

For a remote Linux guest, forward the same port over SSH. The application still binds only to the guest's loopback address. A Proxmox host can serve as an SSH jump host:

```sh
ssh -N -J jump-user@proxmox-host \
  -L 127.0.0.1:7070:127.0.0.1:7070 guest-user@guest-address
```

With neither source flag, the First run screen accepts the local Unix socket and keeps the connection for the next start. To inspect a recording, pass `-replay` and its JSONL file. Replay reads container names from the adjacent `.containers.json` file. Kernel health and policy loading require a live socket.

## Run with a dedicated group

On the lab guest the default socket was `root:root`, mode 0660. The dedicated `ometsuke` account belonged to its own `ometsuke` group. On a host with that group, the following `tetragon.service` drop-in assigns the group each time the agent creates the socket:

```ini
[Service]
ExecStartPost=/usr/bin/timeout 20 /bin/sh -ec 'until test -S /var/run/tetragon/tetragon.sock; do sleep 0.1; done; exec /usr/bin/chgrp ometsuke /var/run/tetragon/tetragon.sock'
```

Apply a service change during a maintenance window. Reload systemd, restart Tetragon and check the resulting socket owner, group and mode. The lab agent published the socket after systemd started its post-start command. A bare `chgrp` raced with socket creation. The bounded wait above succeeded. Ometsuke also connected as root using a root-owned 0600 file, at the cost of broader host privileges.

## Configuration and credentials

Flags override the environment, which overrides the `NAME=VALUE` file selected by `-config` or `OMETSUKE_CONFIG`. Restrict that file to its owner with mode 0600. A minimal live configuration is:

```dotenv
OMETSUKE_LISTEN=127.0.0.1:7070
OMETSUKE_TETRAGON=unix:///var/run/tetragon/tetragon.sock
OMETSUKE_TETRAGON_METRICS=http://127.0.0.1:2112/metrics
OMETSUKE_DOCKER=off
```

Use `-docker unix:///var/run/docker.sock` for Docker name resolution when the service account already has access. Access to the Docker socket is privileged. Without it, the ledger retains container IDs. The metrics URL is optional. Ometsuke can count local stream and ledger losses while the agent's own counters require its loopback metrics endpoint.

The [language model guide](language-models.md) lists local and hosted protocols, output formats and credentials.

The Settings screen shows the active source, model choices, credential provenance and budget. A graph pins its judge and version. Configure service credentials only where external processing is intended. The [security model](../SECURITY.md) describes the outbound data boundary.

## Investigate an observation

Open **Threat signals**, select an observation and follow its evidence links. Compare its host, executable and process ancestry with the activity you expected. **AI help** explains the selected evidence. For a temporary executable with a correlated TCP connect observation, review the prepared response and its executable selector before sealing a load in watch mode. The procedure includes a positive control, a negative control and the policy status to inspect. [Threat investigation](threat-investigation.md)

In **Protection**, arm automatic monitoring for one eligible policy after reviewing its selectors. The baseline begins at arming time. A later increase in its withheld intervention counters opens a review, which can be inspected in **Audit log**. If the profile pauses after reconnection or a changed load, verify the live policy before arming again. Disarming the profile leaves the policy in its current kernel mode. [Operating the protection profile](threat-investigation.md#operating-the-protection-profile)

For unattended investigation, open **Autonomous investigation** and specify the directory whose executables must not initiate socket connections. Once a proposal is ready, review its exact pathname and effect, then enter the path and your reason to authorize connection blocking. Inspect its scope, target state and kernel counters as separate facts. A model refusal, an outage or missing evidence can leave a target in monitor mode. [Autonomous protection](autonomous-protection.md)

Open **Model usage** to inspect language-model and judge consumption for a UTC interval. Separate provider-reported counts from estimates and look for calls with missing usage before comparing the local estimate with a provider invoice. [Model accounting](language-models.md)

## Policies, cases and MCP

In **Policies → Guided setup**, choose file opens or TCP connections. For file opens, enter a file or directory. For connections, enter the path to an executable or a directory of executables. Directory matching includes descendants. Give the policy a name and select **Review policy**. The console shows the generated YAML and its schema validation. Use **Change settings** to revise it. Enter a reason and choose **Seal and load** to start collecting matches. The detail page reports whether the hook loaded. These presets only record events. For other hooks, use **Load a policy** to enter YAML. Switching an eligible policy to enforcement requires its exact name and a new human seal. After reconnection Ometsuke reconciles its kept copies in monitor mode. Review the audit history before resealing. A case seal records the operator's decision. It does not itself change a kernel policy.

MCP is off by default. Start the binary with `-mcp` to expose the read-only interface on the same loopback listener. Local clients that speak stdio can use `ometsuke mcp-stdio -server http://127.0.0.1:7070/mcp`. MCP tools cannot seal a case, load a policy or change its mode.
