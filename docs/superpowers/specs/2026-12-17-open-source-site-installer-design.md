# Open-source site, live demo and one-line installer: design

Date: 2026-12-17. Status: approved in conversation, awaiting spec review.

## Goal

Ometsuke is a free, open-source project. The repository, README and public site must say so and nothing else:
no plans, pilots, SLAs, NDA briefings or gated documentation. Visitors can try the real console in the browser,
and install the binary with one verified command at the top of the README.

## Decisions (from the maintainer)

| Topic | Decision |
|---|---|
| Licence | Relicense from Apache-2.0 to MIT (`Copyright (c) 2026 Egeo Minotti`). The sole author holds the copyright. Published releases v0.0.1 and v0.0.2 stay Apache-2.0. |
| Site access | Everything public: delete `/access`, NDA and "private dossier" content; publish the full documentation. |
| Site layout | Approach A': one site. `/` is today's landing (cleaned). `/docs` is today's docs home (minus the engagement section). `/docs/*`, `/reference/*`, `/playground` keep the docs shell with sidebar. `VITE_UNLOCK_DOCS` and the `@app-entry` switch go away. |
| Live demo | The real console's `fixtures` build (synthetic data, no network) served at `/demo/` on the same site. |
| Installer | `scripts/get.sh`: per-user binary install, plus `--stack` for a root Linux install of Tetragon and systemd units. |

## Out of scope

- The LLM daily spend cap (`OMETSUKE_BUDGET_USD`, Model usage cost estimates) stays. It is a safety bound on
  provider API calls, not a payment.
- Demo container names in fixtures (`payments-db`, `billing-worker`, `checkout-api`) stay; they are workload
  names, not commerce.
- Cutting a release. The installer resolves the latest GitHub release; today that is v0.0.2, 110 commits behind
  `main`. The maintainer bumps versions and tags a release (AGENTS.md: agents never push `v*` tags).

## 1. Licence

Replace `LICENSE` with the MIT text. Update every first-party Apache-2.0 reference: README badge and licence
section, `CONTRIBUTING.md`, `deploy/packaging/nfpm.yaml`, `deploy/docker/Dockerfile` OCI label, site footers,
generated SEO metadata, and a `Changed` entry in `CHANGELOG.md`. Third-party notices and embedded fonts (SIL OFL
1.1) are unchanged.

## 2. Commercial content removed

- Delete `site/src/public/PublicPilotSection.tsx`, `PublicBuyers.tsx`, `AccessGatePage.tsx`,
  `site/src/pages/HomeEngagementSection.tsx`, `engagementData.ts`.
- Landing topbar: drop "Plans", "Dossier · Private", "Book a Pilot"; add "Docs", "GitHub", primary "Live demo".
- Docs topbar: "Start Pilot" becomes "Live demo".
- Footers: replace "Plans", "Request NDA Briefing", "Enterprise & Trust: 14-Day Enterprise Pilot",
  "Technical documentation released on request" with an "Open source" column (GitHub, Install, Changelog,
  MIT License) and the line "Free and open source under the MIT License".
- Use-case CTAs (`HomeUseCasesSection`, `useCasesData`) point to the demo or the installer instead of pilots.
- SEO (`site/scripts/gen-seo.ts`, `prerender.ts`, generated `llms.txt`): no `/access` route, no pilot copy, no
  `contactType: sales`. Tests follow.

## 3. One site

`site/src/App.tsx` becomes the single entry: `ThemeProvider` around a router whose `/` renders the landing shell
(landing topbar, page, footer) and whose other routes render the docs shell. `pages/HomePage.tsx` moves to
`/docs`. `prerender.ts` always renders the full route list plus `/` and `/docs`; `sitemap.xml` follows. The docs
logo links to `/`; landing navigation links to `/docs`. Every hand-written file stays under 300 lines.

## 4. Live demo at `/demo/`

Console (`web/`):

- `BrowserRouter basename` comes from `import.meta.env.BASE_URL`. The embedded build keeps base `/`, so its
  behaviour is unchanged; `internal/adapter/web/dist` is rebuilt and committed with the source change.
- `index.html` asset URLs resolve against the base (verified by building with `--base /demo/`).
- With `VITE_PUBLIC_DEMO=1` the console shows a thin, flat notice ("Demo · synthetic data, nothing leaves your
  browser · Install") and omits the `__board` routes. Without it the fixtures build is byte-for-byte what the
  visual identity gate checks today.

Site (`site/`):

- `site/scripts/build-demo.ts` runs the console's fixtures build with `--base <site base>demo/`,
  `--outDir ../site/dist/demo`, `VITE_PUBLIC_DEMO=1`, after prerendering.
- `vercel.json`: install web packages too; rewrite `/demo/:path*` to `/demo/index.html` (static files win).
- The existing site CSP already fits the console (self-only scripts, styles, fonts; no network).
- Links to the demo are plain anchors to `${BASE_URL}demo/` (full page load, outside the site router).

## 5. Installer `scripts/get.sh`

POSIX `sh`, `set -eu`, all logic inside `main` so a truncated download runs nothing. At most 300 lines.

```sh
curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh | sh
curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh | sh -s -- --version v0.1.0
```

| Option | Environment | Effect |
|---|---|---|
| `--version TAG` | `OMETSUKE_VERSION` | Release to install (default: latest, via the `releases/latest` redirect, no API) |
| `--bin-dir DIR` | `OMETSUKE_BIN_DIR` | Destination (default `$HOME/.local/bin`) |
| `--stack MODE` | | Linux, root: `standalone`, `hub` or `agent`; runs the archive's `install-stack.sh` |
| `--hub-url URL`, `--node-id ID` | `OMETSUKE_FLEET_TOKEN` | Passed to `install-stack.sh --agent` |
| `--verify-provenance` | | Also run `gh attestation verify` on the archive |
| | `OMETSUKE_DOWNLOAD_URL` | Base URL of a mirror holding the release files (air-gapped, tests) |

Flow: detect platform (`linux/amd64`, `linux/arm64`, `darwin/arm64`; anything else fails with a build-from-source
hint) → resolve the tag → download `ometsuke_<tag>_<os>_<arch>.tar.gz` and `checksums.txt` into a private temp
directory → verify SHA-256 (mandatory; mismatch aborts) → optional provenance → extract → install.

- Per-user install: if the archive ships `install.sh`, run it with `--bin-dir` (one receipt and upgrade logic).
  Older archives: stage in the destination, `chmod 0755`, check `-version`, write the same
  `.ometsuke-install.sha256` receipt, rename atomically. Refuse to overwrite an unrecognised file.
- `--stack`: Linux only, root only, and only from the verified archive's `install-stack.sh`; releases without it
  fail with a clear message. `.github/scripts/archives.sh` adds `install-stack.sh` to Linux archives.
- Output: coloured only on a TTY without `NO_COLOR`; numbered steps; final hints (`ometsuke demo`, PATH advice,
  docs link). Errors go to stderr with a non-zero status; usage errors exit 2.

README: logo, badges (CI, MIT, latest release), tagline, the one-liner, the options table, the demo link, then the
existing content with Quick start trimmed. `docs/installation.md` gets the same section (the site page is
generated from it).

## 6. Verification

- `.github/scripts/get-smoke.sh` (in CI beside `install-smoke.sh`): fake release over `file://` covering install,
  checksum mismatch, usage errors, upgrade with receipt, old archive without `install.sh`, `--stack` refused off
  Linux or without root. `shellcheck` on both new scripts.
- Real download of v0.0.2 on macOS and in a Debian container.
- `./scripts/agent-harness.sh fast`, `web`, `docs`; visual gate unchanged; `bun test scripts/harness/`.
- Browser: `/demo/` served with the Vercel CSP header locally, no CSP violations, deep links reload.
