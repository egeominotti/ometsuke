---
name: ometsuke-web-console-and-docs
description: Use when creating or modifying React screens, components, styles, or tests in web/, rebuilding internal/adapter/web/dist, or editing docs/ and site/, or when visual identity, CSP, or axe-core checks fail.
---

# Ometsuke Web Console, Design System and Docs Site

## Overview

The console (`web/`) is an enterprise-grade, bespoke flat-ink security interface embedded into the Go binary at `internal/adapter/web/dist`. The documentation site (`site/`) is generated from `docs/`, `policies/`, `graphs/`, `api/openapi.yaml`, and MCP definitions. Both must pass strict CSP, visual identity, and `axe-core` accessibility checks in dark and light themes.

## Design & Mockup Rules

- **Read the screen mockup first:** open `docs/design/mockups/<Screen>.dc.html` and `<Screen>Light.dc.html` (mapped in `docs/design/mockups/README.md`) before modifying any existing console screen.
- **Bespoke visual grammar:** four-cornered geometry, flat state tags, square human seals, four corner ticks on the active panel, neutral near-black/light surfaces with four signal colours (green, amber, coral red, blue). Never add rounded SaaS cards, pill badges, big-number tile rows, neon glow, or stock icon libraries.
- **Icons & wordmark:** generated from `brand/` via `bun run --bun generate`; never hand-edit generated SVGs or token stylesheets.
- **Event text:** always pass untrusted strings (binaries, paths, args, hostnames, policy names) through `printable()`.

## Strict CSP & Accessibility (`axe-core`) Rules

| Pitfall | Required pattern |
|---|---|
| Modal Radix overlay injects `<style>` -> blocked by CSP | Always use `modal={false}` (as in `web/src/components/Menu.tsx`) or prove zero inline `<style>` injection |
| Missing `<h1>` on empty/fallback routes (e.g. `/assist`) | Always render `<PageHeader title="..." />` even in empty or error states |
| Duplicate `<section aria-label="...">` landmarks (`landmark-unique`) | Include a unique identifier (`signal.id`, `node.id`, etc.) in repeated `<Panel as="section" aria-label={...}>` |
| `jsx-a11y/no-noninteractive-tabindex` on `<pre>` code blocks | Use `whitespace-pre-wrap break-words` without `tabIndex={0}` |
| ESLint `max-lines` (> 300 lines) | Split feature pages into focused panel components (`*Panel.tsx`) and typed API modules (`web/src/api/*.ts`) |

## Build & Testing Discipline

1. Always use the pinned **Bun** toolchain (`bun install --frozen-lockfile`, `bun run --bun ...`, `bun check`, `bun fmt`).
2. Under heavy local CPU/Docker load, run Vitest with `bun run --bun vitest run --maxWorkers=4` to prevent jsdom worker starvation.
3. **Committed embedded build:** whenever `web/src` changes, rebuild `internal/adapter/web/dist` via `cd web && bun run --bun build` and verify on the committed tree that `bun run --bun generate && bun run --bun build` leaves `git status` completely clean.
4. Run `bun run --bun visual` (195 mockup identity + accessibility checks) and `bun run --bun e2e` (real binary Playwright suite) before finishing UI changes.

## Docs Site (`site/`)

- Register new `docs/*.md` guides in `site/scripts/manifest.ts`, map their interactive isometric lab in `site/src/components/DocGuideLab.tsx`, and update the doc count in `site/scripts/generate.test.ts`.
- Verify with `cd site && bun run --bun generate && bun run --bun test && bun run --bun typecheck && bun run --bun build:pages && bun run --bun build` (zero broken internal links, anchors, or missing theme screenshots).
