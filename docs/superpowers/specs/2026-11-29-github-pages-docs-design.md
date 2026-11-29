# GitHub Pages Documentation Site — Design Specification

## Goal

Build a GitHub Pages-ready static documentation site for Ometsuke under `site/` that shares the console's exact visual language (`docs/design/tokens.json` v3, `brand/` assets, dark and light themes) and renders exclusively from the repository's single sources of truth. Zero generic templates, zero AI marketing copy, zero duplicated documentation files.

## Constraints

- **Private-first GitHub Free workflow:** The repository stays `PRIVATE` for now. The site builds and runs locally today (`bun run --cwd site --bun dev` / `preview`), and ships `.github/workflows/docs.yml` ready to deploy to GitHub Pages automatically as soon as the repository is made public (guarded by `!github.event.repository.private || github.event_name == 'workflow_dispatch'` so private pushes never produce false CI errors).
- **Bun toolchain:** Pinned `bun@1.4.4`, React 19, Vite 8, TypeScript 6, Tailwind v4 (matching `web/`).
- **Architecture limits:** Every hand-written file tracked by git stays ≤ 300 lines (`internal/archtest`). Generated outputs live in `site/src/generated/` and `site/dist/` (gitignored).
- **Single source of truth:** All guides, architecture docs, research notes, design tokens, brand SVGs, screenshots, OpenAPI schemas, 108 TracingPolicies, 6 starter packs, 16 CEL decision graphs, and 19 MCP tools are read directly from repository files during `site/scripts/generate.ts`.

## Visual System (100% Ometsuke Console Parity)

- **Tokens:** Generated directly from `docs/design/tokens.json` (`#151619` dark / `#f4f4f2` light ground with 24px dot grid, `#1a1b1e` / `#ffffff` surface, `#222327` raised, `#111113` / `#e9e9e6` sunken, `#e9a23b` / `#b9770e` amber accent, `#8db9f7` / `#1f5fbf` blue live/links/ticks, `#6fcd83` / `#1b6f34` green, `#e27b62` / `#b3391f` coral danger).
- **Geometry:** `0px` four-cornered panels, tags, code wells, and dialogs (`2px` inputs and buttons only); `12px × 2px` blue corner ticks on active/featured panels; hairline `border` separators; zero rounded cards, pills, or glow effects.
- **Typography & Brand:** Self-hosted `@fontsource/jost`, `@fontsource/ibm-plex-sans`, and `@fontsource/ibm-plex-mono`; `brand/ometsuke-mark.svg`, `brand/ometsuke-wordmark.svg`, `brand/ometsuke-icon.svg`, and the 24px 1.5px-stroke icons from `brand/icons/`.
- **Theme-synchronized media:** Dark/light toggle persists in `localStorage`, updates Mermaid theme variables, and switches every embedded console screenshot between `*-dark.png` and `*-light.png`.

## Information Architecture

1. **Overview Landing (`/`):** Instrument topbar (`Host/Version`, `108 Policies`, `16 Graphs`, `19 MCP Tools`, `Zero Auto-Enforce`), calm engineering thesis with `ometsuke-icon.svg`, interactive dark/light real console gallery, 3-step quickstart (`macOS replay`, `Linux + Tetragon`, `systemd`), architecture overview diagram, and direct entry points into Guides and Reference Explorers.
2. **Guides (`/docs/<slug>`):** Grouped cleanly into four sidebar sections with section icons (`Watch`, `Decision`, `Enforce`, `Record`, `Settings`):
   - **Start:** Quickstart & Installation, Local Development Compose, Operations Guide, Hardened Systemd Deployment.
   - **Detection & Defense:** Decision Graphs & Judges, Threat Investigation, Autonomous Protection, Workload Egress Firewall, Alerts & Routing, Language Models.
   - **Forensics & Fleet:** Host DFIR, Memory & IOC Hunting (`docs/forensics.md`), Fleet Hub & OIDC RBAC, Backup & Recovery, Security Policy.
   - **Architecture & Research:** System Architecture (`docs/architecture/*`), Design Language, Tetragon & eBPF Research Notes (`docs/research/*`), Changelog.
3. **Interactive Engineering Reference Explorers:**
   - **Policy Catalog (`/reference/policies`):** All 108 monitor-first TracingPolicies + 6 starter packs, filterable by category, hook type (`kprobe`/`lsmhook`/`tracepoint`), and search query, with copyable raw YAML.
   - **Decision Graphs (`/reference/graphs`):** All 16 curated CEL graphs + embedded production graph, displaying diamond step flow, judge thresholds, required policies, MITRE IDs, and raw YAML.
   - **HTTP API Reference (`/reference/api`):** Parsed directly from `api/openapi.yaml`, grouped by domain tag with method badges, auth/seal requirements, parameters, responses, and copyable `curl` examples.
   - **MCP Tools Reference (`/reference/mcp`):** All 19 tools (17 read-only + 2 audited non-enforcing proposals) parsed directly from `internal/adapter/mcp/`, with JSON Schema arguments and `ometsuke mcp-stdio` bridge setup.
4. **Offline Instant Search (`⌘K` / `/`):** Unified index across all documentation sections, headings, policies, graphs, API endpoints, and MCP tools.

## Static Pre-Rendering & GitHub Pages Delivery

- `site/scripts/prerender.ts` renders every route to static `<route>/index.html` using `react-dom/server`, copies `404.html`, writes `.nojekyll` and `sitemap.xml`, and honors `VITE_BASE_PATH` (`/ometsuke/` on GitHub Pages, `/` locally or on a custom domain).
- `.github/workflows/docs.yml` runs `bun install --frozen-lockfile`, `bun run --bun generate`, `bun run --bun build:pages`, uploads `site/dist`, and deploys via official pinned GitHub Pages actions.
