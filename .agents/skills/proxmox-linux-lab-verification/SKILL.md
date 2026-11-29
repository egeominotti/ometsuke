---
name: proxmox-linux-lab-verification
description: Use when verifying Tetragon eBPF TracingPolicies, Linux kernel/memory/DFIR collectors, SIGSTOP freeze-process, real Post-Quantum ometsuke agent enrollment, or release binaries on real Linux 6.12 hardware (Proxmox VM 140 ometsuke-lab).
---

# Proxmox Linux 6.12 Lab Verification (`ometsuke-lab`)

## Overview

macOS cannot run Linux eBPF or Cilium Tetragon. Anything involving real TracingPolicies, `/proc` memory/DFIR collectors, `SIGSTOP` process freezing, or Linux release binaries MUST be proven on the Debian 13 Proxmox guest `ometsuke-lab` (VMID 140, kernel `6.12.x`, Cilium Tetragon `v1.8.0`).

## Access & Isolation Rules

- **Reach VM 140** via Tailscale jump host `root@100.101.56.81` using `qm guest exec 140 -- bash -lc '...'` (add `--timeout 180` for longer runs).
- **Never disturb existing services:** if an `ometsuke` service is already listening on port `7070`, bind temporary test hubs to an isolated loopback port (e.g. `127.0.0.1:17070`) with a dedicated `-data /tmp/ometsuke-lab-test` directory.
- **Strictly monitor-only:** never switch a policy to `enforce` or kill real system processes without explicit maintainer approval.

## Fast SHA-256-Verified Binary Transfer

1. Cross-compile on macOS: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/ometsuke-linux-amd64 ./cmd/ometsuke`.
2. Record `shasum -a 256 /tmp/ometsuke-linux-amd64`.
3. `scp` to `root@100.101.56.81:/tmp/`, serve briefly on the internal bridge (`10.30.0.1`) via `python3 -m http.server` inside a `trap`-cleaned subshell, `curl` into `/tmp/ometsuke-lab-test/` inside VM 140, verify identical `sha256sum`, and delete `/tmp/ometsuke-linux-amd64` on both macOS and Proxmox host.

## Real Linux 6.12 Verification Checklist

1. **TracingPolicy load:** verify via `tetra tracingpolicy list -o json` that every test policy reports `"state": "TP_STATE_ENABLED"`, `"mode": "TP_MODE_MONITOR_ONLY"`, and empty error string (note uppercase proto enum names in Tetragon v1.8.0 JSON).
2. **Real `process_exec` triggers:** copy an actual ELF binary (e.g. `cp /bin/sh /tmp/.../claude`) rather than a `#!/bin/sh` script, because Linux `execve` resolves shebang scripts to `/usr/bin/dash`.
3. **Real `freeze-process` (`SIGSTOP`):** spawn a throwaway `/bin/sleep 180`, freeze via `POST /api/v1/actions/execute`, verify `/proc/<pid>/status` shows `State: T (stopped)`, inspect `/api/v1/memory/processes/<pid>`, then `SIGCONT` + `SIGTERM` cleanly.
4. **Real PQ fleet:** enroll isolated `ometsuke agent` daemons with `-insecure-allow-http` against `http://127.0.0.1:17070` and prove Reverse Live RPC succeeds across all nodes.
5. **Independent crypto check:** verify Ed25519 export headers and WORM `.tar.gz` signatures with `openssl pkeyutl -verify -pubin -keyform DER -rawin`.

## Mandatory Cleanup

Always run cleanup in a `finally` / `trap` block:
1. Delete ONLY the temporary policies you loaded (`tetra tracingpolicy delete <name>`).
2. Terminate all temporary hub, agent, and target processes.
3. Remove `/tmp/ometsuke-lab-test` and verify `tetra tracingpolicy list` shows zero leftover temporary policies (`CLEANUP_OK`).
