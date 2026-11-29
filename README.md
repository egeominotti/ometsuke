<p align="center">
  <img src="brand/ometsuke-lockup.svg" alt="Ometsuke" width="640">
</p>

<p align="center">
  <a href="https://github.com/egeominotti/ometsuke/actions/workflows/ci.yml"><img src="https://github.com/egeominotti/ometsuke/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
</p>

# Ometsuke

Ometsuke helps a Linux operator investigate possible intrusions using events from Tetragon, the eBPF runtime security agent. For example, if a program starts under `/var/tmp` and the same execution later reaches a TCP connect hook, **Threat signals** links both events. Open the process history, ask the AI to explain what the evidence supports, or prepare a policy scoped to the observed executable. [Threat investigation guide](docs/threat-investigation.md) · [Tetragon](https://github.com/cilium/tetragon)

In a controlled test, an unapproved deployment and a legitimate maintenance job produced equivalent kernel observations. DeepSeek Flash correctly left intent open in both cases. The same test checks which observations can support a scoped policy. [Defensive evaluation and controls](docs/research/defensive-evaluation.md)

The live console combines a local event ledger, process lineage, decision graphs, policy status and audit history. A judge can assign probabilities to specific graph questions. **AI help** explains the current page or selection and cites the facts used in its answer.

Choose **Manual control** to investigate each lead yourself. **Automatic monitoring** watches one reviewed policy for a new intervention it would have taken, then opens a proposal and records the evidence. An operator can inspect that proposal and approve a kernel mode change. **Autonomous investigation** monitors a temporary directory, correlates activity and asks the configured model to assess each exact response. The operator reviews the evidence and approves connection blocking for a specific executable. [Autonomous protection](docs/autonomous-protection.md) · [Protection workflow](docs/threat-investigation.md#operating-the-protection-profile)

Operator-initiated policy loads and mode changes require a reason and seal. Sealing a case records the decision. The operator carries out any proposed process or container action separately. [Runtime and security model](docs/architecture/runtime.md)

The name comes from the *ōmetsuke* (大目付), the chief inspectors of the Tokugawa shogunate.

## Status

**v0.1.0 connects every section of the console to its API.** It can run beside Tetragon on Linux or replay a recording, and it embeds the web console in a single binary.

| Area | Available |
|---|---|
| Overview, Events and Process tree | Event density over 1, 5, 15, 30 or 60 recorded minutes, or the current minute in real time, SQLite ledger with host/node filtering, live updates, folded `exec` process lineage and container names/overlay diffs when Docker is available |
| Threat signals | Local correlation of temporary executable starts, TCP connect attempts and credential-file observations, with links to each supporting entry and a scoped policy draft |
| Alert | Local findings and evidence with independent webhook, SMTP email, Telegram, Slack, PagerDuty, Syslog (RFC 5424) and OTLP/HTTP notifications. Open **Watch → Alert → Notification channels** to configure delivery and inspect per-channel receipts. [Configure delivery](docs/alerts.md) |
| Decisions and graphs | Interactive DAG maps, `investigated` LLM graph steps (`J-7`), comparative replay across revisions or thresholds (`J-8`), live sealed graph editor (`J-9`), curated graph catalog, case evidence, case policy drafts (`E-8`) and sealed response actions (`E-7`) |
| Firewall | Observe outbound TCP by container or service. Review allowed destinations, authorize a 60-second trial and restore access locally. Open **Enforce → Firewall**. [Operator guide](docs/workload-egress.md) |
| Protection | Automatic review of one verified load, or AI-assisted investigation and individually approved socket responses in a named temporary directory |
| Policies, Nodes and Health | Curated monitor-first policy catalog, unproven MCP agent policy drafts, guided watch setup, live status, editable copies, schema validation, sealed mode changes, multi-node fleet management (`S-8`), event loss and kernel feature probes |
| Audit log, Auth, Settings and Model usage | Append-only audit and NDJSON export, optional OIDC/bearer RBAC sign-in (`S-7`), provider settings, token counts, HTTP attempts, latency and estimated cost |
| MCP | Nine read-only tools plus two audited non-enforcing proposal tools (`policy_propose`, `case_recommend`, `A-4`/`A-5`) on loopback, disabled by default |

Open **Settings → Model providers** with the operator link to select an LLM or judge, set its endpoint and credential, and adjust the daily budget. Changes apply to new calls and survive restart. Sections that need a live agent or a configured provider say what is missing. The [roadmap](docs/superpowers/plans/README.md) lists the actions and controls still deferred. The scope of real-kernel verification is recorded in the [lab report](docs/research/lab-validation-v0.1.0.md).

Use **AI help** in the current view, including first run, the audit log and provider configuration. The local guide is available before a model is configured. Open **Decision graphs** to follow a question to each possible outcome. Select a step to inspect its rule. When a case followed that revision, its highlighted route links to the recorded evidence. In **Policies**, choose **Suggest a watch policy**, describe what you want to observe, and review the cited activity and exact target before approving a load. [Model configuration and assistance](docs/language-models.md)

## Screenshots

All screenshots show the embedded binary at 1440×1000. Overview and Events use the hand-written checkout recording. Process tree uses the Tetragon lab recording. Threat signals and Decision graphs show the findings, installed graph and recorded route for a hand-written three-event case. Alert shows the notification channels and linked evidence for the synthetic triage controls. Case, Policies and Health show a live monitor-only session on the Proxmox guest. Model usage shows actual DeepSeek Flash requests on synthetic evidence. The console follows the operating system theme unless the operator selects one.

| | Dark | Light |
|---|---|---|
| Overview | [<img src="docs/screenshots/overview-dark.png" alt="Overview, dark theme" width="420">](docs/screenshots/overview-dark.png) | [<img src="docs/screenshots/overview-light.png" alt="Overview, light theme" width="420">](docs/screenshots/overview-light.png) |
| Events | [<img src="docs/screenshots/events-dark.png" alt="Events with a kprobe entry selected, dark theme" width="420">](docs/screenshots/events-dark.png) | [<img src="docs/screenshots/events-light.png" alt="Events with a kprobe entry selected, light theme" width="420">](docs/screenshots/events-light.png) |
| Process tree | [<img src="docs/screenshots/process-tree-dark.png" alt="Process tree of the lab container, dark theme" width="420">](docs/screenshots/process-tree-dark.png) | [<img src="docs/screenshots/process-tree-light.png" alt="Process tree of the lab container, light theme" width="420">](docs/screenshots/process-tree-light.png) |
| Case | [<img src="docs/screenshots/case-dark.png" alt="Case, dark theme" width="420">](docs/screenshots/case-dark.png) | [<img src="docs/screenshots/case-light.png" alt="Case, light theme" width="420">](docs/screenshots/case-light.png) |
| Threat signals | [<img src="docs/screenshots/threats-dark.png" alt="Evidence and policy actions for a temporary executable, dark theme" width="420">](docs/screenshots/threats-dark.png) | [<img src="docs/screenshots/threats-light.png" alt="Evidence and policy actions for a temporary executable, light theme" width="420">](docs/screenshots/threats-light.png) |
| Alert | [<img src="docs/screenshots/alert-dark.png" alt="Notification channels and a finding with two linked ledger entries, dark theme" width="420">](docs/screenshots/alert-dark.png) | [<img src="docs/screenshots/alert-light.png" alt="Notification channels and a finding with two linked ledger entries, light theme" width="420">](docs/screenshots/alert-light.png) |
| Decision graphs | [<img src="docs/screenshots/graphs-dark.png" alt="Decision graph with a recorded case route, dark theme" width="420">](docs/screenshots/graphs-dark.png) | [<img src="docs/screenshots/graphs-light.png" alt="Decision graph with a recorded case route, light theme" width="420">](docs/screenshots/graphs-light.png) |
| Policy | [<img src="docs/screenshots/policy-dark.png" alt="Policy, dark theme" width="420">](docs/screenshots/policy-dark.png) | [<img src="docs/screenshots/policy-light.png" alt="Policy, light theme" width="420">](docs/screenshots/policy-light.png) |
| Health | [<img src="docs/screenshots/health-dark.png" alt="Health, dark theme" width="420">](docs/screenshots/health-dark.png) | [<img src="docs/screenshots/health-light.png" alt="Health, light theme" width="420">](docs/screenshots/health-light.png) |
| Model usage | [<img src="docs/screenshots/model-usage-dark.png" alt="DeepSeek calls and token accounting in the dark theme" width="420">](docs/screenshots/model-usage-dark.png) | [<img src="docs/screenshots/model-usage-light.png" alt="DeepSeek calls and token accounting in the light theme" width="420">](docs/screenshots/model-usage-light.png) |

## Install and try it

From this source checkout, run the user-local installer. It needs Go and uses the embedded web console.

```sh
./scripts/install.sh
"$HOME/.local/bin/ometsuke" demo
```

In a verified release archive, run `./install.sh` or launch `./ometsuke demo` directly. The demo opens an isolated ledger of 11 synthetic events and prints a loopback link. The bundled Firewall demo shows allowed and outside-policy TCP attempts for `checkout-demo.service`. It runs without Tetragon, Docker or provider credentials. Press Ctrl-C to close it. For live events, start `ometsuke` on the Linux host and connect its Tetragon socket on the first-run screen. [Installation](docs/installation.md) · [Running on Linux](docs/operations.md)

To configure each notification channel against a local receiver and inspect deliveries from synthetic activity, start the development stack from the source checkout. [Docker Compose lab](docs/development-compose.md)

## Quick start with a recording

Releases are built for linux/amd64, linux/arm64 and darwin/arm64. Each archive unpacks into one directory named like it, `ometsuke_<version>_<os>_<arch>/`, holding the binary, `LICENSE`, `THIRD_PARTY_NOTICES`, this README, the changelog and a `recordings/` directory with replay fixtures and their provenance.

```sh
VERSION=v0.1.0
ARCHIVE=ometsuke_${VERSION}_linux_amd64.tar.gz   # or _linux_arm64, _darwin_arm64

gh release download "$VERSION" --repo egeominotti/ometsuke -p "$ARCHIVE" -p checksums.txt

# Verify before running (see "Verifying a release" below).
sha256sum --ignore-missing -c checksums.txt      # macOS: shasum -a 256 --ignore-missing -c checksums.txt
# Only for a release made while the repository is public (its notes say so):
gh attestation verify "$ARCHIVE" --repo egeominotti/ometsuke \
  --signer-workflow egeominotti/ometsuke/.github/workflows/release.yml \
  --source-ref "refs/tags/$VERSION" --deny-self-hosted-runners

tar -xzf "$ARCHIVE"
cd "${ARCHIVE%.tar.gz}"
./ometsuke -replay recordings/lab-docker-exec.jsonl
```

Open the link printed to standard error. Its fragment carries this run's mutation token. The plain loopback URL opens the same console for reading. The archive includes a 53-event Debian lab recording and a shorter synthetic recording. [Recordings](testdata/recordings/README.md) · [Security policy](SECURITY.md)

## Quick start beside Tetragon on Linux

Use a Linux archive and an account allowed to open the local Tetragon socket. Membership in that socket's group grants authority to change kernel policy. [Operations guide](docs/operations.md) · [Tetragon operations research](docs/research/tetragon-operations.md)

```sh
./ometsuke -tetragon unix:///var/run/tetragon/tetragon.sock
```

Open the link the binary prints. To connect from the first-run screen, start with neither `-tetragon` nor `-replay`. Configure Tetragon's loopback metrics endpoint and pass `-tetragon-metrics` to measure losses inside the agent. [Operations guide](docs/operations.md)

## Configuration

Flags override the environment, which overrides the optional `KEY=VALUE` configuration file. The file must be a regular file of mode `0600`. Put credentials in the environment or that file. Settings displays their source.

| Flag | Environment | Default | Meaning |
|---|---|---|---|
| `-tetragon` | `OMETSUKE_TETRAGON` | | The live Tetragon agent, `unix://` and an absolute path, such as `unix:///var/run/tetragon/tetragon.sock`. Excludes `-replay`. With neither, Ometsuke connects to the socket the first run screen kept, or opens on the first run screen |
| `-tetragon-filter` | `OMETSUKE_TETRAGON_FILTER` | | A CEL expression Tetragon applies to the events it sends; one it refuses stops Ometsuke with Tetragon's message |
| `-tetragon-metrics` | `OMETSUKE_TETRAGON_METRICS` | unset | Loopback HTTP endpoint used to measure loss inside Tetragon |
| `-docker` | `OMETSUKE_DOCKER` | `unix:///var/run/docker.sock` | Docker socket for live container names and images, or `off`. The socket is selected at start |
| `-replay` | `OMETSUKE_REPLAY` | | Tetragon JSON export to ingest (`tetra getevents -o json`, one event per line). Excludes `-tetragon` |
| `-replay-speed` | `OMETSUKE_REPLAY_SPEED` | `0` | Replay speed factor: the recorded gaps are divided by it, so `2` replays twice as fast; `0` is as fast as possible |
| `-listen` | `OMETSUKE_LISTEN` | `127.0.0.1:7070` | Address of the API and the console; must be loopback |
| `-data` | `OMETSUKE_DATA` | `./ometsuke-data` | Directory of the database; created `0700` if missing, the files in it `0600` |
| `-policies` | `OMETSUKE_POLICIES` | `<data>/policies` | Directory of YAML policy copies imported at startup |
| `-graphs` | `OMETSUKE_GRAPHS` | embedded graph | Directory of graph definitions, including revisions that replace an embedded graph by name |
| `-operator` | `OMETSUKE_OPERATOR` | account name | Name recorded on operator seals |
| `-operator-link` | `OMETSUKE_OPERATOR_LINK` | `stderr` | `file` delivers the URL only in `<data>/operator.url` (0600) under a mode-0700 data directory |
| `-config` | `OMETSUKE_CONFIG` | unset | Owner-only configuration file |
| `-mcp` | `OMETSUKE_MCP` | false | Serve read-only MCP tools at `/mcp` |
| | `OMETSUKE_JUDGE` | first configured judge, jev first | `jev` or `liquid`. The provider and version must match the graph's pin |
| | `TYPESAFE_API_KEY` | unset | Credential for jev |
| | `LIQUID_API_KEY` | unset | Credential for Liquid AI |
| | `OMETSUKE_LLM_PROVIDER` | `anthropic` | `anthropic`, `openai-chat`, `openai-responses`, `gemini` or `ollama` |
| | `OMETSUKE_LLM_BASE_URL` | protocol default | API base, including its version if required |
| | `OMETSUKE_LLM_API_KEY` | unset | Credential dedicated to the selected endpoint |
| | `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GEMINI_API_KEY` | unset | Provider credentials for their canonical endpoints |
| | `OMETSUKE_LLM_FORMAT` | `schema` | `schema`, `json` or `prompt`; every response is validated locally |
| | `TYPESAFE_BASE_URL`, `LIQUID_BASE_URL`, `ANTHROPIC_BASE_URL` | provider endpoints | Optional HTTPS endpoint overrides. HTTP overrides require loopback |
| | `OMETSUKE_LLM_MODEL` | `claude-opus-5-5` | Exact model ID. Providers other than Anthropic require an explicit ID |
| | `OMETSUKE_BUDGET_USD` | `1.00` | Daily cap on the estimated cost of model calls in US dollars |
| | `OMETSUKE_BUDGET_WHEN_OUT` | `person` | `person` sends uncertain entries for review. `record` keeps the entry in the ledger |
| `-version` | | | Print the version and exit |

Local model servers and gateways can use any supported protocol. [Language model configuration and examples](docs/language-models.md)

With `-mcp`, connect a Streamable HTTP client to `http://127.0.0.1:7070/mcp`. Stdio clients can run `ometsuke mcp-stdio -server http://127.0.0.1:7070/mcp`. [MCP architecture](docs/architecture/adapters.md#2-driving-adapters)

### What leaves the host

When a matching judge is configured, a judged graph step can send its proposition and a bounded, redacted evidence document. When the language model is configured, it can receive equivalent evidence for explanations, entry insights and operator questions. A recording can also trigger these calls. Use `ometsuke demo` for a replay isolated from your normal service configuration. Redaction covers known patterns. Keep secrets out of arguments. [Evidence and disclosure](docs/decision-graph.md) · [Security policy](SECURITY.md)

Each enabled notification channel sends the alert ID, kind, severity and observation time to its configured receiver. [Alert delivery](docs/alerts.md)

### Verifying a release

Every release carries, next to the archives:

- `checksums.txt`: SHA-256 of every archive and SBOM. `sha256sum --ignore-missing -c checksums.txt` checks the files you downloaded.
- A **build-provenance attestation** (SLSA provenance, signed through Sigstore) of each archive, each SBOM and `checksums.txt`, made only while the repository is public: GitHub attests private repositories only on Enterprise Cloud. The release notes say whether a release is attested; without an attestation, verify with `checksums.txt`. For an attested file:

  ```sh
  gh attestation verify <file> --repo egeominotti/ometsuke \
    --signer-workflow egeominotti/ometsuke/.github/workflows/release.yml \
    --source-ref "refs/tags/$VERSION" --deny-self-hosted-runners
  ```

  It proves that the file's SHA-256 is the one signed by a certificate GitHub's OIDC issuer gave to `.github/workflows/release.yml` of this repository, running on a GitHub-hosted runner for the tag `$VERSION`. It does not prove the source is free of defects, only where and from what the file was built.
- **SBOMs** in CycloneDX JSON: `ometsuke_<version>_<os>_<arch>.go.cdx.json` for the Go modules linked into each binary (made by `cyclonedx-gomod`), and `ometsuke_<version>_web.cdx.json` for the console's runtime packages and the build-time packages whose output it embeds: the fonts, Tailwind CSS, Vite and Rolldown (from the locked web packages).
- `THIRD_PARTY_NOTICES` inside each archive: the licence of every Go module, web package, font and embedded build output the binary contains.

## Build from source

Needs Go 1.27. The console's build is committed under `internal/adapter/web/dist`, so building the binary needs no Node:

```sh
go build -o ometsuke ./cmd/ometsuke
./ometsuke -replay testdata/recordings/lab-docker-exec.jsonl
```

Use the Bun version pinned by `web/package.json` to develop the console.

```sh
bun install --cwd web --frozen-lockfile
bun check --cwd web            # native TypeScript check
bun run --cwd web fmt:check    # check the configured formatting scope
bun run --cwd web --bun dev            # Vite on 127.0.0.1:5173, proxying /api to a binary on 7070
bun run --cwd web --bun dev:fixtures   # every screen on fixtures, no binary needed
bun run --cwd web --bun build          # rebuilds internal/adapter/web/dist; commit it with the sources
```

The full list of commands, and the rules a change must follow, are in [AGENTS.md](AGENTS.md).

## Architecture

Clean architecture in four layers, with dependencies pointing inward only: the domain knows nothing about Tetragon, SQLite, HTTP or React. `internal/archtest` fails the build when a package breaks that rule or a hand-written file passes 300 lines; ESLint enforces the same rule inside `web/src`.

```mermaid
flowchart LR
  export["Tetragon JSON export"]
  agent["Tetragon Unix gRPC"]
  subgraph adapters["Adapters: internal/adapter"]
    replay["replay<br/>protobuf JSON to domain"]
    tetragon["tetragon<br/>agent adapter"]
    sqlite[("SQLite, WAL<br/>one writer, read pool of 4")]
    httpapi["httpapi<br/>REST + server-sent events<br/>Host check, security headers"]
    web["web<br/>embedded console build"]
  end
  subgraph app["Application: internal/app"]
    ingest["ingest<br/>batches, publishes"]
    live["live<br/>fan-out to viewers"]
    view["view<br/>queries, lineage, tree"]
    decide["decide and cases<br/>graph routing, evidence, seals"]
  end
  subgraph domain["Domain: internal/domain"]
    ledger["ledger<br/>entries, severity, gaps"]
  end
  console["Console in the browser<br/>React, same origin"]
  export --> replay --> ingest --> sqlite
  agent --> tetragon --> ingest
  ingest --> live --> httpapi
  sqlite --> view --> httpapi
  sqlite --> decide --> httpapi
  web --> httpapi
  httpapi --> console
  ingest -.-> ledger
  view -.-> ledger
```

- **One source per concept.** `api/openapi/` is the wire contract, bundled into `api/openapi.yaml`; Go server types and TypeScript client types are generated from it. The theme is generated from `docs/design/tokens.json`, and the icons and wordmark from `brand/`. CI fails when a generated file, or the committed console build, differs from what its source produces.
- **SQLite** runs in WAL mode with a single writer and four `query_only` readers, so reads do not wait for ingest. The write-ahead log is bounded: a checkpoint behind a short read gate once it reaches 16 MB.
- **The console** is a client of the same HTTP API as any other: it holds no domain rule, and shows the severity, kind and gaps the API sends in the order it sends them.

The design is in [docs/architecture/](docs/architecture/README.md).

## Security model

Ometsuke binds to loopback. Local processes that can reach the listener can read its data. Operator changes also require the console’s per-run token.

The optional Linux service runs under a dedicated account and delivers its operator link in a private file. `ometsuke backup-ledger` copies a running ledger and verifies SQLite integrity. [Systemd deployment](docs/systemd.md) · [Backup and recovery](docs/backup-recovery.md)

- **Loopback only.** The listener refuses non-loopback addresses. Requests with a non-loopback `Host` get 403. Ometsuke has no sign-in. Keep both the console and the Tetragon socket private to trusted accounts. [Security policy](SECURITY.md) · [Tetragon operations research](docs/research/tetragon-operations.md)
- **Human approval.** The mutation token and same-origin check protect the paths that seal cases or change policy modes. The judge, language model and MCP tools cannot apply a policy change.
- **Event text is data.** The console makes invisible and control characters visible with `printable()`. Evidence sent to a provider is redacted, bounded, numbered and fenced before the request.
- **Strict headers on every response:** a Content-Security-Policy that allows only the console's own origin (no inline script or style, no framing), `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, same-origin opener and resource policies, and a Permissions-Policy that denies every device. The page loads nothing from another host; the fonts are self-hosted.
- **Owner-only data.** A missing data directory is created `0700` (an existing one is left as it is); the database and its write-ahead files are `0600` whatever the umask.
- **One instance per data directory.** An exclusive lock refuses a second process on the same data.

Report a vulnerability as described in [SECURITY.md](SECURITY.md).

## Testing

| What | How |
|---|---|
| Go | `go test -race ./...`: domain table tests, use cases against shared fakes, one contract suite per port that the fake and the real adapter both pass, the architecture tests, and long tests such as the WAL bound under readers |
| The binary | `e2e/` builds the binary and drives it from outside on recorded events, as a user or an agent would |
| Console units | Vitest with Testing Library: display functions, components, the client, the live stream's reset and reconnect |
| Identity with the design | `bun run --bun visual` renders every mockup in `docs/design/mockups/` and compares it with the console, pixel by pixel and word by word, in both themes; only differences listed with a reason pass |
| Console end to end | `bun run --bun e2e` runs the built binary on both recordings in Chromium: every screen, the live stream, hostile event text, keyboard use, no sideways scroll at 1024 px, and an axe accessibility check of every screen in both themes |
| Real Tetragon | Changes to ingest and the binary's behaviour are checked on a Linux lab VM with Tetragon v1.8.0 and monitor-only scenarios; `lab-docker-exec.jsonl` comes from it |

CI runs all of it but the lab VM on every push and pull request, with `gofmt`, `go fix -diff`, `go vet`, `govulncheck`, ESLint, the TypeScript compiler and `bun audit`; the real-Tetragon checks run on the VM by hand.

## Performance

Ledger baseline from the v0.0.2 measurements (Apple M5 Max, with the Linux lab VM results in parentheses). [Benchmarks and method](docs/architecture/quality.md)

| Operation | Result |
|---|---|
| Ingest, 50,000 events into a new database | 38,400 events/s (35,100) |
| `listEntries`, page of 100, p95 | 0.38 ms (0.51 ms) |
| `listEntries` and `getEntry` while 300,000 events are ingested, p95 | 0.67 ms (1.1 ms) |
| Process tree, 2,000 of 57,000 processes, p95 | 5.3 ms (10.8 ms) |
| Density of 24 hours over 300,000 rows, p95 | 99 ms (83 ms) |
| One live entry to one viewer | 1.3 µs, 754 bytes on the wire |
| Write-ahead log during a 300,000-event ingest under 8 readers | about 22 MB at most; batch p99 at most 50 ms on the VM, inside the 200 ms budget |

## Roadmap

The seven prototype plans are complete for v0.1.0. The graph preview uses the current ledger and matching judgments already on this host. Comparing revisions with fresh provider judgments, authoring graphs in the console, executing sealed process or container actions, sign-in and Kubernetes support remain on the roadmap. [Roadmap](docs/superpowers/plans/README.md)

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) and [AGENTS.md](AGENTS.md), the single source of instructions for people and coding agents alike. In short:

- **The mockups come first.** Before changing anything a person sees, open the screen's mockup in `docs/design/mockups/`; the console must be identical to it, and `bun run --bun visual` checks it.
- Project skills, such as writing a Tetragon TracingPolicy, are in `.agents/skills/`.
- No hand-written file over 300 lines; generated files are regenerated, never edited; a change under `web/src` is committed with its rebuilt `internal/adapter/web/dist`.

Changes are listed in [CHANGELOG.md](CHANGELOG.md).

## Licence

Ometsuke is licensed under the [Apache License, Version 2.0](LICENSE). The fonts it embeds are under the SIL Open Font License 1.1; every third-party licence is reproduced in `THIRD_PARTY_NOTICES` in each release archive.

Ometsuke is an independent project. It is not affiliated with, endorsed by or sponsored by the Cilium project, Isovalent, Cisco or the Cloud Native Computing Foundation. Cilium and Tetragon are trademarks of their respective owners; the names are used only to describe what Ometsuke works with.
