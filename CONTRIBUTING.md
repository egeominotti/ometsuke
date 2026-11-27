# Contributing to Ometsuke

[AGENTS.md](AGENTS.md) is the single source of instructions for everyone who changes this repository, people and coding agents alike: what is decided, the hard rules, the architecture rules, the commands and what CI checks. Read it before your first change.

The essentials:

- **The mockups are the specification of the console.** Before changing anything a person sees, open the screen's mockup in [docs/design/mockups/](docs/design/mockups/README.md), dark and light. The console must be identical to it; `bun run --cwd web --bun visual` checks every screen in both themes.
- **Clean architecture and small files.** Dependencies point inward; no hand-written file passes 300 lines. `internal/archtest` and ESLint enforce both.
- **One source per concept.** Generated files (API types, theme, icons, fonts, the console build) are regenerated from their source, never edited.
- **The console build is committed.** A change under `web/src` is committed with `internal/adapter/web/dist` rebuilt by `bun run --cwd web --bun build` from a clean tree; CI fails if they differ.
- **A dependency bump needs a rebuild too**, Dependabot's included: check out the pull request, run `bun install --cwd web --frozen-lockfile` and `bun run --cwd web --bun build`, and commit the changed `internal/adapter/web/dist` to it, or CI's "The embedded build is current" fails. A new development dependency whose output the build embeds goes into `.github/scripts/embedded-build-packages.txt`.
- **Tetragon and eBPF facts come from `docs/research/` or the Tetragon source**, not from memory. Anything touching Tetragon is tested on Linux.
- **No automatic enforcement**, anywhere, ever: every action needs a person's seal.
- **Real event data can hold secrets.** Keep it out of commits, issues and requests to external services.
- Project skills, such as writing a Tetragon TracingPolicy, are in [.agents/skills/](.agents/skills/).

Before opening a pull request, run what CI runs (AGENTS.md, "Commands") and add a line to the `Unreleased` section of [CHANGELOG.md](CHANGELOG.md). Code, comments, documents and commit messages are in English.

For the threat-to-policy integration on a disposable Linux VM, run `OMETSUKE_LAB_TETRAGON=unix:///var/run/tetragon/tetragon.sock OMETSUKE_LAB_TEST_PROTECTION=1 go test -count=1 -run '^TestLabThreatToProtection$' ./e2e` with socket access, `python3` and `tetra`. The test uses a private executable, a loopback HTTP service and two uniquely scoped policies. It verifies both ledger links, the matched and unmatched controls, the automatic review, the unchanged watch mode and disarming. It removes its own resources. [Lab report](docs/research/lab-validation-v0.1.0.md)

## Lab verification

Run verification on the Debian `ometsuke-lab` Proxmox guest through Tailscale. Transfer the exact revision there before running the checks. CI uses fakes and loopback stubs for external systems. The real Tetragon checks run only when their lab environment is supplied. [Lab report](docs/research/lab-validation-v0.1.0.md)

The guest has a user timer that reclaims old Go build objects when disk space runs low. [Lab cache maintenance](docs/lab-cache.md)

On the lab guest, with Tetragon's metrics enabled and permission to use the Unix sockets, run the monitor-only checks with:

```sh
env -u OMETSUKE_LAB_ALLOW_ENFORCE -u OMETSUKE_LAB_RESTART \
  OMETSUKE_LAB_TETRAGON=unix:///var/run/tetragon/tetragon.sock \
  OMETSUKE_LAB_TETRAGON_METRICS=http://localhost:2112/metrics \
  OMETSUKE_LAB_DOCKER=unix:///var/run/docker.sock \
  go test -race -count=1 -run Lab ./internal/adapter/... ./e2e
```

The workload egress checks use a private transient service, loopback listeners and disposable containers from the local `debian:trixie-slim` image. From a root shell on the lab guest, run the following to observe real connections and test recovery. The eBPF evaluator also runs on synthetic inputs without attaching an enforcing program.

```sh
env -u OMETSUKE_LAB_ALLOW_ENFORCE -u OMETSUKE_LAB_ALLOW_EGRESS_ENFORCE \
  OMETSUKE_LAB_WORKLOAD_EGRESS=1 OMETSUKE_LAB_EGRESS_OBSERVE=1 \
  go test -race -count=1 -run '^TestLab' ./internal/adapter/egresskernel ./internal/adapter/workload
env -u OMETSUKE_LAB_ALLOW_ENFORCE -u OMETSUKE_LAB_ALLOW_EGRESS_ENFORCE \
  OMETSUKE_LAB_WORKLOAD_EGRESS=1 \
  go test -count=1 -run '^TestLab(WorkloadEgress|DockerEgressReplacement)$' ./e2e
```

The private service trial in `TestLabWorkloadEgress` has its own enforcement gate. The Docker scenario starts two listening TCP ports inside a disposable container with only loopback networking. Both must be reachable in observation. For a separately approved Docker trial, run only `TestLabDockerEgressReplacement` with `OMETSUKE_LAB_WORKLOAD_EGRESS=1` and `OMETSUKE_LAB_ALLOW_EGRESS_ENFORCE=private-loopback-container`. It checks a permitted connection, a kernel refusal on the second listening port, the matching revision and restored connectivity. [Operator guide](docs/workload-egress.md)

An enforcement test requires the maintainer's explicit approval in the session. A live provider test also requires approval before sending an evidence document or spending against a key. Record the revision, commands, results and skipped cases in the lab report. [Operations guide](docs/operations.md)

Report security problems privately, as [SECURITY.md](SECURITY.md) says. By contributing you agree that your contribution is licensed under the [Apache License, Version 2.0](LICENSE).
