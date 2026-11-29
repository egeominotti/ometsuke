---
name: compose-dev-simulation
description: Use when testing Ometsuke end-to-end in local Docker Compose, debugging compose.dev.yaml, dev/lab, or fleet-sim Post-Quantum nodes, or when ./dev/ctl up, smoke, or simulate-all fails.
---

# Local Docker Compose Enterprise Simulation

## Overview

`compose.dev.yaml` runs a self-contained, capability-dropped, loopback-only simulation of the full Ometsuke enterprise stack — Tetragon gRPC replay, Docker metadata, 3 local alert receivers (webhook, SMTP, Telegram), 3 live Post-Quantum fleet agents (`fleet-sim`), Four-Eyes seals, Compliance, GitOps/WORM, and 28 MCP tools — without requiring Linux eBPF on macOS.

## Stack Architecture

| Service | Role |
|---|---|
| `simulator` | Synthetic Unix gRPC Tetragon + Docker sidecar + local webhook/SMTP/Telegram receivers |
| `console` | Real built `ometsuke` binary with embedded `web/dist`, SQLite, and `/mcp` |
| `ingress` | Authenticated loopback gateway (`127.0.0.1:7070`), enforces CSRF `Origin` + session cookie + `Ometsuke-Token` |
| `fleet-sim` | Enrolls 3 real PQ nodes (`dev-ai-gpu-01`, `dev-db-prod-02`, `dev-edge-03`), maintains Reverse RPC tunnels, seeds AI-agent & lateral movement telemetry |
| `initialize` | Configures fresh local alert channels and runs initial delivery check |

## Essential Commands

```sh
./dev/ctl up             # Build and start full stack (waits for initialize)
./dev/ctl simulate-all   # Run all 9 live enterprise simulations end-to-end
./dev/ctl smoke          # Inject unique alert and verify webhook + email + Telegram receipts
./dev/ctl link           # Print authenticated browser URL (treat as credential)
./dev/ctl open           # Open authenticated console in browser
./dev/ctl inbox          # Inspect messages accepted by synthetic receivers
./dev/ctl status         # Check container health
./dev/ctl logs           # Tail service logs
```

For a clean state reset (fresh SQLite volumes and fresh fleet enrollment), run `docker compose -f compose.dev.yaml down -v && ./dev/ctl up && ./dev/ctl simulate-all`.

## Programmatic API & Playwright Auth Flow

1. Extract `k` from `./dev/ctl link` (`http://127.0.0.1:7070/__dev/open#k=<KEY>`).
2. Exchange session cookie via `POST /__dev/session` with BOTH `Origin: http://127.0.0.1:7070` and `Ometsuke-Token: <KEY>` (returns `204` + `Set-Cookie`).
3. Include `Cookie`, `Origin: http://127.0.0.1:7070`, and `Ometsuke-Token: <KEY>` on all mutating requests. Missing `Origin` or missing `Ometsuke-Token` must return `403`.

## Common Pitfalls

- **`dev/Dockerfile.dockerignore`:** keep `!policies/` and `!policies/**` allowlisted so the Docker build embeds all 116 curated TracingPolicies.
- **Alert channel count:** `dev/lab/control.go` must check `>= 3` channels (7 enterprise channels exist; only webhook, email, and Telegram are configured locally).
- **Port collisions:** export `OMETSUKE_DEV_PORT=7071` and a distinct `COMPOSE_PROJECT_NAME` for parallel stacks.
