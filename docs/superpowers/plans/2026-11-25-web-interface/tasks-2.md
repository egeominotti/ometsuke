# Web interface: Tasks 5–8

Constraints, decisions and the file map are in [README.md](README.md); shared tables in [reference.md](reference.md). `File:12-20` names lines of a mockup in `docs/design/mockups/`.

### Task 5: The mockup renderer and the identity check

**Files:**
- Create: `web/visual/mockup/template.ts`, `web/visual/mockup/render.ts`, `web/visual/mockup/serve.ts`, their tests `template.test.ts`, `render.test.ts`, `light.test.ts`; `web/visual/sources.ts`, `web/visual/compare.ts`, `web/visual/compare.test.ts`, `web/visual/gate.ts`, `web/visual/gate.test.ts`, `web/visual/capture.ts`, `web/visual/text.ts`, `web/visual/approvals.ts`, `web/visual/approvals.test.ts`, `web/visual/approved-differences.json`, `web/visual/screens.ts`, `web/visual/identity.spec.ts`, `web/visual/gate.spec.ts`, `web/playwright.config.ts`

**Interfaces:**
- Consumes: the mockups, `canvas.json`, `tokens.json`, `brand/`, the fixtures build of Task 3.
- Produces:
  - `renderMockup(name: string, opts: { theme: 'dark' | 'light'; fontFaces?: string; props?: Record<string, unknown> }): string` — a complete HTML document for `<name>.dc.html`, or for `<name>Light.dc.html` when `theme` is `light`.
  - `comparePng(expected: Buffer, actual: Buffer, masks: Region[]): { total: number; largestCluster: number; diff: Buffer }` with a zero-pixel budget (README Decision 8; the first version allowed clusters of 8 and 200 in all) and `PIXEL_THRESHOLD` derived at start: 0.9 times the distance of the closest pair of distinct colours of `tokens.json` and `figure.css` within a theme (pixelmatch's OKLab HyAB distance, anti-aliased pixels excluded); `type Region = { x: number; y: number; width: number; height: number }`.
  - `judge(expected: Capture, actual: Capture, approvals: Approval[]): { problems: string[]; … }` in `gate.ts`, the gate of Decision 8; `Capture` holds the full-page PNG, the scroll size, the visible lines and the marks (seals and filled tags with their computed colours).
  - `visibleText(page: Page): Promise<string[]>` — the page's visible lines, whitespace collapsed, empty lines dropped; a `<select>` gives only its selected option, an `<input>` or `<textarea>` its value or else its placeholder, and text inside an element whose box is 1px by 1px or smaller is ignored (visually hidden labels, the skip link).
  - `screens: ScreenCase[]` in `screens.ts`, `type ScreenCase = { mockup: string; path: string; props?: Record<string, unknown> }`; it starts empty and every screen task appends its row. The viewport comes from `canvas.json` by mockup file name.
  - `approved-differences.json`: an array of `{ "screen": string, "theme": "dark" | "light" | "both", "kind": "text" | "region", "expected"?: string, "actual"?: string, "region"?: Region, "reason": string }`, seeded with the row of reference section 6 (`kind` `text`, `expected` "4 steps below the container's first process", `actual` "3 steps below the container's first process").
  - Playwright projects `identity` (folder `visual`, Chromium, device scale factor 1, a web server running `pnpm build:fixtures && pnpm preview:fixtures` at `http://127.0.0.1:4173`) and `binary` (folder `e2e`, filled in Task 18).

The component format, as the mockups use it (the mockups' README, "How to read a file"):

- The page is the content of `<x-dc>`. The children of `<helmet>` go to `<head>`; its Google Fonts `<link>` is dropped, its `<style>` kept.
- The `<script type="text/x-dc">` declares `class Component extends DCLogic` with `renderVals()`. `this.props` holds the `default` of every key of `data-props` that does not start with `$`, overridden by the attributes of an importing `<dc-import>`.
- `{{ a.b }}` in a text node or an attribute value is a dotted path into the values, inserted as text. `<sc-for list="{{ xs }}" as="x">` repeats its children per item; `<sc-if value="{{ v }}">` keeps them when the value is truthy; `hint-…` attributes are dropped.
- `<dc-import name="Topbar" …>` is replaced by the rendered nodes of `Topbar.dc.html`.
- `/_blob/ed9324c8e8656dcf4f78001b7873542d` becomes `brand/ometsuke-mark.svg` and `/_blob/a56677c34d16946b19552f18bbb598a5` becomes `brand/ometsuke-icon.svg`; any other `/_blob/` path throws.
- The wrapper adds three things only: the `@font-face` rules passed in `fontFaces`, and on `<html>` the theme's `color-scheme` and its `bg` as background, as the interface's own `base.css` does, so native controls and the ground around a board match.

- [ ] **Step 1: Write the failing unit tests** (Vitest).
  - `template.test.ts`: a path in text and in an attribute; nested `sc-for` (the buckets of `Main` give 30 columns and 134 cells); a falsy `sc-if` leaves nothing; a value `<b>x</b>` arrives as text.
  - `render.test.ts`: `renderMockup('Main', dark)` holds "Overview", the top bar's "lab-vm-01", and the sidebar item "Overview" at weight 600; `Events` marks "Events" instead; every `.dc.html` on disk renders with no `sc-for`, `sc-if`, `dc-import`, `helmet`, `{{` or `fonts.googleapis.com` left; the top bar's image points at the mark.
  - `light.test.ts`, on rendered light mockups (`renderMockup(name, { theme: 'light' })` reads `<name>Light.dc.html`): the primary "Read the case" of `Main` has ground `#b9770e` and text `#151619`; the Medium tag has border and text `#7a5200`; the Critical tag has ground `#b3391f`; the page ground is `#f4f4f2`; every one of the 15 light files renders, and every colour in it is a light token of `tokens.json` or a light figure colour of reference section 3 (a test lists any other).
  - `compare.test.ts`: the derived threshold lies below the closest token pair and tells it apart; equal images → 0; a 20×20 block → one cluster of 400; any differing pixel fails; 201 scattered pixels fail, 200 pass; a mask over the block → 0; different sizes throw.
  - `gate.test.ts`: a page 1px off passes and 2px off fails on size; pixels, text and marks each fail; an approved region passes and an unused one is stale; overflow below the board is compared.
  - `approvals.test.ts`: the file parses; an entry with an unknown key, an empty `reason`, or neither `expected`/`actual` nor `region` is rejected.
- [ ] **Step 2: Run them.** `pnpm test` → FAIL.
- [ ] **Step 3: Implement the renderer, the rules and the comparison.** `render.ts` parses with jsdom and evaluates the component script with a `DCLogic` base class that only stores `props`. `compare.ts` paints the masks on both images, then calls `pixelmatch`.
- [ ] **Step 4: Write `identity.spec.ts`.** `serve.ts` fulfils `**/__mockup/**` on the preview origin: `/__mockup/<name>?theme=<t>` with `renderMockup` (its `fontFaces` are every `@font-face` rule found in the CSS files of `dist-fixtures/assets`, so both pages use the same font files) and `/__mockup/logo/<file>` from `brand/`. For each row of `screens` and each theme the spec:
  1. sets the viewport to the mockup's canvas size and emulates the colour scheme;
  2. opens the reference, waits for `document.fonts.ready`, takes a full-page screenshot with animations disabled and the caret hidden, and reads the scroll size, `visibleText` and the marks;
  3. opens `path` on the preview server, waits until fonts are loaded and no element has `aria-busy="true"`, and does the same;
  4. fails when `judge` finds a problem (Decision 8), after removing what the approvals for that screen and theme cover; it attaches `expected.png`, `actual.png`, `diff.png` and the differing lines;
  5. fails with "remove the stale approval" when an approved difference did not occur. An approval naming no mockup fails; one for a mockup without a row is listed as a skipped, pending test.
  It also holds three fixed tests: `a mockup equals itself` (two renders of `Main` pass the gate), `a different screen is caught` (`Main` against `Events` fails on size, pixels and text), and `contact sheet`, which writes full-page `test-results/mockups/<name>-<theme>.png` for the 15 mockups in both themes. `gate.spec.ts` applies known wrong changes to rendered references (weights, gaps, fonts, letter-spacing, ink, borders, grounds, the dot grid, the active mark, a rule below the board, a taller page, a chip colour) and requires each to fail; an exact re-render passes.
- [ ] **Step 5: Run it.** `pnpm exec playwright install chromium`, then `pnpm test && pnpm visual`.
  Expected: unit tests pass; the fixed tests and the gate tests pass; 30 PNG files exist. Open four of them (`Main-dark`, `Main-light`, `DecisionDetail-light`, `Sidebar-dark`) and say in the report what they show; the maintainer compares the sheet with the canvas once.
- [ ] **Step 6: Commit** — "Add the mockup renderer and the visual identity check".

### Task 6: Design language: words, tags, seals, panels, actions

**Files:**
- Create: `web/src/domain/{time,ids,words,severity,sentence}.ts` with `time.test.ts`, `ids.test.ts`, `words.test.ts`; `web/src/components/{Tag,Mark,Seal,SectionSeal,Panel,Button,PageHeader,RichText,RefMark}.tsx` with `marks.test.tsx` and `actions.test.tsx`

**Interfaces:**
- Consumes: the generated theme, icons and API types of Task 4.
- Produces, in `domain` (pure functions, no React): everything in reference section 4 under the names given there; `severityLook(s: string): { tone: 'danger' | 'warning' | 'info'; filled: boolean }` (critical → danger filled; high → danger; medium → warning; anything else → info); `severityRank(s: string): number` (low 1 to critical 4, unknown 0), the order the contract documents; `Sentence`, `Part`, `Tone` as in reference section 7.
- Produces, in `components` (each matches the mockup lines named; props beyond these are passed to the root element):

  | Component | Props | Exact values at |
  |---|---|---|
  | `Tag` | `tone: 'danger' \| 'warning' \| 'info' \| 'live' \| 'success'`, `filled?`, `size?: 'row' \| 'head'` | `Main:140` (row, padding `0 6px`), `Main:63` (head, `1px 6px`); filled text is `bg` |
  | `SeverityTag` | `severity: string`, `size?` | the look from `severityLook`, the word as sent |
  | `Mark` | `tone`, `shape: 'square' \| 'diamond'`, `size: 7 \| 8 \| 9 \| 12 \| 14` | `Main:69`, `Main:139`, `ProcessTree:43`, `DecisionDetail:63,97` |
  | `LiveMark` | `mono?`, children | `Main:131`, `Events:28` |
  | `Seal` | `verdict: 'approved' \| 'rejected' \| 'machine' \| 'owed'`, `size: 30 \| 48 \| 64`, `glyph?: 15 \| 16` | `Decisions:67` and `:90-95`, `AuditLog:45` and `:68-70`, `Decisions:52`, `Main:78` |
  | `SectionSeal` | `char: '見' \| '判' \| '令' \| '録' \| '機'`, `size: 22 \| 32` | `Sidebar:20`, `Main:26` |
  | `Panel` | `as?`, `ticks?` | `Main:31` (surface and hairline), `Main:60` (ticks, with `background-color` so the tick images stay) |
  | `Button`, `ButtonLink` | `variant: 'primary' \| 'outline'`, `size?: 28 \| 32 \| 36`, `seal?: '可' \| '否'`, `icon?` | buttons `Policies:28`, `Main:28`, `PolicyDetail:42`, `Events:29`; links `Main:75`, `Main:98`; sealed `DecisionDetail:154-155` |
  | `PageHeader` | `seal?`, `title`, `crumb?: { label: string; to: string }`, `mono?`, children | `Main:25-29`, `DecisionDetail:25-32`, `PolicyDetail:25-33` |
  | `RefMark` | `n: number`, `to?: string` | `DecisionDetail:44` (link), `:116` (plain) |
  | `RichText` | `value: Sentence` | strong → weight 600; code → mono; tone → its colour at weight 600; link → a router link (mono at 13px when `code`); ref → `RefMark` |

  A seal is `role="img"` named "Approved", "Rejected" or "Done by Ometsuke"; an owed seal and every section seal are `aria-hidden`. A `Button` is a `<button>` and a `ButtonLink` an `<a>`: their box models differ exactly as the mockup lines do (the outlined link is 34px tall, the outlined button 32px); do not unify them.

- [ ] **Step 1: Write the failing tests.**
  - `time.test.ts`: `clock('2026-11-25T14:02:11.48Z')` → `14:02:11.480Z`; `clock('2026-11-25T15:02:11.482+01:00')` → `14:02:11.482Z`; `clockSeconds` → `14:02:11Z`; `clockMinutes('2026-11-25T13:47:30Z')` → `13:47`; `dayMinute('2026-11-24T22:18:05Z')` → `24 Nov 22:18Z` and, with `zone` false, `24 Nov 22:18`; `daySecond('2026-11-25T14:02:11Z')` → `25 Nov 14:02:11Z`; a string that is no date comes back unchanged.
  - `ids.test.ts`: `shortExecId('abcdefghNTI3MTQ=')` → `…NTI3MTQ=`; an ID of 8 characters or fewer comes back whole; `shortContainerId('9c41d07be2a1f3c5d8e0b7a6c4f2e1d')` → `9c41d07be2a1`; `commandLine({ binary: '/bin/sh', args: '' })` → `/bin/sh`; `count(6180)` → `6,180`.
  - `words.test.ts`: every row of reference section 4; `unknown words pass through` — `gapWords(['novel'])` is "novel", `actionWords('teleport')` is "teleport", `headline` of kind `quantum` with hook `x` is "A quantum event on x", `severityLook('urgent')` is info and not filled.
  - `marks.test.tsx`: `SeverityTag` critical has `data-tone="danger"`, `data-filled="true"` and the text "critical"; "urgent" renders as info with its word; an approved `Seal` is an image named "Approved" showing 可; an owed seal has no accessible name; `Panel ticks` has the class `corner-ticks`.
  - `actions.test.tsx`: a sealed `ButtonLink` is a link named "Approve and isolate" (the chip is hidden from the name) with its `href`; `RichText` of `['In ', { code: '6,180' }, { tone: 'success', text: 'None were lost.' }, { link: 'Two are waiting', to: '/decisions' }, '<b>x</b>']` renders one `code`, one link to `/decisions`, and the last part as the literal text `<b>x</b>`.
- [ ] **Step 2: Run them.** `pnpm test` → FAIL.
- [ ] **Step 3: Implement.** Dates are formatted with `Date`'s UTC getters, not `Intl`, so the output does not depend on the machine's locale. Each component exposes its variant as `data-` attributes for tests and takes its values from the mockup lines above.
- [ ] **Step 4: Run them.** `pnpm lint && pnpm typecheck && pnpm test` → PASS.
- [ ] **Step 5: Commit** — "Add display functions and the first components of the design language".

### Task 7: Design language: fields, wells, lists and figures

**Files:**
- Create: `web/src/components/{Field,CommandWell,Notice,DefinitionList,Rail,IncompleteMark,PolicyBlock,Gauge,RouteStep,DensityStrip,Bars,StepMark,StatusWord,StatePanel,NotAvailable,NotYet}.tsx` with `fields.test.tsx`, `figures.test.tsx`, `states.test.tsx`

**Interfaces:**
- Consumes: Task 6.
- Produces:

  | Component | Props | Exact values at |
  |---|---|---|
  | `Field` | `label`, `htmlFor`, children | `Events:33-34` |
  | `TextInput`, `Select`, `TextArea`, `Checkbox` | native props, `mono?` | `DecisionDetail:130`, `Graphs:75`, `FirstRun:36`; `Events:42`; `DecisionDetail:151`; `Settings:80` (native, `accent-color` `ink`) |
  | `InputWell` | `icon`, children | `Events:35-38`, `ProcessTree:28-32`; the ring shows on `:focus-within` |
  | `CommandWell` | children, `copyText?: string` | `Main:67`; with the copy button `Events:96-99` |
  | `Notice` | `title`, children, `inline?` | `Events:117-120`, `ConfirmEnforce:34-41`; inline `Policies:71-75` |
  | `DefinitionList` | `labelWidth: 112 \| 170`, `gap?: 8 \| 10`, `rows: { label: string; value: ReactNode; mono?: boolean }[]` | `Events:100-111`, `Health:64-72`, `Settings:71-78` |
  | `Rail` | `tone`, `strong?` | `Main:139`; strong `Health:38` |
  | `IncompleteMark` | `label: string`, `size?: 14 \| 16` | `Events:77`, `Events:86`: an image named by `label`, with a `<title>` |
  | `PolicyBlock` | `standing: 'enforcing' \| 'watching' \| 'partial' \| 'not loaded' \| 'unproven'`, `size: 18 \| 26 \| 40 \| 44`, `drawing?: 'faces' \| 'outline'`, `strokeWidth?: 1 \| 1.2` | faces `Main:115` with `Main:169-174` and `Policies:84-90`; outline (the generated `PolicyIcon` with round joins) `Policies:67-68`, `PolicyDetail:26`; solid `ConfirmEnforce:27` |
  | `Gauge` | `value`, `low`, `high` (numbers 0 to 1) | `DecisionDetail:75-84` |
  | `RouteStep`, `RouteLine` | `kind`, `mark: 'question' \| 'action'`, `line?`, `onward?`, `selected?`, children; `hops: { text: string; value?: string; uncertain?: boolean; action?: boolean }[]` | `DecisionDetail:62-68` and `:96-102`, `Graphs:44-54`; `Main:68-74` |
  | `DensityStrip` | `columns: { routine: number; medium: number; high: number }[]` (squares, bottom to top) | `Main:33-41` |
  | `ShareBar`, `Meter` | `parts: { value: number; tone }[]`, `label`; `percent`, `label` | `Graphs:91-93`; `Settings:62` |
  | `StepMark` | `done?: boolean` | `PolicyDetail:80` with `:123-124` (done and not done); `FirstRun:44` (not done) |
  | `StatusWord` | `tone`, children | `Settings:36`, `Health:55-57` |
  | `StatePanel` | `state: 'loading' \| 'empty' \| 'error'`, children, `onRetry?` | a `Panel` with 20px padding; loading says "Reading the ledger" and sets `aria-busy="true"`; error shows the message and an outlined button "Try again" |
  | `NotAvailable`, `NotAvailableInline` | `area: Area`, `seal`, `title`; `sentence` | reference section 5 |
  | `NotYetProvider`, `useNotYet()` | returns `() => void` | announces "Not available yet" in one polite live region |

  The gauge is `role="img"` and its name is "`{value}` on a scale from 0 to 1. Below `{low}` is no, above `{high}` is yes, between them is uncertain.", each number with two decimals. `Area` is declared in `domain/sentence.ts` beside `Tone` and re-exported by the client in Task 8.

- [ ] **Step 1: Write the failing tests.**
  - `fields.test.tsx`: a `Field` labels its control; `CommandWell` with `copyText` shows a button "Copy the command line" that calls `navigator.clipboard.writeText` with the full text and announces "Copied"; without a clipboard the button is absent; the text `<img src=x onerror=alert(1)>` inside a well is literal text and creates no `img`.
  - `figures.test.tsx`: `Gauge` 0.94 with 0.15 and 0.85 is named "0.94 on a scale from 0 to 1. Below 0.15 is no, above 0.85 is yes, between them is uncertain."; `IncompleteMark` is an image named by its label; `PolicyBlock` carries `data-standing`; `DensityStrip` of 30 columns renders 30 columns and is hidden from assistive technology; `ShareBar` is an image named by `label`.
  - `states.test.tsx`: `NotAvailable area="policies"` shows the label "Not available yet", the heading "No policies to show yet" and a link "Open the ledger" to `/events`; each of the six areas has its heading; `StatePanel state="loading"` is busy; `state="error"` calls `onRetry` from "Try again"; `useNotYet()` puts "Not available yet" in the live region.
- [ ] **Step 2: Run them.** `pnpm test` → FAIL.
- [ ] **Step 3: Implement** from the mockup lines above.
- [ ] **Step 4: Run them.** `pnpm lint && pnpm typecheck && pnpm test` → PASS.
- [ ] **Step 5: Commit** — "Add fields, figures and state panels to the design language".

### Task 8: The client, the stream and the data hooks

**Files:**
- Create: `web/src/api/client.ts`, `web/src/api/unavailable.ts`, `web/src/api/provider.tsx`, `web/src/api/pending/{status,desk,graphs,policies,health,audit,settings,agent}.ts`, `web/src/api/http/{client,ledger,stream}.ts`, `web/src/api/hooks/{loadable,usePending,useLedger,useEntry,useTree,useContainers,useDensity}.ts`, `web/src/fixtures/client.ts`, tests `http/ledger.test.ts`, `http/stream.test.ts`, `hooks/useLedger.test.tsx`, `hooks/loadable.test.tsx`

**Interfaces:**
- Consumes: `schema.d.ts`; the stream contract in the description of `api/openapi.yaml`.
- Produces:
  - `client.ts` exactly as reference section 7. Each pending area is an empty interface in its own file under `api/pending/` (`StatusApi`, `DeskApi`, `GraphsApi`, `PoliciesApi`, `HealthApi`, `AuditApi`, `SettingsApi`, `AgentApi`); the task that builds a screen adds its methods and view models there. Each file opens with a comment naming what will feed it: `health`, `agent` and the top bar's connection from the live Tetragon plan; `policies` and `audit` from the policies plan; `graphs` and the cases of `desk` from the decisions plan; explanations and seals from the plan after it; `settings` is not on the roadmap yet.
  - `createUnavailable<T extends object>(area: Area): T` — every method call rejects with `NotAvailableError(area)`.
  - `createHttpClient(deps?: { fetch?: typeof fetch; openStream?: (url: string) => EventSource; now?: () => Date }): ConsoleClient` — `ledger` over HTTP with `openapi-fetch`, every pending area from `createUnavailable`; `status` is an empty object until Task 9 gives it its one method.
  - `createFixtureClient(): ConsoleClient` in `fixtures/client.ts` — `now()` is `2026-11-25T14:02:30Z`; an empty ledger and unavailable areas until the screen tasks fill them.
  - `ClientProvider({ client, children })`, `useClient()`; one `QueryClient` with `retry: false` for `NotAvailableError` and `ProblemError`.
  - `type Loadable<T> = { status: 'loading' } | { status: 'ready'; data: T } | { status: 'unavailable'; area: Area } | { status: 'error'; message: string; retry(): void }`.
  - `usePending<T>(key: readonly unknown[], load: (c: ConsoleClient) => Promise<T>): Loadable<T>`.
  - `useEntry(id: string | undefined): Loadable<S['EntryDetail']>`; `useTree(containerId: string | undefined): Loadable<S['ProcessTree']>`; `useContainers(): Loadable<S['Container'][]>`; `useDensity(): Loadable<S['Density']>` (refetched every 30 seconds).
  - `useLedger(filters: Omit<EntryQuery, 'before' | 'limit'>): { rows: S['Entry'][]; status: 'loading' | 'ready' | 'error'; message?: string; retry(): void; hasOlder: boolean; loadOlder(): void; live: LiveStatus; held: boolean; waiting: number; hold(): void; resume(): void }`.

Rules of the stream (`http/stream.ts`): it opens `/api/v1/stream`; an `entry` event is parsed and handed to `onEntry`, and a line that does not parse is skipped; `open` calls `onOpen` and reports `live`; an error reports `reconnecting`, and when the source has closed it is reopened after 1 second, doubling to 15 at most; a `reset` event closes the source, calls `onReset` and reopens after 1 second; `perMinute` is the number of entries received in the trailing 60 seconds, reported at most once a second.

Rules of the ledger (`useLedger`): subscribe first, then list, and show each `id` once; pages hold 100 entries and `loadOlder` follows `next`. Without filters a live entry is prepended to a fresh buffer; when the buffer passes 1,000 entries it is emptied and the pages are read again from the top. With any filter set a live entry is not inserted: the first page is refetched, at most once a second. On `onReset`, and on every `onOpen` after the first, everything is read again from the top. While held, live entries are only counted in `waiting`; `resume` reads again from the top.

- [ ] **Step 1: Write the failing tests** (a fake `fetch`, a fake `EventSource`, fake timers).
  - `ledger.test.ts`: `entries({ kind: ['exec', 'exit'], minSeverity: 'medium', limit: 50 })` requests `/api/v1/entries?kind=exec&kind=exit&min_severity=medium&limit=50`; a 400 `application/problem+json` rejects with `ProblemError` carrying its `title`; a failed request rejects with an `Error`; `containers()` unwraps `containers`; `createUnavailable('policies')` rejects any call with `NotAvailableError` whose `area` is `policies`.
  - `stream.test.ts`: `an entry event reaches onEntry`; `a broken data line is skipped`; `reset reloads and reconnects` (after `reset`: `onReset` called, the source closed, a new one opened one second later); `perMinute counts the trailing minute` (3 entries, then 61 seconds → 0).
  - `useLedger.test.tsx`: `an entry from both paths appears once`; `filters refetch at most once a second` (5 live entries in 300ms with `kind` set → one more list request, no row inserted directly); `hold counts without showing`; `the fresh buffer resets at 1,000`; `reopening reads again from the top`; `a failed list is an error with retry`.
  - `loadable.test.tsx`: `usePending` gives `unavailable` for `NotAvailableError` and asks once; gives `error` with a working `retry` for any other failure; `useEntry` goes `loading` → `ready`; a 404 gives the message "This entry is no longer in the ledger."
- [ ] **Step 2: Run them.** `pnpm test` → FAIL.
- [ ] **Step 3: Implement.** Hooks are thin wrappers over TanStack Query; none holds a rule about entries beyond identity by `id`.
- [ ] **Step 4: Run them.** `pnpm lint && pnpm typecheck && pnpm test` → PASS.
- [ ] **Step 5: Commit** — "Add the console client, the live stream and the data hooks".
