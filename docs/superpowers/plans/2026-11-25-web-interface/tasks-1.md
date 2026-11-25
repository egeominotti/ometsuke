# Web interface: Tasks 1–4

Constraints, decisions and the file map are in [README.md](README.md); shared tables in [reference.md](reference.md).

### Task 1: Ledger store: containers and density

**Files:**
- Create: `internal/domain/ledger/density.go`, `internal/domain/ledger/density_test.go`, `internal/app/port/porttest/store_contract_density.go`
- Modify: `internal/app/port/store.go`, `internal/app/port/porttest/store.go`, `internal/app/port/porttest/store_contract.go` (register the new cases), `internal/adapter/sqlite/entries.go`, `internal/adapter/sqlite/containers.go`

**Interfaces:**
- Consumes: `ledger.Entry`, `ledger.Severity`, `ledger.Container`, `errs.ErrInvalid`, `porttest.MakeEntry`, `porttest.RunStoreContract`.
- Produces:
  - `ledger.DefaultDensityWindow = 15 * time.Minute`, `DefaultDensityBuckets = 30`, `MinDensityWindow = time.Minute`, `MaxDensityWindow = 24 * time.Hour`, `MaxDensityBuckets = 120`.
  - `type DensityWindow struct{ From, Until time.Time; Step time.Duration; Buckets int }`; `func NewDensityWindow(newest time.Time, window time.Duration, buckets int) (DensityWindow, error)`; `func (w DensityWindow) Index(at time.Time) (int, bool)`.
  - `type DensityBucket struct{ Start time.Time; Low, Medium, High, Critical int }`; `type Density struct{ Window DensityWindow; Buckets []DensityBucket; Total int }`; `func NewDensity(w DensityWindow) Density` (zero counts, every `Start` set); `func (d *Density) Add(at time.Time, s Severity, n int)`.
  - `port.EntryRepository.Density(ctx context.Context, w ledger.DensityWindow) (ledger.Density, error)`: counts the entries with `From ≤ At < Until` per bucket and severity.
  - `port.ContainerRepository.List(ctx context.Context) ([]ledger.Container, error)`: every non-empty container ID carried by a stored process or a stored container, with name and image when known; named ones first by name, then the unnamed by ID.

- [ ] **Step 1: Write the failing domain tests.**
  - `TestNewDensityWindow` (table), newest `2026-11-25T14:02:11.483Z`: window 0 and buckets 0 → `From 13:47:30Z`, `Until 14:02:30Z`, `Step 30s`, `Buckets 30`; 1 hour and 60 → `Step 1m`, `Until 14:03:00Z`; 15 minutes and 7, 30 seconds and 1, 25 hours and 30, 15 minutes and 121, a negative window, a negative count → each matches `errs.ErrInvalid`.
  - `TestDensityWindowIndex`, on the default window above: `13:47:30Z` → `0, true`; `14:02:29.999Z` → `29, true`; `14:02:30Z` and `13:47:29.999Z` → `false`.
  - `TestDensityAdd`: `Add(14:02:11Z, SeverityCritical, 1)` and `Add(14:02:10Z, SeverityLow, 7)` → bucket 29 has `Low 7`, `Critical 1`, `Total 8`; an instant outside the window changes nothing; `Buckets[0].Start` is `From` and `Buckets[29].Start` is `14:02:00Z`.
- [ ] **Step 2: Write the contract cases** in `store_contract_density.go` and register them in `RunStoreContract`:
  - `DensityCountsBySeverity`: three low entries and one critical in one bucket, one medium in another, one entry exactly at `Until` and one just before `From` → the two buckets carry those counts, `Total` is 5, every other bucket is zero.
  - `DensityOfEmptyStore`: `Total 0` and `w.Buckets` zero buckets with their starts.
  - `ContainersList`: processes in containers `b1` and `a2` and one outside any container; `Put` only `{ID: "b1", Name: "zeta"}` and `{ID: "c3", Name: "alpha"}` → `List` is `c3 (alpha)`, `b1 (zeta)`, `a2` in that order, and no entry for the empty ID.
- [ ] **Step 3: Run them.** `go test ./internal/domain/... ./internal/app/...` → FAIL (undefined names).
- [ ] **Step 4: Implement.** `NewDensityWindow` replaces a zero window or count by the default, requires `window / buckets` to be a whole number of seconds, and sets `Until = newest.UTC().Truncate(Step).Add(Step)`, `From = Until.Add(-window)`; errors wrap `errs.ErrInvalid` with the field name. The fake counts with `Index` and `Add`. SQLite uses one grouped query over `entries.at` (Unix nanoseconds) for the range, and for `List` a union of `processes.container_id` and `containers.id` joined to `containers`.
- [ ] **Step 5: Run them.** `go test ./internal/domain/... ./internal/app/... ./internal/adapter/sqlite/ ./internal/archtest/` → PASS, the new contract cases on both the fake and SQLite.
- [ ] **Step 6: Commit** — "Add the container list and event density to the ledger store".

### Task 2: Contract: `listContainers` and `getDensity`

**Files:**
- Create: `internal/app/view/density.go`, `internal/app/view/density_test.go`, `internal/adapter/shared/apitypes/mapping_density.go`, `internal/adapter/shared/apitypes/mapping_density_test.go`, `internal/adapter/httpapi/density.go`, `internal/adapter/httpapi/density_test.go`, `e2e/console_test.go`
- Modify: `api/openapi.yaml`, `internal/app/api.go`, `internal/app/apptest/viewer.go`, `internal/adapter/shared/apitypes/api.gen.go` (regenerated only)

**Interfaces:**
- Consumes: Task 1.
- Produces:
  - `app.Viewer` gains `Containers(ctx context.Context) ([]ledger.Container, error)` and `Density(ctx context.Context, window time.Duration, buckets int) (ledger.Density, error)`; `view.Service` implements both; `apptest.Viewer` gains the fields `ContainerList []ledger.Container` and `DensityResult ledger.Density` and the method `LastDensity() (time.Duration, int)`.
  - `apitypes.FromContainers([]ledger.Container) ContainerList`; `apitypes.FromDensity(ledger.Density) Density`.
  - The operations below; later tasks call them as `GET /api/v1/containers` and `GET /api/v1/density`.

- [ ] **Step 1: Add to `api/openapi.yaml`**, under `paths` and `components.schemas`:

```yaml
  /api/v1/containers:
    get:
      operationId: listContainers
      summary: List the containers the ledger has seen.
      description: Named containers first by name, then the unnamed by ID.
      responses:
        '200':
          description: The containers.
          content:
            application/json:
              schema: {$ref: '#/components/schemas/ContainerList'}
  /api/v1/density:
    get:
      operationId: getDensity
      summary: Count entries per time bucket and severity.
      description: >-
        The window ends at the end of the bucket that holds the newest entry,
        so a replayed recording shows its own last minutes; with an empty
        ledger it ends now. `window_seconds` must be a whole multiple of
        `buckets`.
      parameters:
        - {name: window_seconds, in: query, schema: {type: integer, minimum: 60, maximum: 86400}}
        - {name: buckets, in: query, schema: {type: integer, minimum: 1, maximum: 120}}
      responses:
        '200':
          description: The counts, oldest bucket first.
          content:
            application/json:
              schema: {$ref: '#/components/schemas/Density'}
        '400': {$ref: '#/components/responses/BadRequest'}
    ContainerList:
      type: object
      required: [containers]
      properties:
        containers: {type: array, items: {$ref: '#/components/schemas/Container'}}
    DensityBucket:
      type: object
      required: [start, low, medium, high, critical]
      properties:
        start: {type: string, format: date-time}
        low: {type: integer, minimum: 0}
        medium: {type: integer, minimum: 0}
        high: {type: integer, minimum: 0}
        critical: {type: integer, minimum: 0}
    Density:
      type: object
      required: [from, until, bucket_seconds, total, buckets]
      properties:
        from: {type: string, format: date-time}
        until: {type: string, format: date-time, description: Exclusive end of the window.}
        bucket_seconds: {type: integer, minimum: 1}
        total: {type: integer, format: int64, minimum: 0}
        buckets: {type: array, items: {$ref: '#/components/schemas/DensityBucket'}}
```

- [ ] **Step 2: Regenerate.** `go generate ./...`; `git diff --stat` names only `api.gen.go`.
- [ ] **Step 3: Write the failing tests.**
  - `view`: `TestDensityEndsAtNewestEntry` (entries at `14:02:11.483Z` and `13:58:02.33Z` on the fake store → `Window.Until` is `14:02:30Z`, `Total 2`); `TestDensityOfEmptyLedgerEndsNow` (`Total 0`, 30 buckets, `Until` not before the test started); `TestDensityRejectsBadWindow` (15 minutes and 7 → `errs.ErrInvalid`); `TestContainersComeFromTheStore`.
  - `apitypes`: `TestFromDensity` (`bucket_seconds` 30, `from` and `until` in UTC, `buckets` non-nil when empty); `TestFromContainersIsNeverNull` (nil in → `containers: []` in JSON).
  - `httpapi`: `TestGetDensity` (`?window_seconds=3600&buckets=60` reaches the viewer as one hour and 60; the body has the five required properties); `TestGetDensityDefaults` (no parameters reach the viewer as zero and zero); `TestGetDensityNonIntegerIs400` (`window_seconds=abc` → 400 `application/problem+json`); `TestGetDensityInvalidFromDomainIs400` (the viewer returns `errs.ErrInvalid`; the generated server does not check `minimum`, the domain does); `TestListContainers`.
  - `e2e/console_test.go`: `TestBinaryListsContainers` — after the 11 entries are stored, `/api/v1/containers` holds exactly `{"id":"9c41d07be2a1f3c5d8e0b7a6c4f2e1d","name":"checkout-api","image":"registry.example/checkout-api:2.4.1"}`. `TestBinaryCountsDensity` — `/api/v1/density` answers `total 11`, 30 buckets, `bucket_seconds 30`, `from 2026-11-25T13:47:30Z`, `until 2026-11-25T14:02:30Z`; bucket 29 has `low 7, critical 1`; buckets 21, 23 and 26 have `low 1`; every other count is 0; `?window_seconds=10` answers 400.
- [ ] **Step 4: Run them.** `go test ./...` → FAIL.
- [ ] **Step 5: Implement.** `view.Density` reads the newest entry with `Entries().List` at limit 1 (the clock when there is none), builds the window in the domain and asks the store. The handlers convert `window_seconds` to a duration and map through `apitypes`; domain errors already become statuses in `errors.go`.
- [ ] **Step 6: Run everything.** `go test -race ./...` → PASS; `go fix -diff ./...` and `gofmt -l .` print nothing.
- [ ] **Step 7: Commit** — "Add listContainers and getDensity to the contract and the API".

### Task 3: The web workspace and its rules

**Files:**
- Create: `web/package.json`, `web/pnpm-lock.yaml`, `web/.node-version`, `web/tsconfig.json`, `web/vite.config.ts`, `web/eslint.config.js`, `web/index.html`, `web/src/app/main.tsx`, `web/src/theme/app.css`, `web/src/theme/base.css`, `web/src/test-setup.ts`, `web/src/rules.test.ts`
- Modify: `.gitignore`, `internal/archtest/length_test.go`

**Interfaces:**
- Produces: the scripts every later task and CI run, from `web/`:

  | Script | Command |
  |---|---|
  | `dev`, `dev:fixtures` | `vite`, `vite --mode fixtures` |
  | `generate` | `node scripts/generate.ts` (Task 4) |
  | `lint`, `typecheck`, `test` | `eslint .`, `tsc --noEmit`, `vitest run` |
  | `build` | `vite build` (first run in Task 17) |
  | `build:fixtures`, `preview:fixtures` | `vite build --mode fixtures --outDir dist-fixtures`, `vite preview --outDir dist-fixtures --port 4173 --strictPort` |
  | `visual`, `e2e` | `playwright test --project=identity`, `playwright test --project=binary` (Tasks 5, 18) |

  Path aliases `@/` → `web/src/`, `@brand/` → `brand/`. The stylesheet entry `src/theme/app.css`. The classes `.dot-grid` and `.corner-ticks`.

- [ ] **Step 1: Create the package.** `private`, `"type": "module"`, `"version": "0.0.1"`, `"packageManager"` set to the installed pnpm (`pnpm --version`), `.node-version` holding `26`. Install with `pnpm add` and `pnpm add -D` the packages of the README's Tech Stack that this task and Tasks 4–8 use (not Playwright's browsers). No `shadcn`, no React Flow, no CodeMirror.
- [ ] **Step 2: Configure.**
  - `tsconfig.json`: `strict`, `noUncheckedIndexedAccess`, `verbatimModuleSyntax`, `jsx: react-jsx`, the two aliases; it covers `src`, `scripts`, `visual`, `e2e` and the config files. Files run directly by Node (`scripts/`, `visual/`, `e2e/`) use only syntax Node can strip: no enums, no parameter properties.
  - `vite.config.ts`: the React and Tailwind plugins; `build.outDir` `../internal/adapter/web/dist` with `emptyOutDir: true` and `assetsInlineLimit: 0`, so every font and image is a file and the page needs no `data:` source; the dev server proxies `/api` to `http://127.0.0.1:7070`; Vitest runs in `jsdom` with `src/test-setup.ts` (jest-dom matchers) over `src/**/*.test.{ts,tsx}`, `scripts/**/*.test.ts` and `visual/**/*.test.ts`.
  - `src/theme/app.css`: Tailwind 4 without its preflight, as its documentation describes: declare `@layer theme, base, components, utilities;`, import `tailwindcss/theme.css` into `theme` and `tailwindcss/utilities.css` into `utilities`, then import `base.css` into `base`. Task 4 adds the generated files and the fonts here.
  - `src/theme/base.css`, complete: `html { background: var(--bg) }`; `body { margin: 0 }`; `a { color: var(--link) }` and `a:hover { color: var(--ink) }`; `:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px }`; under `prefers-reduced-motion: reduce`, no transition and no animation on anything; `:root[data-theme="dark"] { color-scheme: dark }` and the same for light; `.dot-grid` with the gradient and the 24px pitch of `Main:23` in `var(--accent-soft)`; `.corner-ticks` with the eight gradients, sizes and positions of `Main:60` in `var(--live)`.
  - `eslint.config.js`: `typescript-eslint` recommended with type information, `react-hooks`, `jsx-a11y`; `max-lines` at `{ max: 300, skipBlankLines: false, skipComments: false }`; `eslint-plugin-boundaries` with one element per folder of `src` and exactly the allowances of the README's "Imports point inward"; `no-restricted-syntax` on `JSXAttribute[name.name='dangerouslySetInnerHTML']` with the message "Event text is data: render it as text"; ignores `**/generated/**`, `dist-fixtures`, `test-results`, `playwright-report`.
  - `.gitignore` gains `web/node_modules/`, `web/dist-fixtures/`, `web/test-results/`, `web/playwright-report/`. `skipNames` in `length_test.go` gains `pnpm-lock.yaml`.
- [ ] **Step 3: Write `src/rules.test.ts`.** `no colour literal outside the theme` walks `src` (`.ts`, `.tsx`, `.css`), skips `theme/generated/` and `theme/figure.css`, and fails, naming file and line, on `#` followed by 3 to 8 hex digits at a word boundary, `rgb(`, `rgba(`, `hsl(` or `hsla(`.
- [ ] **Step 4: Prove each rule can fail.** Add `src/domain/probe.ts` importing `../components/probe`; `src/components/probe.tsx` with 301 lines, one `dangerouslySetInnerHTML` and one `'#ff0000'`.
  Run: `pnpm lint; pnpm test`
  Expected: lint reports `boundaries`, `max-lines` and `no-restricted-syntax`; `rules.test.ts` fails naming `components/probe.tsx`.
- [ ] **Step 5: Remove the probes; mount an empty `<main>` from `src/app/main.tsx`** into the `<div id="root">` of `index.html` (`<html lang="en">`, title "Ometsuke", no inline script or style).
  Run: `pnpm lint && pnpm typecheck && pnpm test && pnpm build:fixtures` and, from the repository root, `go test ./internal/archtest/`
  Expected: all pass; `dist-fixtures/index.html` exists and is not listed by `git status`.
- [ ] **Step 6: Commit** `web/`, `.gitignore`, `length_test.go` — "Add the web workspace with its lint, type and test rules".

### Task 4: Generated sources: tokens, icons, API types, fonts

**Files:**
- Create: `web/scripts/generate.ts`, `web/scripts/gen-tokens.ts`, `web/scripts/gen-icons.ts`, `web/scripts/gen-api.ts`, `web/scripts/gen-seal-font.ts`, `web/scripts/lib/tokens.ts`, `web/scripts/lib/svg.ts`, `web/scripts/lib/tokens.test.ts`, `web/scripts/lib/svg.test.ts`, `web/src/theme/figure.css`, `web/src/theme/fonts.css`
- Generated and committed: `web/src/theme/generated/{tokens.css,tailwind-theme.css,seal-glyphs.woff2}`, `web/src/components/icons/generated/*.tsx` with `index.ts`, `web/src/components/brand/generated/Wordmark.tsx`, `web/src/api/generated/schema.d.ts`
- Modify: `web/src/theme/app.css` (import the generated files, `figure.css`, `fonts.css`)

**Interfaces:**
- Consumes: `docs/design/tokens.json`, `brand/icons/*.svg`, `brand/ometsuke-wordmark.svg`, `api/openapi.yaml` (with Task 2's operations).
- Produces:
  - **CSS variables.** Each themed token as `--<name>` (`--bg`, `--ink-muted`, `--shadow-overlay`) under `:root, :root[data-theme="dark"]`, again under `:root[data-theme="light"]`, and the light values once more for `:root:not([data-theme])` inside `@media (prefers-color-scheme: light)`, so the first paint follows the system before any script runs; on `:root` alone the brand colours, `--space-<n>`, `--radius-none`, `--radius-sm`, `--size-<name>` (`--size-topbar: 48px`) and `--font-display`, `--font-sans`, `--font-mono`.
  - **Tailwind theme.** Tailwind's own colours, radii, shadows and text sizes cleared, then one entry per token: `bg-surface`, `text-ink-muted`, `border-border-strong`, `shadow-overlay`, `rounded-sm`, `font-mono`, and one text utility per type style carrying its line height, weight and letter spacing (`text-body`, `text-label`, `text-code-sm`, `text-heading` …). Tailwind's 4px spacing step already equals the token scale and is kept.
  - **Icons.** `import { IncompleteIcon } from '@/components/icons/generated'`: one component per file, PascalCase plus `Icon` (`watch.svg` → `WatchIcon`), props `SVGProps<SVGSVGElement> & { size?: number }` with `size` 16 by default; it renders the file's `viewBox` and path with `fill="none"`, `stroke="currentColor"`, `strokeWidth={1.5}`, `strokeLinecap="butt"`, `strokeLinejoin="miter"`, and `aria-hidden` unless an `aria-label` is passed. Passed props override these.
  - **`Wordmark`.** Props `{ width?: number; height?: number }`, 100 and 18 by default (`Topbar:19`). The eight paths of the file's `<g>` with their transforms, without its background `<rect>`; `viewBox="0 0 345 62"`, `fill="none"`, `stroke="currentColor"`, `strokeWidth={6}`, `strokeLinejoin="miter"`, `role="img"`, `aria-label="ometsuke"`.
  - **API types.** `paths` and `components` from `openapi-typescript`.
  - **Fonts.** Families `IBM Plex Sans` (400, 600), `IBM Plex Mono` (400, 500), `Jost` (500), `Noto Sans JP` (500). `figure.css` holds the four variables of reference section 3.

- [ ] **Step 1: Write the failing tests.**
  - `tokens.test.ts`: on a three-token sample, `tokensCss` puts the dark value under `:root, :root[data-theme="dark"]`, the light value under `:root[data-theme="light"]`, and a token with a single value once under `:root`. On the real file: `--bg` is `#151619` dark and `#f4f4f2` light; every themed token appears in both blocks; `--size-sidebar: 232px`; `--space-12: 48px`. `tailwindTheme` contains `--color-*: initial`, `--color-ink-muted: var(--ink-muted)`, `--text-label: 11px` and `--text-label--letter-spacing: 0.06em`. A token whose value is neither a string nor a `{dark, light}` pair throws.
  - `svg.test.ts`: `iconComponent('incomplete', text)` is named `IncompleteIcon` and holds the path `M12 3l9 9-9 9-9-9zM12 8v5M12 15.5v1`; an SVG holding anything but `<path d [transform]>` under its root (a `<script>`, an `on…` attribute, an `href`) throws; `wordmarkComponent(text)` has eight paths, no `rect` and the view box `0 0 345 62`; the real folder yields 24 components.
- [ ] **Step 2: Run them.** `pnpm test` → FAIL (undefined functions).
- [ ] **Step 3: Implement the generators.** `lib/` holds pure functions from text to text; each `gen-*.ts` reads, calls them and writes, starting every generated text file with `// Code generated by web/scripts; DO NOT EDIT.` (a CSS comment in CSS). `gen-api.ts` runs `openapi-typescript` on `../api/openapi.yaml`. `gen-seal-font.ts` cuts the seven characters `見判令録機可否` out of `@fontsource/noto-sans-jp/files/noto-sans-jp-japanese-500-normal.woff2` with `subset-font` into `seal-glyphs.woff2`. `generate.ts` runs the four.
- [ ] **Step 4: Write `fonts.css` and `figure.css`.** `fonts.css` imports the `latin` and `latin-ext` files of `@fontsource/ibm-plex-sans` at 400 and 600, of `@fontsource/ibm-plex-mono` at 400 and 500, and of `@fontsource/jost` at 500, and declares `Noto Sans JP` at weight 500 from `./generated/seal-glyphs.woff2`. No other subset is imported, so no other font file reaches the build.
- [ ] **Step 5: Generate and check.**
  Run: `pnpm generate && pnpm lint && pnpm typecheck && pnpm test && pnpm build:fixtures`
  Expected: PASS. Then `pnpm generate` again: `git status --porcelain` lists nothing new. If the subset font or any other output differs between two runs, stop and report.
- [ ] **Step 6: Commit** — "Generate the theme, the icons, the wordmark and the API types from their sources".
