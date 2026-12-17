# Open-source site, live demo and installer: implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Present Ometsuke as free MIT software: no commercial copy, public docs, the real console as a demo at `/demo/`, and a verified one-line installer at the top of the README.

**Architecture:** A POSIX installer downloads a GitHub release, verifies SHA-256 and delegates to the archive's own installers. The site becomes one React app (landing at `/`, docs shell elsewhere). The console's existing `fixtures` build, made base-path aware, is built into `site/dist/demo/`.

**Tech Stack:** POSIX sh, Bun, Vite, React 19, react-router 8, Vitest, Vercel static hosting, GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-12-17-open-source-site-installer-design.md`

## Global Constraints

- Hand-written files ≤ 300 lines (archtest, ESLint `max-lines`); generated files are exempt.
- Code, docs and copy in English; talk to the maintainer in Italian.
- Bun at the version pinned in `web/package.json`; `bun install --frozen-lockfile` only.
- Commit `internal/adapter/web/dist` rebuilt with any `web/src` change (`bun run --bun build`, zero CI diff).
- Strict CSP: no inline `<script>`/`<style>`; Radix overlays `modal={false}`; four-cornered flat design.
- No commits or pushes until the maintainer asks; work on branch `feat/open-source-site-installer`.
- Licence text: MIT, `Copyright (c) 2026 Egeo Minotti`.
- Installer URL: `https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh`.
- Platforms: `linux/amd64`, `linux/arm64`, `darwin/arm64`. Archive: `ometsuke_<tag>_<os>_<arch>.tar.gz`, top directory of the same name, plus `checksums.txt`.

## Review Focus

- `curl … | sh` run as root without `--stack` → fail before downloading, explaining "regular account, or --stack" (Task 1).
- Intel Mac (`darwin/x86_64`) or other platform → exit 1 naming the platform and the from-source command (Task 1).
- Destination not on `PATH` → install succeeds and prints the exact `export PATH=…` line (Task 1).
- Download or checksum failure → exit 1, destination directory unchanged, temp directory removed (Task 1).
- Reloading a deep demo link (`/demo/events`) → the console loads that screen, not a 404 (Task 5).

---

### Task 1: One-line installer `scripts/get.sh`

**Files:**
- Create: `scripts/get.sh` (mode 0755), `.github/scripts/get-smoke.sh` (mode 0755)
- Modify: `.github/scripts/archives.sh` (Linux archives also get `install-stack.sh`), `.github/workflows/ci.yml` (run the smoke test after `install-smoke.sh`; `shellcheck scripts/get.sh .github/scripts/get-smoke.sh` in "Lint GitHub workflows")

**Interfaces:**
- Produces: CLI `get.sh [--version TAG] [--bin-dir DIR] [--stack standalone|hub|agent] [--hub-url URL] [--node-id ID] [--verify-provenance] [-h|--help]`; env `OMETSUKE_VERSION`, `OMETSUKE_BIN_DIR`, `OMETSUKE_DOWNLOAD_URL`, `NO_COLOR`. Exit 0 ok, 1 failure, 2 usage.
- Mirror layout (`OMETSUKE_DOWNLOAD_URL=BASE`): `BASE/latest` is a text file holding the tag; release files at `BASE/<tag>/<file>`. Default: tag from the `Location` of `https://github.com/egeominotti/ometsuke/releases/latest`, files at `…/releases/download/<tag>/<file>`.

- [ ] **Step 1: Write `.github/scripts/get-smoke.sh`**

Builds a fake release in a temp dir served over `file://`: host-platform archive `ometsuke_v9.9.9_<os>_<arch>.tar.gz` holding `ometsuke` built with `-ldflags '-X main.version=v9.9.9'` and `scripts/install.sh` as `install.sh`; a second tag `v9.9.8` whose archive has no `install.sh`; a `linux_amd64` archive with a stub `install-stack.sh` that writes its arguments to a file; `latest` = `v9.9.9`; `checksums.txt` per tag. Fake `uname`/`id` scripts on `PATH` select platform and uid. Cases (reuse the `status WANT cmd…` helper style of `install-smoke.sh`):
  1. `--help` exits 0; `--bin-dir` without value and `--bogus` exit 2.
  2. Default latest into `"$work/bin dir"` → `ometsuke -version` = `ometsuke v9.9.9`, receipt `.ometsuke-install.sha256` present; output contains `export PATH=` (dir not on PATH).
  3. `--version v9.9.8` (no `install.sh` in archive) into a fresh dir → version `v9.9.8`, receipt has one 64-hex line; then latest over it upgrades to `v9.9.9` via the bundled installer.
  4. Corrupted archive byte → exit 1, output contains `checksum`, destination unchanged, no `ometsuke-get.*` temp dir left.
  5. Fake `id -u` = 0 without `--stack` → exit 1 before any download, output contains `regular account`.
  6. Fake `uname -s` = Darwin, `-m` = x86_64 → exit 1, output contains `darwin/x86_64` and `go build`.
  7. `--stack hub` on the host OS (not Linux) → exit 1 `Linux`; fake Linux + uid 0 + `--stack agent --hub-url https://hub.example --node-id n1` → stub recorded `--agent --hub-url https://hub.example --node-id n1`.
  8. Stack against `v9.9.8` (no `install-stack.sh`) → exit 1 output contains `predates --stack`.

- [ ] **Step 2: Run it, expect failure** — `.github/scripts/get-smoke.sh` → fails: `scripts/get.sh` missing.

- [ ] **Step 3: Implement `scripts/get.sh`**

`#!/bin/sh`, `set -eu`, every function defined first and a single `main "$@"` as the last line. Steps printed as `==> Step` with a green `✓`/red `✗` only when stdout is a TTY and `NO_COLOR` is unset. Order: parse args → platform (`uname -s`/`-m` → `linux|darwin`, `amd64|arm64`; refuse others) → privilege check (root needs `--stack`; `--stack` needs Linux and root) → require `curl`, `tar`, and `sha256sum` or `shasum` → resolve tag → `mktemp -d "${TMPDIR:-/tmp}/ometsuke-get.XXXXXX"` with `trap` cleanup → download archive and `checksums.txt` (`curl -fsSL --proto '=https,file' --retry 3`) → verify the archive's line in `checksums.txt` → optional `gh attestation verify ARCHIVE --repo egeominotti/ometsuke` → `tar -xzf` → install:
  - user: archive `install.sh` present → `sh install.sh --bin-dir DIR`; else stage `DIR/.ometsuke-stage.XXXXXX/ometsuke`, check `-version` starts with `ometsuke `, refuse an existing `DIR/ometsuke` without a matching receipt, write receipt, `mv -f` into place.
  - stack: archive `install-stack.sh` present → `(cd EXTRACTED && bash install-stack.sh --MODE [--hub-url URL] [--node-id ID])`; else fail "this release predates --stack".
Finish with the installed version, PATH advice if `DIR` is not on `PATH`, `ometsuke demo`, and `https://github.com/egeominotti/ometsuke#readme`.

- [ ] **Step 4: Run** `.github/scripts/get-smoke.sh` and `shellcheck scripts/get.sh .github/scripts/get-smoke.sh` → both clean; `.github/scripts/install-smoke.sh` still passes.

- [ ] **Step 5: Real release** — `sh scripts/get.sh --bin-dir "$SCRATCH/bin"` on macOS installs `ometsuke v0.0.2`; same in `docker run --rm -v "$PWD/scripts:/s:ro" debian:13 sh -c 'apt-get update -qq && apt-get install -qq -y curl ca-certificates >/dev/null && useradd -m u && su u -c "sh /s/get.sh"'` → `ometsuke v0.0.2` (linux/arm64).

### Task 2: Relicense to MIT

**Files:** Modify `LICENSE`, `CONTRIBUTING.md`, `CHANGELOG.md` (Unreleased → Changed: "Relicensed from Apache-2.0 to MIT; releases up to v0.0.2 remain Apache-2.0."), `deploy/packaging/nfpm.yaml` (`license: MIT`), `deploy/docker/Dockerfile` (OCI `licenses` label), `.github/scripts/third-party-notices.sh` (only if it names the project's own licence).

- [ ] **Step 1: Check** — `grep -rnE "Apache[- ]2|Apache License" --exclude-dir={node_modules,dist,dist-fixtures,.git,graphify-out,licenses} . | grep -v THIRD_PARTY` lists the files above plus README/site (Tasks 4 and 6).
- [ ] **Step 2: Replace** `LICENSE` with the standard MIT text and the copyright line from Global Constraints; update the files listed.
- [ ] **Step 3: Verify** the grep shows only third-party mentions and README/site lines left for Tasks 4 and 6; `go test ./internal/archtest/` passes.

### Task 3: Console at any base path, with a public-demo mode

**Files:**
- Modify: `web/src/app/App.tsx` (`<BrowserRouter basename={routerBase()}>`), `web/src/app/main.tsx` (no `boardRoutes` and pathname check relative to base when demo), `web/index.html` (base-relative `theme-boot.js` if the build does not rewrite it)
- Create: `web/src/app/demo.ts`, `web/src/app/DemoNotice.tsx`, `web/src/app/demo.test.tsx`
- Regenerate: `internal/adapter/web/dist`

**Interfaces:**
- Produces: `routerBase(base = import.meta.env.BASE_URL): string | undefined` (`'/'` → `undefined`, `'/demo/'` → `'/demo'`); `isPublicDemo(env = import.meta.env): boolean` (`VITE_PUBLIC_DEMO === '1'`); `<DemoNotice installHref="https://github.com/egeominotti/ometsuke#install" />` rendered above the shell only when `isPublicDemo()`.

- [ ] **Step 1: Tests** in `demo.test.tsx`: `routerBase('/')` → `undefined`; `routerBase('/demo/')` → `'/demo'`; `isPublicDemo({ VITE_PUBLIC_DEMO: '1' })` true, `{}` false; `DemoNotice` renders text `Demo · synthetic data, nothing leaves your browser` and a link named `Install Ometsuke` to the install href.
- [ ] **Step 2: Run** `cd web && bun run --bun test src/app/demo.test.tsx` → FAIL (module missing).
- [ ] **Step 3: Implement**; the notice is a full-width `border-b` strip using existing tokens (`bg-surface-sunken`, `text-caption`, `Tag tone="warning"`), no new colours.
- [ ] **Step 4: Run** the test → PASS; then `bun run --bun lint && bun run --bun typecheck && bun run --bun test`.
- [ ] **Step 5: Demo build** `VITE_PUBLIC_DEMO=1 bun run --bun build:fixtures --base /demo/ --outDir "$SCRATCH/demo"`: every `src`/`href` in `index.html` starts with `/demo/`.
- [ ] **Step 6: Embedded build** `bun install --frozen-lockfile && bun run --bun build`; `git status internal/adapter/web/dist` shows the rebuilt bundle; `bun run --bun visual` passes unchanged (gate builds fixtures without the demo flag).

### Task 4: One public site without commercial content

**Files:**
- Delete: `site/src/public/{PublicPilotSection,PublicBuyers,AccessGatePage}.tsx`, `site/src/pages/{HomeEngagementSection.tsx,engagementData.ts}`, `site/src/PublicApp.tsx` (its shell moves)
- Create: `site/src/public/LandingShell.tsx` (landing topbar + page + footer), `site/src/components/SiteFooter.tsx` (shared footer columns)
- Modify: `site/src/App.tsx` (routes `/` → `LandingShell`, `*` → docs shell; `/docs` → `HomePage`), `site/vite.config.ts` (drop `@app-entry`, `VITE_UNLOCK_DOCS`), `site/src/main.tsx`, `site/src/entry-server.tsx`, `site/src/public/{PublicTopbar,PublicHomePage}.tsx`, `site/src/components/Topbar.tsx`, `site/src/pages/{HomePage,HomeUseCasesSection,useCasesData}.ts(x)`, `site/scripts/{prerender,gen-seo,gen-seo.test}.ts`, `site/public/llms.txt` (regenerated)

**Interfaces:**
- Produces: `demoUrl(): string` in `site/src/data/assetUrl.ts` returning `${BASE_URL}demo/`; nav items `Docs` (`/docs`), `GitHub` (`https://github.com/egeominotti/ometsuke`), CTA `Live demo` (`demoUrl()`, plain `<a>`).

- [ ] **Step 1: Tests** in `gen-seo.test.ts`: `llms.txt` contains `/docs` and `/demo/`, `MIT`, and none of `/access`, `pilot`, `Pilot`, `NDA`, `sales`; route JSON-LD test uses `/docs/installation` instead of `/access`; the organisation `contactPoint` has no `contactType: 'sales'`.
- [ ] **Step 2: Run** `cd site && bun run --bun test` → the new assertions FAIL.
- [ ] **Step 3: Implement** per the spec sections 2–3; footer line "Free and open source under the MIT License"; prerender always emits the full route list plus `/` and `/docs`, with one mode string `public`.
- [ ] **Step 4: Verify** `bun run --bun test && bun run --bun typecheck && bun run --bun build`; `grep -rniE "pilot|dossier|NDA|pricing|Book a|Plans|Apache" site/src site/scripts site/public` prints nothing commercial (simulator texts about payment gateways may stay); `site/dist/access` absent; `site/dist/docs/index.html` exists.

### Task 5: Demo inside the site

**Files:**
- Create: `site/scripts/build-demo.ts`
- Modify: `site/package.json` (`build` ends with `&& bun scripts/build-demo.ts`), `site/vercel.json` (`installCommand` also `bun install --cwd ../web --frozen-lockfile`; `rewrites: [{ "source": "/demo/:path*", "destination": "/demo/index.html" }]`), `.github/workflows/docs.yml` (install `web` packages; trigger on `web/**`), `site/src/public/PublicHero.tsx` and `PublicDashboardPreview.tsx` (CTA "Open the live demo" → `demoUrl()`)

**Interfaces:**
- Consumes: Task 3 build flags, Task 4 `demoUrl()`.
- Produces: `site/dist/demo/index.html` and assets under the site base.

- [ ] **Step 1: Implement `build-demo.ts`**: base from `VITE_BASE_PATH` (default `/`), runs `bun run --bun build:fixtures --base <base>demo/ --outDir <site>/dist/demo --emptyOutDir` in `../web` with `VITE_PUBLIC_DEMO=1`; fails with "install web packages: bun install --cwd web --frozen-lockfile" when `web/node_modules` is missing.
- [ ] **Step 2: Build** `cd site && bun run --bun build` → `dist/demo/index.html` exists; `bun run --bun build:pages` → its asset URLs start with `/ometsuke/demo/`.
- [ ] **Step 3: Serve with production headers**: a scratch Bun server applying `vercel.json` headers and the `/demo` rewrite (static file first). In Chrome: `/`, `/docs`, `/demo/`, reload `/demo/events` → console screen with the demo notice; console messages contain no `Content-Security-Policy` violation; the "Live demo" CTA navigates from `/` to `/demo/`.

### Task 6: README and installation guide

**Files:** Modify `README.md`, `docs/installation.md`; regenerate site (`cd site && bun run --bun generate`).

- [ ] **Step 1: README top**: logo; badges CI, `license-MIT-blue`, latest release (`img.shields.io/github/v/release/egeominotti/ometsuke`); tagline; `## Install` with the one-liner, a pinned-version example, an options table (spec §5), "Inspect before running" (`curl -fsSLO …/get.sh && less get.sh && sh get.sh`), `--stack` examples for standalone and agent, and "Try it in the browser: https://ometsuke.dev/demo/". Quick start keeps only the source-build and Linux sections. Licence section: MIT.
- [ ] **Step 2: `docs/installation.md`**: same one-line section first, under 300 lines.
- [ ] **Step 3: Verify** `./scripts/agent-harness.sh docs` passes (no broken links/anchors); README has no `Apache`.

### Task 7: Whole-branch verification

- [ ] `./scripts/agent-harness.sh doctor`, `fast`, `web`, `docs`; `bun test scripts/harness/`; `bun test ./.github/scripts`.
- [ ] `go test -race ./...` (archtest line limits cover the new files).
- [ ] Report to the maintainer in Italian: what ran, what did not (`--stack` on real Linux not run), the release needed for the installer to ship `main`.
