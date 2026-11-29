# Ometsuke Documentation Site

Static GitHub Pages documentation site built with Bun, Vite, React, TypeScript, and Tailwind v4 using the Ometsuke console's exact design tokens (`docs/design/tokens.json`), custom icons (`brand/`), and single sources of truth (`docs/`, `api/openapi.yaml`, `policies/`, `graphs/`, `internal/adapter/mcp/`).

## Local preview

```bash
cd site
bun install --frozen-lockfile
bun run --bun dev
```

Open `http://127.0.0.1:4174` (or build and serve the statically pre-rendered bundle with `bun run --bun build && bun run --bun preview`).

## GitHub Pages deployment

The workflow at `.github/workflows/docs.yml` builds and publishes `site/dist` to GitHub Pages automatically on pushes to `main` whenever the repository is public (or on manual `workflow_dispatch`). In repository **Settings → Pages**, select **GitHub Actions** as the source.
