# Web interface: Tasks 9–12

Constraints, decisions and the file map are in [README.md](README.md); shared tables in [reference.md](reference.md). `File:12-20` names lines of a mockup. Every screen task ends by adding its row to `web/visual/screens.ts` and passing `pnpm visual` for it in both themes.

### Task 9: The shell: top bar, sidebar, routes, themes

**Files:**
- Create: `web/src/app/App.tsx`, `web/src/app/routes.tsx`, `web/src/app/shell/{Shell,Topbar,Sidebar,OperatorMenu}.tsx`, `web/src/app/shell/nav.ts`, `web/src/app/theme/ThemeProvider.tsx`, `web/src/components/Menu.tsx`, `web/src/api/http/status.ts`, `web/src/fixtures/status.ts`, `web/src/fixtures/boards.tsx`, tests `shell/shell.test.tsx`, `theme/theme.test.tsx`, `routes.test.tsx`, `http/status.test.ts`
- Modify: `web/src/app/main.tsx`, `web/src/api/pending/status.ts`, `web/src/api/http/client.ts`, `web/src/fixtures/client.ts`, `web/visual/screens.ts`

**Interfaces:**
- Consumes: Tasks 4–8.
- Produces:
  - `StatusApi { instruments(signal?: AbortSignal): Promise<Instruments> }`; `Instruments { host?: string; tetragon?: { text: string; tone: Tone }; lost?: { text: string; tone: Tone }; enforcing?: string; budget?: string; waiting?: number }`. Over HTTP only `host` is set: the `node` of the newest entry (`ledger.entries({ limit: 1 })`), absent when the ledger is empty. The fixture answers `lab-vm-01`, `1.8.0 connected` (success), `0` (success), `1 of 5 policies`, `12% of today's cap`, and `waiting: 2`.
  - `Shell({ variant?: 'page' | 'dialog', children })`: `Main:17-23`. `page` is the dot-grid `<main id="page" tabIndex={-1}>` with 24px padding and 16px gaps; `dialog` is `ConfirmEnforce:23` (padding `48px 24px`, `surface-sunken`, no grid, centred).
  - `routes.tsx`: every route of reference section 1 for the six pending areas renders `NotAvailable` with the page's seal and title (Tasks 13–16 replace them); any other address renders the title "Not found", the sentence "There is no page at this address." and the link "Open the ledger". Tasks 10–12 add `/`, `/events`, `/tree` and `/first-run`. Every route sets the document title of reference section 1.
  - `ThemeProvider`, `useTheme(): { choice: 'system' | 'dark' | 'light'; resolved: 'dark' | 'light'; setChoice(c): void }`: the choice is kept in `localStorage` under `ometsuke.theme`; `data-theme` on `<html>` holds the resolved theme and follows the system while the choice is `system`.
  - `Menu` on `radix-ui`: `surface-raised`, a 1px `border-strong` outline, `shadow-overlay`, square corners, items 32px high with 12px side padding in the `body` style, `accent-soft` on hover and focus, a 7px `live` square before the chosen item. No mockup draws a menu; this is its design. The Operator menu holds one group, "Theme", with "Follow the system", "Dark" and "Light".
  - `main.tsx` picks the client: when `import.meta.env.MODE === 'fixtures'` it imports `fixtures/client` and `fixtures/boards` dynamically; otherwise `createHttpClient()`. The comparison must be written against `import.meta.env.MODE` directly so the production build drops both imports.

- [ ] **Step 1: Write the failing tests.**
  - `shell.test.tsx`: with the fixture instruments the top bar reads "lab-vm-01", "1.8.0 connected", "0", "1 of 5 policies" and "12% of today's cap", and its five links go to `/`, `/health`, `/health`, `/policies`, `/settings`; with only `host` the other four read "not available"; with none, Host reads "not available" too. The sidebar lists Watch (Overview, Events, Process tree), Judge (Decisions, Decision graphs), Enforce (Policies), Record (Audit log), System (Health, Settings) in that order; at `/decisions/0142` "Decisions" has `aria-current="page"`, and at `/policies/x/enforce` "Policies" has; the badge "2" shows for `waiting: 2` and is absent when `waiting` is absent or 0. The first Tab stop is the link "Skip to the page", which moves focus to `main`.
  - `theme.test.tsx`: no stored choice and a light system → `data-theme="light"`; choosing "Dark" in the Operator menu stores `dark` and sets the attribute; a system change while on `system` is followed; a `localStorage` that throws still switches the theme. The menu opens with Enter, moves with the arrow keys, and Escape closes it and returns focus to "Operator".
  - `routes.test.tsx`: `/policies` shows the title "Policies" and the heading "No policies to show yet", and the document title is "Policies · Ometsuke"; each pending route of reference section 1, sub-routes included, shows its area's heading; `/nowhere` shows "There is no page at this address."
  - `status.test.ts`: `host` is the newest entry's `node`; an empty ledger gives no `host`.
- [ ] **Step 2: Run them.** `pnpm test` → FAIL.
- [ ] **Step 3: Implement.** The top bar is `Topbar:16-45` (the mark from `@brand/ometsuke-mark.svg` at 28px, the generated `Wordmark`, five instrument blocks as `Topbar:21-24`, the Operator button); an instrument without a value keeps its link. The sidebar is `Sidebar:16-33` with the groups of `Sidebar:46-66`; the active item has the `surface-raised` ground, the 2px inset `live` mark and weight 600. `boards.tsx` registers `/__board/topbar` (the top bar alone) and `/__board/sidebar` (the sidebar alone, Overview active).
- [ ] **Step 4: Add the two rows** `{ mockup: 'Topbar.dc.html', path: '/__board/topbar' }` and `{ mockup: 'Sidebar.dc.html', path: '/__board/sidebar' }` to `screens.ts`.
  Run: `pnpm lint && pnpm typecheck && pnpm test && pnpm visual`
  Expected: PASS, four comparisons (two boards, two themes) passing the identity gate (Decision 8).
- [ ] **Step 5: Commit** — "Add the console shell, its routes and the two themes".

### Task 10: Events: the ledger and the selected entry

**Files:**
- Create: `web/src/features/events/{EventsPage,Filters,Ledger,LedgerRow,SelectedEntry}.tsx`, `web/src/features/events/detailRows.ts`, `web/src/domain/density.ts`, `web/src/domain/density.test.ts`, `web/src/fixtures/{ledger,ledger-events,density,desk,agent}.ts`, tests `events/ledger.test.tsx`, `events/selected.test.tsx`, `events/filters.test.tsx`
- Modify: `web/src/api/pending/{desk,agent}.ts`, `web/src/app/routes.tsx`, `web/src/fixtures/client.ts`, `web/visual/screens.ts`

**Interfaces:**
- Consumes: `useLedger`, `useEntry`, `useDensity`, `useContainers`, `usePending`; the words of reference section 4.
- Produces:
  - Route `/events` with the search parameters `entry`, `kind`, `policy`, `severity` (`medium` or `critical`) and `container`; they are the filters' only state.
  - `DeskApi.forEntry(entryId: string): Promise<EntryInsight>`; `EntryInsight { title?: string; explanation?: Sentence; askTo?: string; caseTo?: string }`.
  - `AgentApi.filter(): Promise<string>` — the expression Tetragon is filtering with.
  - `windowWords(d: S['Density'], now: Date): string` in `domain/density.ts` — "In the last {n} minutes" when `now` is within 60 seconds of `until`, else "In the {n} minutes before {clockMinutes(until)} UTC"; `n` is the window's length.
  - Fixtures. `fixtures/ledger.ts` is the fixture `LedgerApi`; it answers `entries` from `ledger-events.ts` (Task 11 and Task 12 add the container query and the six-entry query, because the three mockups show three different invented ledgers). `ledger-events.ts` holds the 16 entries of `Events:142-157` as contract `Entry` values in that order: `binary` is the text before the first space and `args` the rest, the container is `9c41d07be2a1f3c5d8e0b7a6c4f2e1d`, and the three gap sentences map back to `parent-missing`, `truncated`, `from-procfs`. The first one, in `entry(id)`, also carries what `Events:100-110` shows: an exec ID ending `NTI3MTQ=`, uid 1000, hook `tcp_connect`, `args: ['203.0.113.7:4444, tcp']`, policy `tmp-binary-connect`, action `sigkill`, `in_init_tree: true`, a lineage starting with `/bin/sh` pid 52707, the container `checkout-api` with image `registry.example/checkout-api:2.4.1`. `containers()` answers `checkout-api` and `billing-worker`. `density.ts` answers the window `13:47:30Z` to `14:02:30Z` with `total: 6180` (Task 12 fills its buckets). The fixture stream reports `{ state: 'live', perMinute: 412 }` and never emits. `desk.forEntry` answers the title "An outbound connection from a binary in /tmp", the paragraph of `Events:114` and both links to `/decisions/0142`; `agent.filter()` answers the expression of `Events:37`.

Layout and behaviour:

- **Header** (`Events:25-30`): a mono `LiveMark` reading "live, {perMinute} a minute"; "connecting" before the first open; "reconnecting" in `warning`; "held, {waiting} waiting" while held. The button reads "Hold the stream" with `PauseIcon`, then "Resume the stream" with `ResumeIcon`.
- **Filters** (`Events:32-52`): the options of reference section 4. The first field shows `agent.filter()`; while that area is unavailable it is disabled with the placeholder of reference section 5.
- **Ledger** (`Events:55-88`): header row `:58-66`, rows `:68-80` on the grid `116px 16px 86px 62px minmax(0, 1fr) 60px 20px`. The selected row has the `surface-raised` ground and a 2px inset `live` mark; a hovered row the `accent-soft` ground. The rows scroll inside a viewport of `max-height: max(512px, calc(100vh - 305px))` and are virtualised at a fixed 32px with TanStack Virtual over TanStack Table's row model; reaching the end calls `loadOlder`. It is a `grid` with `aria-rowcount`; rows carry `aria-selected` and one tab stop; Up, Down, Home and End move the selection. Selecting writes `entry` to the address with `replace`; with no `entry` in the address the newest row is selected once. The footer (`:84-87`) reads "{shown} of {total} entries ", then `windowWords` with a small first letter, then a full stop ("16 of 6,180 entries in the last 15 minutes."), from `useDensity`; until that is ready, "{shown} entries."
- **Selected entry** (`Events:90-125`): the head tag and "{clock}, {kind} on {hook}" (the kind alone without a hook); the title from `forEntry`, else `headline`; when the entry has gaps, a line with `IncompleteMark` and `gapWords` in `warning` under the head; the command in a `CommandWell` with copy; the rows PID, Exec ID (short, a text-styled button that copies the full ID), Parent ("{binary}, pid {pid}" of the first of `lineage`, else "unknown"), User ("uid {uid}"), Container, Image (left out when empty), Lineage, the hook arguments, Policy (a mono link to `/policies/{name}`) and "What the kernel did" — the last three only when the entry has them. The explanation block (`:112-116`) appears only when `forEntry` gives an explanation. The notice (`:117-120`) is always shown, with the mockup's words. "See its lineage" goes to `/tree/{container}?process={exec id}` and is left out for a process outside a container; "Read the case" is left out without `caseTo`.
- **States:** the ledger and the aside each draw loading, error with "Try again", and empty ("No entries yet. They appear here as the kernel reports them.").

- [ ] **Step 1: Write the failing tests.**
  - `ledger.test.tsx`: the 16 fixture rows render with `14:02:11.482Z` first; row 6 holds an image named "Parent not found in the process cache"; the footer reads "16 of 6,180 entries in the last 15 minutes.", and "… in the 15 minutes before 14:02 UTC." with the clock an hour later; a click and ArrowDown each move `aria-selected` and the `entry` parameter; 5,000 rows put fewer than 100 row elements in the document; `unknown kind renders` (kind `quantum`, severity `urgent`, gap `novel` appear as those words); loading is busy, an error shows "Try again", an empty ledger shows its sentence.
  - `selected.test.tsx`: the fixture entry shows "14:02:11.482Z, kprobe on tcp_connect", "…NTI3MTQ=", "/bin/sh, pid 52707", "uid 1000", "checkout-api" with `9c41d07be2a1`, "Descends from the container's first process", "Destination" with "203.0.113.7:4444, tcp", "Killed the process", and the label "In plain words, from the language model". With `desk` unavailable: the title is "A kprobe event on tcp_connect" and neither that label nor "Read the case" is present. `shows hostile text as text`: arguments `"><img src=x onerror=alert(1)>` followed by a newline and `second line` appear as text in the row and the well, and the document holds no `img` from them. An entry with gaps `truncated` and `parent-missing` reads "Arguments were truncated; Parent not found in the process cache".
  - `density.test.ts`: `windowWords` gives "In the last 15 minutes" at `14:02:30Z` and at `14:01:45Z`, and "In the 15 minutes before 14:02 UTC" an hour later and an hour earlier.
  - `filters.test.tsx`: choosing "exec" writes `kind=exec` and asks `entries` with `kind: ['exec']`; "Critical only" asks with `minSeverity: 'critical'`; the first field holds the fixture expression, and is disabled with its placeholder when `agent` is unavailable; "Hold the stream" turns the marker to "held, 0 waiting".
- [ ] **Step 2: Run them.** `pnpm test` → FAIL.
- [ ] **Step 3: Implement** from the mockup lines above; `detailRows.ts` builds the aside's rows from an `EntryDetail` and an optional `EntryInsight`.
- [ ] **Step 4: Add the row** `{ mockup: 'Events.dc.html', path: '/events?entry=<the fixture's first id>' }`.
  Run: `pnpm lint && pnpm typecheck && pnpm test && pnpm visual`
  Expected: PASS; Events is passing the identity gate (Decision 8) in both themes.
- [ ] **Step 5: Commit** — "Add the Events screen on the live ledger".

### Task 11: Process tree

**Files:**
- Create: `web/src/domain/tree.ts`, `web/src/domain/tree.test.ts`, `web/src/api/hooks/useContainerEntries.ts`, `web/src/features/tree/{TreePage,TreeRows,SelectedProcess}.tsx`, `web/src/fixtures/ledger-tree.ts`, tests `tree/tree.test.tsx`
- Modify: `web/src/api/pending/desk.ts`, `web/src/fixtures/{ledger,desk}.ts`, `web/src/app/routes.tsx`, `web/visual/screens.ts`

**Interfaces:**
- Consumes: `useTree`, `useContainers`, `LedgerApi.entries`, `severityRank`.
- Produces:
  - `type TreeRow = { kind: 'process'; depth: number; process: S['Process']; onPath: boolean } | { kind: 'runs'; depth: number; command: string; count: number; everySeconds: number; first: string }`.
  - `flatten(tree: S['ProcessTree'], selected?: string): TreeRow[]` — depth first in the API's order; `onPath` for the selected process and its ancestors. Three or more consecutive siblings with the same `binary` and `args`, no children, all exited and none on the path become one `runs` row; `everySeconds` is the median gap between their starts, rounded.
  - `marks(entries: S['Entry'][]): Map<string, { severity: string; gaps: string[]; entries: S['Entry'][] }>` keyed by exec ID: the highest severity by `severityRank`, the union of gaps, the entries oldest first.
  - `useContainerEntries(containerId: string | undefined): { entries: S['Entry'][]; truncated: boolean; status: 'loading' | 'ready' | 'error' }` — pages of 500 from `entries({ container })` until `next` is null or 2,000 entries are read.
  - `DeskApi.forProcess(execId: string): Promise<ProcessInsight>`; `ProcessInsight { caseLabel?: string; caseTo?: string; facts?: { label: string; value: string; tone?: Tone }[] }`.
  - Fixtures: `ledger-tree.ts` holds the forest of `ProcessTree:107-115` with children in the mockup's order (the interface never re-sorts): the root pid 1, 31 exited runs of `/usr/bin/node /app/healthcheck.js` started every 30 seconds from `13:47:00Z`, and the seven named processes; process 52714 exited at `14:02:11.482Z` with `SIGKILL`. Its entries for `entries({ container })` give pid 1 the gap `from-procfs`; 52699 and 52707 medium; 52706, 52710 and 52712 high; 52709 low; 52714 an exec at `.480Z` and a critical `kprobe` on `tcp_connect` at `.482Z` with `args: ['203.0.113.7:4444']`, policy `tmp-binary-connect`, action `sigkill`. `desk.forProcess` answers `caseLabel: 'case 0142'`, `caseTo: '/decisions/0142'` and the facts "Binary on disk" → "Written 0.36 s before it ran, by curl" and "In the image" → "No" in `danger`.

Layout and behaviour:

- **Header** (`ProcessTree:25-33`): an `InputWell` with `ContainerIcon`, a visually hidden label "Container" and a select whose options read "{name}, {short id}", or the short ID alone for an unnamed container. `/tree` goes to the first container; with none it shows "No container has run anything yet."
- **Sentence** (`:35`): "Everything that ran in {name} since {since}, by who started what." then, with a selection, " The lit path leads to the process in {caseLabel}." or " The lit path leads to the selected process." `since` is `clockMinutes` of the earliest start among processes not marked `from-procfs`; without one, "since {since}" is left out.
- **Rows** (`:38-52`): 36px high, left padding `16 + depth × 28` px; the elbow of `:42` (none at depth 0, 2px `live` on the path, 1px `border` otherwise); a 9px dot in `danger` for critical and high, `warning` for medium or a `from-procfs` gap, `border-strong` otherwise; the command in `ink`, or `ink-muted` for a process with no mark above low; a tag with the severity word for medium and above, or "not observed" in outlined `warning` for `from-procfs`; "pid {pid}"; the time as `clock(started)`, "before {since}" for `from-procfs`, "unknown" without a start. A `runs` row reads "{command} {count} runs, one every {n} s", has no pid, and its time is "{clockMinutes(first)} on". The selected row is drawn as in Events. It is a `treegrid` with `aria-level` and `aria-selected`; Up and Down move, Enter or a click selects and writes `process` to the address.
- **Footer** (`:53-55`): the mockup's sentence when a process is marked `from-procfs`; "This container has more processes than the tree holds; the oldest were left out." when `truncated`; "Only the latest 2,000 entries of this container were read; older marks may be missing." when the entries were cut.
- **Selected process** (`:58-84`): the head tag (the mark's severity) and "pid {pid}, lived {n} ms" (seconds with one decimal from 1 second, minutes from 60; "pid {pid}, still running" without an exit); the command well; the rows Started, Ended ("{clock}, {exit_signal}", left out while running), Started by ("{binary}, pid {pid}" of the parent row, else "unknown"), Depth ("{n} steps below the container's first process", "1 step below…", or "The container's first process"), then the facts of `forProcess`. "What it did" (`:72-79`) lists the process's entries oldest first: `exec`; `exit, {signal}`; "{hook} {args}"; and after an entry whose action is `sigkill` a line "killed by {policy}" in `danger`. "Read the case" is primary and left out without `caseTo`; "Its entries in the ledger" goes to `/events?container={id}`. Without a selection: "Select a process to see what it did."

- [ ] **Step 1: Write the failing tests.**
  - `tree.test.ts`: `flatten` keeps the API's order and gives the fixture's depths (0, 1, 1, 2, 2, 3, 3, 3, 3); selecting 52714 puts exactly 52699, 52707 and 52714 on the path below the root; the 31 runs collapse to one row with `count 31`, `everySeconds 30`; two equal siblings stay two rows; a run holding the selected process is not collapsed; `marks` gives 52714 critical with two entries oldest first and pid 1 the gap `from-procfs`.
  - `tree.test.tsx`: the fixture shows "31 runs, one every 30 s", "13:47 on", "before 13:47", the tag "not observed", four rows with `data-on-path` (the root, 52699, 52707 and 52714), "pid 52714, lived 2 ms", "14:02:11.482Z, SIGKILL", "3 steps below the container's first process", the three lines of "What it did" with "killed by tmp-binary-connect", and the sentence ending "the process in case 0142." With `desk` unavailable: no "Binary on disk", no "Read the case", and the sentence ends "the selected process." A `truncated` tree and a cut entry list each show their sentence. ArrowDown moves the selection; no selection shows its sentence; loading and error states are drawn.
- [ ] **Step 2: Run them.** `pnpm test` → FAIL.
- [ ] **Step 3: Implement** from the mockup lines above.
- [ ] **Step 4: Add the row** `{ mockup: 'ProcessTree.dc.html', path: '/tree/9c41d07be2a1f3c5d8e0b7a6c4f2e1d?process=<exec id of 52714>' }`.
  Run: `pnpm lint && pnpm typecheck && pnpm test && pnpm visual`
  Expected: PASS in both themes; the text differs only by the approved "3 steps" line, and the stale-approval check stays quiet.
- [ ] **Step 5: Commit** — "Add the Process tree screen".

### Task 12: Overview and first run

**Files:**
- Create: `web/src/features/overview/{OverviewPage,Watch,Desk,KernelPolicies,LatestEntries}.tsx`, `web/src/features/first-run/FirstRunPage.tsx`, `web/src/fixtures/{ledger-overview,policies,health}.ts`, tests `overview/overview.test.tsx`, `first-run/first-run.test.tsx`
- Modify: `web/src/domain/density.ts`, `web/src/domain/density.test.ts`, `web/src/api/pending/{desk,agent,policies,health}.ts`, `web/src/fixtures/{ledger,density,desk,agent}.ts`, `web/src/app/{App,routes}.tsx`, `web/visual/screens.ts`

**Interfaces:**
- Consumes: `useDensity`, `useLedger`, `useContainers`, `usePending`, `DensityStrip`, `RouteLine`, `PolicyBlock`, `windowWords` (Task 10).
- Produces:
  - `densityColumns(d: S['Density']): { perSquare: number; columns: { routine: number; medium: number; high: number }[] }` — `perSquare` is the smallest of 1, 2, 5, 10, 20, 50, 100, 200, 500 and so on for which the fullest bucket needs at most 9 squares; each class gets `ceil(count / perSquare)` squares, `routine` from `low`, `high` from `high + critical`.
  - `axisLabels(d): [string, string, string, string]` — `clockMinutes` of `from`, of the two thirds between, and of `until` followed by " UTC".
  - `DeskApi.overview(): Promise<{ clause: Sentence; cases: DeskCase[] }>`; `DeskCase { id: string; to: string; severity: string; at: string; container: string; title: string; command: string; hops: { text: string; value?: string; uncertain?: boolean; action?: boolean }[]; primary: boolean }`.
  - `PoliciesApi.overview(): Promise<{ clause: Sentence; rows: { name: string; to: string; mode: 'enforcing' | 'watching' | 'partial' | 'not loaded'; note: string }[] }>`; `HealthApi.overview(): Promise<{ clause: Sentence }>`; `AgentApi.connect(socket: string): Promise<void>`.
  - Fixtures: the density buckets follow `Main:159-165`: square heights as listed; each bucket's `low` is its routine squares × 50 − 17 (− 27 in bucket 0); bucket 26 has `medium: 50`; bucket 29 has `medium: 50, high: 100, critical: 50`; the total is 6,180. `ledger-overview.ts` holds the six entries of `Main:187-192` and is what `entries` answers for `limit: 6`. The clauses are `[' through 5 policies']`, `[{ tone: 'success', text: 'None were lost.' }]` and `[{ link: 'Two are waiting for your seal.', to: '/decisions' }]`; the two cases are `Main:60-104`, the five policy rows `Main:180-184`.

Overview (`Main`):

- **The watch** (`:31-51`): the sentence is `windowWords`, " the kernel reported ", the count in mono, " events" ("1 event"; "no events" for zero), the policies clause, ". ", the health clause, " ", the desk clause; a clause of an unavailable area adds nothing. The strip is `densityColumns`, each column stacked routine, medium, high from the bottom; the axis is `axisLabels`; the legend reads "Each column is {30 seconds}, each square about {perSquare} events." ("one event" when `perSquare` is 1; "1 minute" and "{n} minutes" for longer buckets).
- **On your desk** (`:54-105`) and **Policies in the kernel** (`:107-125`): from `desk.overview()` and `policies.overview()`; the first `primary` case has the corner ticks and the primary action. Unavailable: `NotAvailableInline` with the sentences of reference section 5; the links "All decisions" and "Manage" stay.
- **Latest entries** (`:128-149`): the six newest rows of `useLedger({})` on the grid `116px 16px 92px minmax(0, 1fr) 64px 130px 180px`, a `LiveMark` with the words of Task 10's header ("Live" when live), the container column of reference section 4, and the link "Open the ledger".
- The button "Last 15 minutes" (`:28`) uses `useNotYet`.

First run (`FirstRun:17-51`): its own header (the `Wordmark`, and "no agent connected" in mono `warning` after a 7px `warning` square); the image `@brand/ometsuke-icon.svg` with the mockup's alternative text; the form with the corner ticks, the field prefilled with `unix:///var/run/tetragon/tetragon.sock`, and "Connect" as a submit button in the box of `:37`. `agent.connect` failing with `NotAvailableError` shows, under the hint, a `role="alert"` line in `warning`: "Connecting to an agent is not available in this release. Start Ometsuke with a recording to replay." The shell goes to `/first-run` when its first `ledger.entries({ limit: 1 })` comes back empty; `/first-run` goes to `/` when the stream delivers an entry, and never because of what a list call returns.

- [ ] **Step 1: Write the failing tests.**
  - `density.test.ts`: the fixture gives `perSquare 50` and the heights of `Main:159`, bucket 29 as 5 routine, 1 medium, 3 high; the recording's counts (bucket 29 `low 7, critical 1`, buckets 21, 23, 26 `low 1`) give `perSquare 1` and 7 routine with 1 high; a bucket of 10 low gives `perSquare 2`; `axisLabels` gives `13:47`, `13:52`, `13:57`, `14:02 UTC`.
  - `overview.test.tsx`: with the fixtures the sentence is "In the last 15 minutes the kernel reported 6,180 events through 5 policies. None were lost. Two are waiting for your seal." and the legend "Each column is 30 seconds, each square about 50 events."; two cases and five policies render; the latest entries show six rows, "billing-worker" and "host". With the three areas unavailable and the recording's density at a later clock: "In the 15 minutes before 14:02 UTC the kernel reported 11 events." and both inline sentences. Density loading, failing and zero ("the kernel reported no events.") are drawn.
  - `first-run.test.tsx`: "Connect" with the agent unavailable shows the alert and keeps the field's value; an entry from the stream navigates to `/`; a shell whose ledger is empty navigates to `/first-run`; a non-empty ledger does not.
- [ ] **Step 2: Run them.** `pnpm test` → FAIL.
- [ ] **Step 3: Implement** from the mockup lines above.
- [ ] **Step 4: Add the rows** `{ mockup: 'Main.dc.html', path: '/' }` and `{ mockup: 'FirstRun.dc.html', path: '/first-run' }`.
  Run: `pnpm lint && pnpm typecheck && pnpm test && pnpm visual`
  Expected: PASS in both themes for both screens.
- [ ] **Step 5: Commit** — "Add the Overview and the first-run screen".
