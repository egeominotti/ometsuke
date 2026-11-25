<p align="center">
  <img src="brand/ometsuke-lockup.svg" alt="Ometsuke" width="640">
</p>

<p align="center">
  <a href="https://github.com/egeominotti/ometsuke/actions/workflows/ci.yml"><img src="https://github.com/egeominotti/ometsuke/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
</p>

# Ometsuke

Ometsuke is an open web console for [Tetragon](https://github.com/cilium/tetragon), the eBPF runtime security agent. It shows what the kernel saw on a host. Later releases will add what was decided about it and why, through AI-assisted triage in which a person seals every action.

Open source Tetragon gives deep visibility into processes, files and connections, and the means to stop them, but no interface: a command line and a stream of JSON. Ometsuke turns that stream into a ledger an operator can read, a process tree that shows who started what, and, in later releases, will add cases that a decision graph opens, a calibrated judge scores and a language model explains. Neither the judge nor the model will be able to act: nothing will be killed, blocked or switched to enforce until a person approves it.

The name comes from the *ōmetsuke* (大目付), the chief inspectors of the Tokugawa shogunate.

## Status

**v0.0.2: the ledger core and the full console.** Ometsuke replays a recording of Tetragon events into a SQLite ledger, serves it over a loopback HTTP API with a live stream, and embeds the web console in the same binary.

| Area | In v0.0.2 |
|---|---|
| Overview, Events, Process tree | Live, on the real API and the live stream |
| Decisions and cases, decision graphs | Screens built; they show "Not available yet" until the decision plans land |
| Policies, Health, Audit log, Settings | Screens built; they show "Not available yet" until the live Tetragon connection and the policy plan land |
| Live Tetragon over gRPC | Not yet: v0.0.2 reads recordings of Tetragon's JSON export |

The console never shows invented data: a screen whose backend does not exist says so. The [roadmap](docs/superpowers/plans/README.md) lists what comes next and in which plan.

## Screenshots

The real console, on the recording of Tetragon v1.8.0 in `testdata/recordings/lab-docker-exec.jsonl`, at 1440×1000. It follows the operating system's theme; the Operator menu overrides it.

| | Dark | Light |
|---|---|---|
| Overview | [<img src="docs/screenshots/overview-dark.png" alt="Overview, dark theme" width="420">](docs/screenshots/overview-dark.png) | [<img src="docs/screenshots/overview-light.png" alt="Overview, light theme" width="420">](docs/screenshots/overview-light.png) |
| Events | [<img src="docs/screenshots/events-dark.png" alt="Events with a kprobe entry selected, dark theme" width="420">](docs/screenshots/events-dark.png) | [<img src="docs/screenshots/events-light.png" alt="Events with a kprobe entry selected, light theme" width="420">](docs/screenshots/events-light.png) |
| Process tree | [<img src="docs/screenshots/process-tree-dark.png" alt="Process tree of the lab container, dark theme" width="420">](docs/screenshots/process-tree-dark.png) | [<img src="docs/screenshots/process-tree-light.png" alt="Process tree of the lab container, light theme" width="420">](docs/screenshots/process-tree-light.png) |
| Case (preview) | [<img src="docs/screenshots/case-preview-dark.png" alt="A case awaiting a seal, preview, dark theme" width="420">](docs/screenshots/case-preview-dark.png) | [<img src="docs/screenshots/case-preview-light.png" alt="A case awaiting a seal, preview, light theme" width="420">](docs/screenshots/case-preview-light.png) |

**Preview:** the case screen is taken from the development build that runs on fixtures (`pnpm --dir web build:fixtures`). Cases need the decision plans; in v0.0.2 the released binary shows "Not available yet" there.

## Quick start

Releases are built for linux/amd64, linux/arm64 and darwin/arm64. Each archive unpacks into one directory named like it, `ometsuke_<version>_<os>_<arch>/`, holding the binary, `LICENSE`, `THIRD_PARTY_NOTICES`, this README, the changelog and two recordings to replay.

```sh
VERSION=v0.0.2
ARCHIVE=ometsuke_${VERSION}_linux_amd64.tar.gz   # or _linux_arm64, _darwin_arm64

gh release download "$VERSION" --repo egeominotti/ometsuke -p "$ARCHIVE" -p checksums.txt

# Verify before running (see "Verifying a release" below).
sha256sum --ignore-missing -c checksums.txt      # macOS: shasum -a 256 --ignore-missing -c checksums.txt
# Only for a release made while the repository is public (its notes say so):
gh attestation verify "$ARCHIVE" --repo egeominotti/ometsuke \
  --signer-workflow egeominotti/ometsuke/.github/workflows/release.yml \
  --source-ref "refs/tags/$VERSION" --deny-self-hosted-runners

tar -xzf "$ARCHIVE"
cd "${ARCHIVE%.tar.gz}"                          # ometsuke_v0.0.2_linux_amd64/
./ometsuke -replay recordings/lab-docker-exec.jsonl
```

Then open the link it prints, `Open the console: http://127.0.0.1:7070/#k=…`: <http://127.0.0.1:7070> alone shows everything, and the link also lets the console change things (it carries this run's token; see `SECURITY.md`). The recording is 53 real events from a Debian 13 lab VM: a container started with Docker, a binary copied into `/tmp` and run, and a connection out to `1.1.1.1:443` caught by a `tcp_connect` kprobe. `recordings/checkout-attack.jsonl` is a shorter, hand-written story.

| Flag | Environment | Default | Meaning |
|---|---|---|---|
| `-tetragon` | `OMETSUKE_TETRAGON` | | The live Tetragon agent, `unix://` and an absolute path, such as `unix:///var/run/tetragon/tetragon.sock`. Excludes `-replay`. With neither, Ometsuke connects to the socket the first run screen kept, or opens on the first run screen |
| `-tetragon-filter` | `OMETSUKE_TETRAGON_FILTER` | | A CEL expression Tetragon applies to the events it sends; one it refuses stops Ometsuke with Tetragon's message |
| `-replay` | `OMETSUKE_REPLAY` | | Tetragon JSON export to ingest (`tetra getevents -o json`, one event per line). Excludes `-tetragon` |
| `-replay-speed` | `OMETSUKE_REPLAY_SPEED` | `0` | Replay speed factor: the recorded gaps are divided by it, so `2` replays twice as fast; `0` is as fast as possible |
| `-listen` | `OMETSUKE_LISTEN` | `127.0.0.1:7070` | Address of the API and the console; must be loopback |
| `-data` | `OMETSUKE_DATA` | `./ometsuke-data` | Directory of the database; created `0700` if missing, the files in it `0600` |
| `-version` | | | Print the version and exit |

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
- **SBOMs** in CycloneDX JSON: `ometsuke_<version>_<os>_<arch>.go.cdx.json` for the Go modules linked into each binary (made by `cyclonedx-gomod`), and `ometsuke_<version>_web.cdx.json` for the console's runtime packages and the build-time packages whose output it embeds: the fonts, Tailwind CSS, Vite and Rolldown (made by `pnpm sbom`).
- `THIRD_PARTY_NOTICES` inside each archive: the licence of every Go module, web package, font and embedded build output the binary contains.

## Build from source

Needs Go 1.27. The console's build is committed under `internal/adapter/web/dist`, so building the binary needs no Node:

```sh
go build -o ometsuke ./cmd/ometsuke
./ometsuke -replay testdata/recordings/lab-docker-exec.jsonl
```

Working on the console needs Node 26 and the pnpm that `packageManager` in `web/package.json` names (12.6.0):

```sh
pnpm --dir web install --frozen-lockfile
pnpm --dir web dev            # Vite on 127.0.0.1:5173, proxying /api to a binary on 7070
pnpm --dir web dev:fixtures   # every screen on fixtures, no binary needed
pnpm --dir web build          # rebuilds internal/adapter/web/dist; commit it with the sources
```

The full list of commands, and the rules a change must follow, are in [AGENTS.md](AGENTS.md).

## Architecture

Clean architecture in four layers, with dependencies pointing inward only: the domain knows nothing about Tetragon, SQLite, HTTP or React. `internal/archtest` fails the build when a package breaks that rule or a hand-written file passes 300 lines; ESLint enforces the same rule inside `web/src`.

```mermaid
flowchart LR
  export["Tetragon JSON export<br/>(live gRPC: plan 3)"]
  subgraph adapters["Adapters: internal/adapter"]
    replay["replay<br/>protobuf JSON to domain"]
    sqlite[("SQLite, WAL<br/>one writer, read pool of 4")]
    httpapi["httpapi<br/>REST + server-sent events<br/>Host check, security headers"]
    web["web<br/>embedded console build"]
  end
  subgraph app["Application: internal/app"]
    ingest["ingest<br/>batches, publishes"]
    live["live<br/>fan-out to viewers"]
    view["view<br/>queries, lineage, tree"]
  end
  subgraph domain["Domain: internal/domain"]
    ledger["ledger<br/>entries, severity, gaps"]
  end
  console["Console in the browser<br/>React, same origin"]
  export --> replay --> ingest --> sqlite
  ingest --> live --> httpapi
  sqlite --> view --> httpapi
  web --> httpapi
  httpapi --> console
  ingest -.-> ledger
  view -.-> ledger
```

- **One source per concept.** `api/openapi/` is the wire contract, bundled into `api/openapi.yaml`; Go server types and TypeScript client types are generated from it. The theme, the icons, the wordmark and the seal font are generated from `docs/design/tokens.json`, `brand/` and the locked font packages. CI fails when a generated file, or the committed console build, differs from what its source produces.
- **SQLite** runs in WAL mode with a single writer and four `query_only` readers, so reads do not wait for ingest. The write-ahead log is bounded: a checkpoint behind a short read gate once it reaches 16 MB.
- **The console** is a client of the same HTTP API as any other: it holds no domain rule, and shows the severity, kind and gaps the API sends in the order it sends them.

The design is in [docs/architecture/](docs/architecture/README.md).

## Security model

Ometsuke sits next to an agent that can change what the kernel enforces, so it is built to be reachable by the host's own user only.

- **Loopback only.** The listener refuses any non-loopback address at start, and every request whose `Host` header is not a loopback address or `localhost` gets 403, which also stops DNS rebinding. There is no authentication in v0.0.2: **never expose it** through a proxy, a tunnel or a port forward. Tetragon's own gRPC API has no authentication either.
- **No automatic enforcement.** Nothing kills a process, blocks an operation or switches a policy to enforce without a person's seal. The judge and the language model have no path to Tetragon, Docker or the audit log.
- **Event text is data.** Command lines, paths and container names are attacker-controlled. The console renders them as text only (`dangerouslySetInnerHTML` is banned by lint), makes invisible and control characters visible with `printable()`, and later releases fence them as untrusted data in every prompt.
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
| Identity with the design | `pnpm visual` renders every mockup in `docs/design/mockups/` and compares it with the console, pixel by pixel and word by word, in both themes; only differences listed with a reason pass |
| Console end to end | `pnpm e2e` runs the built binary on both recordings in Chromium: every screen, the live stream, hostile event text, keyboard use, no sideways scroll at 1024 px, and an axe accessibility check of every screen in both themes |
| Real Tetragon | Changes to ingest and the binary's behaviour are checked on a Linux lab VM with Tetragon v1.8.0 and monitor-only scenarios; `lab-docker-exec.jsonl` comes from it |

CI runs all of it but the lab VM on every push and pull request, with `gofmt`, `go fix -diff`, `go vet`, `govulncheck`, ESLint, the TypeScript compiler and `pnpm audit`; the real-Tetragon checks run on the VM by hand.

## Performance

Measured on the project's own data, from [docs/architecture/quality.md](docs/architecture/quality.md) (Apple M5 Max; the Linux lab VM on an AMD Ryzen 9 9950X with 8 vCPU in brackets):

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

Ometsuke's first prototype is built in seven plans; the [roadmap](docs/superpowers/plans/README.md) says what each delivers. Next: the read-only agent interface (MCP), the live Tetragon connection with loss by stage and kernel capabilities, policies with a sealed switch to enforce, then decision graphs with a calibrated judge, and explanations with sealed cases.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) and [AGENTS.md](AGENTS.md), the single source of instructions for people and coding agents alike. In short:

- **The mockups come first.** Before changing anything a person sees, open the screen's mockup in `docs/design/mockups/`; the console must be identical to it, and `pnpm visual` checks it.
- Project skills, such as writing a Tetragon TracingPolicy, are in `.agents/skills/`.
- No hand-written file over 300 lines; generated files are regenerated, never edited; a change under `web/src` is committed with its rebuilt `internal/adapter/web/dist`.

Changes are listed in [CHANGELOG.md](CHANGELOG.md).

## Licence

Ometsuke is licensed under the [Apache License, Version 2.0](LICENSE). The fonts it embeds are under the SIL Open Font License 1.1; every third-party licence is reproduced in `THIRD_PARTY_NOTICES` in each release archive.

Ometsuke is an independent project. It is not affiliated with, endorsed by or sponsored by the Cilium project, Isovalent, Cisco or the Cloud Native Computing Foundation. Cilium and Tetragon are trademarks of their respective owners; the names are used only to describe what Ometsuke works with.
