# Local development with Docker Compose

The lab runs the embedded console, HTTP API, decision graph, SQLite ledger and alert workers. Its dependencies run locally on synthetic data. The first startup configures three receivers, generates an observation and checks that the same alert ID reached the webhook, SMTP mailbox and Telegram Bot API simulator.

## Start and open the dashboard

Install Docker with Compose v2.26 or newer. From the repository root, run:

```sh
./dev/ctl up
./dev/ctl open
```

The browser opens the **Alert** page as the dev operator. On a headless machine, use `./dev/ctl link`. Treat that URL as a credential. The default host port is 7070. To run alongside another console, export `OMETSUKE_DEV_PORT=7071` before starting the stack. Keep the same port for subsequent commands. Docker builds the React dashboard with Bun 1.4.4 and the frozen web lockfile. It downloads build dependencies on first use. Repeating `up` rebuilds changed Go and web sources with the pinned dependencies.

Under the hood the commands run `docker compose -f compose.dev.yaml`. The equivalent startup and readiness check are:

```sh
docker compose -f compose.dev.yaml up --build -d
docker wait "$(docker compose -f compose.dev.yaml ps --all --quiet initialize)"
docker compose -f compose.dev.yaml logs initialize
docker compose -f compose.dev.yaml exec simulator /lab link
```

## Try the operator workflow

1. Open **Alert** to see the delivery settings. The newest synthetic event links to its ledger entry and lists a separate receipt for each enabled channel.
2. In the same browser, open `/__dev/inbox` on the same host and port to see what each receiver actually accepted. `./dev/ctl inbox` shows the same messages as JSON.
3. Change a channel's enabled state and save. Run `./dev/ctl emit` and refresh Alert to inspect the new event and its receipts. Re-enable all three local destinations for the smoke check.
4. Run `./dev/ctl smoke` to inject another unique event. It checks the API receipts and all three receiver bodies against that event's alert ID. Its exit code is nonzero when a receiver fails to record the message.
5. Run `./dev/ctl simulate-all` to run the full 9-stage enterprise simulation against the live Compose stack: it verifies the 3 live Post-Quantum (`ML-DSA-65 + ML-KEM-768 + Ed25519 + X25519`) fleet agents (`dev-ai-gpu-01`, `dev-db-prod-02`, `dev-edge-03`) started by `fleet-sim`, triggers Ring 0 AI-agent prompt-injection telemetry and cross-node lateral movement correlation, tests a monitor-only canary policy rollout across the fleet, proves Four-Eyes cryptographic dual-seal rejection of self-approval and Ed25519 cosigning by a distinct second operator, checks EU NIS2 / DORA / EU AI Act / SOC 2 / ISO 27001 compliance readiness and Ed25519-signed exports, generates ArgoCD/Flux GitOps manifests, downloads and verifies a WORM `.tar.gz` audit archive, and lists all 28 read-only MCP tools.

| Integration | Lab implementation |
|---|---|
| Tetragon and Docker | A Unix gRPC simulator streams the synthetic checkout recording, then accepts new fixture events. A second Unix socket answers container metadata requests from its sidecar fixture. Metrics come from a checked-in sample. |
| Post-Quantum fleet (`fleet-sim`) | Three live fleet agents (`dev-ai-gpu-01`, `dev-db-prod-02`, `dev-edge-03`) enroll via real single-use tokens, establish hybrid PQ reverse RPC tunnels, and stream AI-agent and cross-node lateral movement telemetry. |
| Workload firewall | The dashboard shows a synthetic, archived workload with its TCP history. Kernel control, packet filtering and enforcement require a real Linux lab. |
| Judge and model | Local HTTP services return deterministic judge and explanation responses. A displayed probability is fixture data. |
| Webhook | `http://127.0.0.1:18880/webhook`. |
| SMTP | Host `127.0.0.1`, port `2525`, local loopback mode, empty username and password. Use `ometsuke@example.test` and `developer@example.test` as the sender and recipient. |
| Telegram | The synthetic token `123456:ometsuke_simulator` and chat ID `-10042` route through a local Bot API receiver. |
| MCP | The console includes its read-only MCP endpoint. Host requests use the authenticated gateway. |

Loopback addresses in this table are inside the isolated simulator namespace. Only the authenticated browser endpoint is published, on the host's loopback interface. The console and receivers share a network namespace with its external network disabled. Ingress can reach the authentication gateway through a dedicated Unix socket. The stack runs under UID 10001 with all Linux capabilities dropped. Its volumes contain its own sockets and data.

## Restart and inspect

`./dev/ctl status` lists every service. Compose checks the simulator, the console’s agent connection and the browser entry page through ingress every eight seconds. Initialization waits for all three. An exited `initialize` with status 0 means the startup task succeeded. `./dev/ctl logs` shows recent service logs. When the console restarts, `./dev/ctl open` obtains the new operator session.

`./dev/ctl down` stops the stack and preserves its named volumes. Ledger entries, receipts, revisions and channel configuration persist across restarts. Initialization touches only channels that have never been configured. The receivers keep their most recent 256 messages in memory and start empty when the simulator restarts.

For an independent clean run, choose a new Compose project name and a free host port. This creates a separate set of volumes.

```sh
export COMPOSE_PROJECT_NAME=ometsuke-dev-fresh OMETSUKE_DEV_PORT=7072
./dev/ctl up
./dev/ctl open
```

## Work on the dashboard

With the stack running, use `./dev/ctl dev` to start Vite with Bun and hot reload against the live lab API. Open the private port-5173 link it prints. Stopping Vite leaves the Compose stack running.

From `web/`, install dependencies with `bun install --frozen-lockfile`. Run `bun check` to check the complete TypeScript project. The native `bun fmt` formats the workspace, and `bun fmt <path>` formats a chosen file or directory. CI uses `bun run fmt:check` to check the migrated tooling and Alert screen files without rewriting them. Use `bun run --bun dev:fixtures` for a Vite dev server with hot reload and synthetic fixtures.

See [alert delivery](alerts.md) for production destinations and [lab verification](../CONTRIBUTING.md#lab-verification) for real Linux agent checks.
