# Recorded Tetragon events

Each `.jsonl` file is Tetragon's JSON export, one event per line, as `ometsuke -replay` reads it. A recording may have a sidecar, `<file>.containers.json`, that maps container IDs to a name and an image, standing in for the Docker lookup Ometsuke does not have yet.

The sidecar is keyed by the container ID exactly as the events carry it in `process.docker`: the first 31 characters of the full ID (Tetragon v1.8.0, `pkg/sensors/exec/procevents/proc.go`, `BpfContainerIdLength = 31`). The API accepts the 12-character short ID or the full 64-character one and matches it by prefix.

| File | What it is |
|---|---|
| `checkout-attack.jsonl` | Hand-written: a story of an attack in a container, in Tetragon's shape. 11 events. |
| `lab-docker-exec.jsonl` | Real: 53 events cut from the export of Tetragon v1.8.0 on a Debian 13 VM (kernel 6.12.118), 2026-11-25. |

## lab-docker-exec.jsonl

Recorded on the lab VM `ometsuke-lab` with the `tmp-binary-connect` policy loaded in monitor mode (a `tcp_connect` kprobe on binaries under `/tmp/`, tagged `severity:critical`). The lines are unchanged and in their original order:

- lines 1–3, 12:23:09: an SSH command `bash -c "…; docker --version"` run before Docker was installed. Both the shell and its fork exit with status 127.
- lines 4–5, 12:24:40: systemd starts containerd as `/proc/self/fd/16`, which replaces its own image with `/usr/bin/containerd` (an exec without the `clone` flag, same pid 17027).
- lines 6–31, from 12:27:55: host commands, then `/tmp/.h/hostfetch` (a copy of curl) connecting out (kprobe, line 17), then `docker run -d --name checkout-api debian:trixie-slim sleep infinity`. The runc init (pid 21420) replaces `/proc/self/exe` with `/dev/fd/6` (lines 25–27). The scenario's own `bash` started before the recording, so only the events' `parent` objects describe it.
- lines 32–51: `docker exec … /bin/sh -c "mkdir … && cp /usr/bin/bash /tmp/.x/kworkerd && … /tmp/.x/kworkerd -c 'exec 3<>/dev/tcp/1.1.1.1/443'"`; the kprobe of kworkerd connecting out is line 47.
- lines 52–53: `docker stop` kills the container's pid 1 (SIGKILL) and its shim exits.

The sidecar names the container `lab-scenario`, image `debian:trixie-slim`; its full ID is `79468db89ca1f24eedc282e9a74ba9342ccc977f9f6a867393ba020b956195d1`.

Reviewed before committing: no line carries `environment_variables` (Tetragon exports them only with `--enable-process-environment-variables`, off by default, `pkg/option/flags.go` at v1.8.0), and no argument, working directory or path holds a token, key or password. The host name, the user name `ometsuke`, the LAN address 192.168.8.197 and the Docker bridge address 172.17.0.2 are lab values and are kept; 1.1.1.1 is the public resolver the scenario connected to. The kprobe `sock_arg.cookie` values are kernel addresses of that VM's boot.

## hostile-case.jsonl

A hand-written, three-entry fixture for local display and disclosure tests. Its container, policy and argument strings contain inert markup and direction controls. The token is an invented test value. No command in the recording was run.

## scenario-download-run.jsonl

This synthetic replay preserves the event kinds, order and process relationships of the lab scenario `1-docker-exec-download-run.jsonl`. The transformation read all 129 records on the guest, including 50 execs, 73 exits and six probes. It generated new timestamps, process identifiers, container identifiers and host labels. A fixed vocabulary represents the copy, the executed file and the observed connection. Other command lines, environment data, network addresses and kernel arguments were discarded on the guest. The sidecar names the test container `web-frontend`.
