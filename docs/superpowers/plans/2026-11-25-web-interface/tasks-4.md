# Web interface: Tasks 13–16

Constraints, decisions and the file map are in [README.md](README.md); shared tables in [reference.md](reference.md). `File:12-20` names lines of a mockup.

These four tasks build the screens whose backend comes in later plans. Each follows the same cycle, so it is stated once:

- The area's methods and view models go in its file under `web/src/api/pending/` (created in Task 8). A view model carries words as the mockup prints them, times as ISO strings, tones instead of colours.
- The fixture in `web/src/fixtures/<area>.ts` is the mockup's sample data, transcribed: the `renderVals()` values without their colour fields, and the inline copy of the screen.
- The page reads through `usePending`. `unavailable` renders `NotAvailable` for its area, which is what the production build shows; `loading` and `error` render `StatePanel`.
- The route element of Task 9 is replaced by the page; `fixtures/client.ts` gets the area; `screens.ts` gets the rows.
- Static copy that is the same for every case, policy or host (legends, notes under a list) lives in the page, word for word from the mockup.
- Step 4 of each task runs `pnpm lint && pnpm typecheck && pnpm test && pnpm visual`; it passes when every check is green and each new screen is within the limit and equal in text in both themes.

### Task 13: Decisions and one case

**Files:**
- Create: `web/src/features/decisions/{DecisionsPage,WaitingCase,SealedTable,CasePage,CaseSummary,CaseRoute,CaseEvidence,CaseSeal}.tsx`, `web/src/fixtures/desk-cases.ts`, tests `decisions/decisions.test.tsx`, `decisions/case.test.tsx`
- Modify: `web/src/api/pending/desk.ts`, `web/src/fixtures/desk.ts`, `web/src/app/routes.tsx`, `web/visual/screens.ts`

**Interfaces:**
- Consumes: `Seal`, `SeverityTag`, `Gauge`, `RouteStep`, `RefMark`, `RichText`, `Rail`, `CommandWell`, `Field`, `ButtonLink`, `Button`.
- Produces, added to `DeskApi`:
  - `list(): Promise<DecisionsView>`; `DecisionsView { summary: Sentence; waiting: WaitingCase[]; sealed: SealedCase[] }`; `WaitingCase { id: string; label: string; to: string; at: string; severity: string; title: string; command: string; action: string; confidence: number; uncertain: boolean }`; `SealedCase { id: string; verdict: 'approved' | 'rejected'; at: string; title: string; reason: string; action: string; by: string }`.
  - `case(id: string): Promise<CaseView>`; `CaseView { id; label; status; severity; openedAt; container; host; title; command: string; explanation: Sentence; explanationNote: string; confidence: { value: number; note: string }; graph: { label: string; to: string }; steps: CaseStep[]; backing: { text: string; tone: Tone }; evidence: EvidenceRow[]; evidenceNote: string; ask: { draft: string; answers: { question: string; answer: Sentence }[]; note: string }; seal: { note: string; reasonDraft: string; approveLabel: string; lineageTo: string } }`.
  - `CaseStep = { kind: string; question: string; note: string } & ({ answer: string } | { probability: number; low: number; high: number } | { target: string })` — a step with `target` is the proposed action.
  - `EvidenceRow { n: number; at: string; kind: string; text: string; pid: number; severity: string }`.
  - `seal(id: string, verdict: 'approved' | 'rejected', reason: string): Promise<void>`; `ask(id: string, question: string): Promise<{ question: string; answer: Sentence }>`.

Layout and behaviour:

- **Decisions** (`Decisions:25-81`): the summary (`:30`); a waiting case (`:35-54`) with its time as `clockSeconds`, an owed `Seal` of 48px, "route confidence {value}" with two decimals and ", uncertain" when it is, and the primary "Read the case"; the sealed table (`:63-78`) on the grid `36px 60px 120px minmax(0, 1fr) 220px 110px` with 30px seals at glyph 16 and the time as `dayMinute`; the legend (`:80`). With nothing waiting, a panel with 48px padding holds the `display` sentence "Nothing is waiting for your seal"; with nothing sealed, "No case was sealed in the last 7 days."
- **One case** (`DecisionDetail:25-158`): the header with the crumb "Decisions" and the status tag (`:25-32`); the summary panel (`:34-53`) with the explanation under its label, the note (`:45`) and the `metric`-size confidence (`:48-52`); the route (`:55-104`) as `RouteStep`s, a probability step holding the 28px number and the `Gauge`; the evidence (`:107-126`, the section has `id="entries"`) on the grid `22px 116px 16px 56px minmax(0, 1fr) 60px`; the question field (`:127-138`); the seal panel with corner ticks (`:141-158`).
- A reference mark in the explanation is a link to `#entries` named "Entry {n}".
- "Approve and isolate" and "Reject" are buttons in the boxes of `:154-155`. With an empty reason they move focus to the reason and show, as `role="alert"`, "Give a reason: it is kept in the audit log."; otherwise they call `seal` and go to `/audit`. "Ask" calls `ask` with a non-empty question and adds the answer above the note (`:133-136` shows one). Nothing else on the page acts.

- [ ] **Step 1: Write the failing tests.**
  - `decisions.test.tsx`: the summary reads as `Decisions:30`; two waiting cases show "0.94" and "0.52, uncertain"; six sealed rows hold three seals named "Approved" and three named "Rejected", and "24 Nov 22:18Z"; both empty lists show their sentence; `unavailable` shows "No cases yet".
  - `case.test.tsx`: the title "Case 0142" and the tag "Waiting for your seal"; the gauge named "0.94 on a scale from 0 to 1. Below 0.15 is no, above 0.85 is yes, between them is uncertain."; five evidence rows numbered 1 to 5; five reference links to `#entries`; "4 of 4 claims are backed by an entry"; approving with an empty reason shows the alert and does not call `seal`; with the draft reason it calls `seal('0142', 'approved', …)` and navigates to `/audit`; rejecting passes `'rejected'`; "Ask" appends the returned answer.
- [ ] **Step 2: Run them.** `pnpm test` → FAIL.
- [ ] **Step 3: Implement** from the mockup lines above.
- [ ] **Step 4: Add to `screens.ts`** `{ mockup: 'Decisions.dc.html', path: '/decisions' }`, `{ mockup: 'DecisionDetail.dc.html', path: '/decisions/0142' }`, then run the four checks → PASS.
- [ ] **Step 5: Commit** — "Add the Decisions screens on the pending desk interface".

### Task 14: Decision graphs

**Files:**
- Create: `web/src/features/graphs/{GraphsPage,GraphTabs,GraphSteps,QuestionPanel,AnswersPanel}.tsx`, `web/src/fixtures/graphs.ts`, test `graphs/graphs.test.tsx`
- Modify: `web/src/api/pending/graphs.ts`, `web/src/fixtures/client.ts`, `web/src/app/routes.tsx`, `web/visual/screens.ts`

**Interfaces:**
- Consumes: `RouteStep`, `ShareBar`, `Field`, `TextInput`, `Select`, `TextArea`, `Panel`.
- Produces: `GraphsApi.view(): Promise<GraphsView>`; `GraphsView { graphs: { name: string; note: string; selected: boolean }[]; intro: string; steps: GraphStep[]; question: QuestionView; answers: AnswersView }`; `GraphStep { kind: string; question: string; rule: string; onward: string; exits: { when: string; then: string }[]; selected: boolean; action: boolean }`; `QuestionView { title: string; judgeNote: string; proposition: string; judges: string[]; judge: string; low: string; high: string; between: string }`; `AnswersView { title: string; reached: string; barLabel: string; parts: { label: string; value: number; tone: 'muted' | 'warning' | 'live' }[]; note: string }`.

Layout and behaviour (`Graphs:25-101`): the header button "Replay 200 recorded events" uses `useNotYet`; the tabs (`:31-38`), the selected one on `surface-raised` with a 2px inset `live` line at its foot; the intro (`:40`); the steps (`:42-56`) from `Graphs:125-129`, the selected one on `surface` inside a 1px `live` ring, the action step with a square `ink` mark and no line; the question panel with corner ticks (`:59-86`), whose fields show the values and are read-only (editing a graph is requirement J-9); the answers panel (`:88-100`) with the `ShareBar` named by `barLabel` and the muted part in `border-strong`.

- [ ] **Step 1: Write the failing tests.**
  - `graphs.test.tsx`: three tabs, "exec-in-container" marked selected with `aria-current`; five steps in order, the second selected, the fifth an action with the exits "approved" and "rejected"; the bar is an image named "41 no, 6 uncertain, 11 yes"; the proposition field is read-only and holds `Graphs:66`; the replay button announces "Not available yet"; `unavailable` shows "No decision graphs yet".
- [ ] **Step 2: Run them.** `pnpm test` → FAIL.
- [ ] **Step 3: Implement** from the mockup lines above.
- [ ] **Step 4: Add to `screens.ts`** `{ mockup: 'Graphs.dc.html', path: '/graphs' }`, then run the four checks → PASS.
- [ ] **Step 5: Commit** — "Add the Decision graphs screen on the pending graphs interface".

### Task 15: Policies, one policy, the sealed switch

**Files:**
- Create: `web/src/domain/yaml.ts`, `web/src/domain/yaml.test.ts`, `web/src/features/policies/{PoliciesPage,PolicyTable,PolicyPage,PolicyText,PolicyProof,EnforcePage}.tsx`, tests `policies/policies.test.tsx`, `policies/enforce.test.tsx`
- Modify: `web/src/api/pending/policies.ts`, `web/src/fixtures/policies.ts`, `web/src/app/routes.tsx`, `web/visual/screens.ts`

**Interfaces:**
- Consumes: `PolicyBlock`, `Tag`, `StepMark`, `Notice`, `Field`, `Button`, `ButtonLink`, `Shell` with `variant="dialog"`.
- Produces:
  - `yamlSegments(text: string): { text: string; muted: boolean }[][]` — one array per line. Muted: a comment, from an unquoted `#` to the end of the line together with the spaces before it; a key with its colon, where a key is a name at the start of a line after spaces and an optional `- `, or after `{ ` or `, ` inside braces. Everything else is not muted. Joining the segments gives the line back exactly.
  - Added to `PoliciesApi`: `list(): Promise<PoliciesView>`; `PoliciesView { summary: Sentence; rows: PolicyRow[] }`; `Standing = 'enforcing' | 'watching' | 'partly attached' | 'not loaded' | 'unproven'`; `PolicyRow { name: string; standing: Standing; what: string; hooks: string; hookNote: string; hookTone: Tone; did: string; memory: string; next: { label: string; to: string } }`.
  - `policy(name: string): Promise<PolicyView>`; `PolicyView { name: string; standing: Standing; description: string; meta: string; text: string; proof: { step: string; note: string; done: boolean }[]; memory: string; hooks: { name: string; covers: string; tone: Tone }[]; would: { title: string; rows: { at: string; command: string }[]; warning?: string } }`.
  - `enforcePreview(name: string): Promise<EnforceView>`; `EnforceView { name: string; effect: string; warning?: { title: string; rows: { command: string; seen: string }[]; advice: string }; facts: { label: string; value: string }[]; sealedAs: string }`.
  - `switchToEnforce(name: string, reason: string): Promise<void>`.

Layout and behaviour:

- **Policies** (`Policies:25-75`): the primary "Load a policy" uses `useNotYet`; the summary (`:31`); the table (`:33-63`) on the grid `44px minmax(0, 1fr) 150px 190px 90px 190px` with a 40px `PolicyBlock` in the `faces` drawing (`partly attached` draws as `partial`); the standing tag is `success` filled for enforcing, `live` for watching, `warning` for partly attached and unproven, `danger` for not loaded, and prints the standing word, "unproven" included; the legend (`:65-69`); the inline notice (`:71-75`).
- **One policy** (`PolicyDetail:25-113`): the header with a 40px outline block, the crumb, the name in mono at 22/30, the standing tag and, while watching, the primary "Switch to enforce" to `/policies/{name}/enforce`; the description (`:35`); the text (`:44-72`) as a `<pre>` whose lines come from `yamlSegments`, with "Edit a copy" on `useNotYet`; the proof (`:76-87`), the hooks (`:89-101`) and the "would have" panel (`:103-112`) with its times as `dayMinute` without the zone. The fixture's `text` is exactly the text of the mockup's `<pre>`.
- **The sealed switch** (`ConfirmEnforce:23-74`): a `role="dialog"` labelled by its title, inside the dialog shell. "Seal and enforce" requires a reason and the policy's name typed exactly; otherwise it moves focus to the first field that fails and shows, as `role="alert"`, "Give a reason: it is kept in the audit log." or "Type {name} exactly to confirm."; when both hold it calls `switchToEnforce` and goes to `/audit`. "Keep watching" and Escape go back to `/policies/{name}`. Nothing switches a policy without that click: this is hard rule 3 of `AGENTS.md`.

- [ ] **Step 1: Write the failing tests.**
  - `yaml.test.ts`: `  - name: policy-mode` → `"  - "`, muted `"name:"`, `" policy-mode"`; `    - { index: 0, type: file }` mutes `index:` and `type:` only; `  # 4 more hooks: mmap` is muted whole; `value: "1"` keeps `"1"` unmuted; a `#` inside quotes starts no comment; every line of the fixture text joins back to itself.
  - `policies.test.tsx`: six rows in the mockup's order with the tags "enforcing", "watching", "watching", "partly attached", "not loaded", "unproven"; the summary reads as `Policies:31`; the policy page shows "shadow-write-guard", six proof steps of which five are done, five hooks, three "would have" rows starting "22 Nov 09:14"; "Switch to enforce" links to the enforce route; `unavailable` shows "No policies to show yet" on all three routes.
  - `enforce.test.tsx`: with both fields empty the click shows the reason alert and calls nothing; with a reason and the name `shadow-write-guar` it shows "Type shadow-write-guard exactly to confirm." and calls nothing; with both right it calls `switchToEnforce('shadow-write-guard', reason)` once and navigates to `/audit`; Escape navigates to the policy.
- [ ] **Step 2: Run them.** `pnpm test` → FAIL.
- [ ] **Step 3: Implement** from the mockup lines above.
- [ ] **Step 4: Add to `screens.ts`** `{ mockup: 'Policies.dc.html', path: '/policies' }`, `{ mockup: 'PolicyDetail.dc.html', path: '/policies/shadow-write-guard' }`, `{ mockup: 'ConfirmEnforce.dc.html', path: '/policies/shadow-write-guard/enforce' }`, then run the four checks → PASS.
- [ ] **Step 5: Commit** — "Add the Policies screens and the sealed switch on the pending policies interface".

### Task 16: Health, audit log, settings

**Files:**
- Create: `web/src/features/health/HealthPage.tsx`, `web/src/features/audit/AuditPage.tsx`, `web/src/features/settings/{SettingsPage,Links,Judgment,Access}.tsx`, `web/src/fixtures/{audit,settings}.ts`, tests `health/health.test.tsx`, `audit/audit.test.tsx`, `settings/settings.test.tsx`, `web/visual/screens.test.ts`, `web/visual/quality.spec.ts`
- Modify: `web/src/api/pending/{health,audit,settings}.ts`, `web/src/fixtures/health.ts`, `web/src/fixtures/client.ts`, `web/src/app/routes.tsx`, `web/visual/screens.ts`

**Interfaces:**
- Consumes: `Rail`, `Mark`, `StatusWord`, `DefinitionList`, `Notice`, `Seal`, `Meter`, `Field`, `TextInput`, `Select`, `Checkbox`.
- Produces:
  - Added to `HealthApi`: `report(): Promise<HealthView>`; `HealthView { summary: Sentence; stages: { stage: string; what: string; load: string; lost: string; tone: Tone }[]; kernel: { line: string; probes: { name: string; note: string; state: string; tone: Tone }[] }; agent: { rows: { label: string; value: string; mono: boolean }[]; notice: { title: string; text: string } } }`.
  - `AuditApi.entries(): Promise<{ rows: AuditRow[] }>`; `AuditRow { at: string; verdict: 'approved' | 'rejected' | 'machine'; what: string; target: string; reason: string; by: string }`.
  - `SettingsApi.read(): Promise<SettingsView>`; `SettingsView { links: { name: string; role: string; address: string; state: string; tone: Tone | 'muted' }[]; linksNote: string; judgment: { low: string; high: string; cut: string; note: string; budgetPercent: number; whenOut: string[]; whenOutNote: string }; access: { rows: { label: string; value: string; mono?: boolean }[]; redact: { checked: boolean; label: string; note: string } } }`.

Layout and behaviour:

- **Health** (`Health:25-78`): the summary (`:30`); the stages (`:32-47`) on the grid `28px 220px minmax(0, 1fr) 150px 110px`, each with a strong `Rail` holding a 12px diamond in the stage's tone and the lost count in that tone; the kernel panel (`:50-60`); the agent panel (`:62-77`) with a 170px `DefinitionList` and its notice.
- **Audit log** (`AuditLog:25-57`): "Export as JSON lines" uses `useNotYet`; the sentence (`:31`); the table (`:33-55`) on the grid `128px 40px minmax(0, 1.2fr) minmax(0, 1fr) 110px`, rows in the order given, the time as `daySecond`, 30px seals at glyph 15 (a `machine` seal for what Ometsuke did by itself); the legend (`:57`). With no rows: "Nothing has been sealed or changed yet."
- **Settings** (`Settings:25-84`): the links (`:30-40`) on the grid `180px minmax(0, 1fr) 150px` with a `StatusWord` per row; the judgment panel (`:43-67`) with the three values, the budget `Meter` named "{n} percent of the daily budget used" and "{n}% used"; the access panel (`:69-83`). Every control shows its value and is read-only: text fields are `readOnly`, and the select and the checkbox keep their value and call `useNotYet` when changed.
- `screens.test.ts`: the `mockup` values of `screens` are exactly the `.dc.html` files on disk, each once.
- `quality.spec.ts` (project `identity`), for every row of `screens` in both themes: `@axe-core/playwright` reports no violation of impact serious or critical; at a 1024×768 viewport `document.documentElement.scrollWidth` does not exceed `clientWidth`. If axe reports a contrast violation for a colour the mockups prescribe, stop and report; do not change the colour.

- [ ] **Step 1: Write the failing tests.**
  - `health.test.tsx`: five stages in order, the first with "3 at 13:41" and the tone `warning`; six probes with the states "available", "available", "missing", "off", "available", "available"; the agent's seven rows; the notice title of `Health:74`; `unavailable` shows "No health readings yet".
  - `audit.test.tsx`: nine rows in the mockup's order (the fifth is "24 Nov 16:05:10Z", after "24 Nov 16:02:47Z": the page does not sort); seals named "Done by Ometsuke", "Approved", "Rejected"; the export button announces "Not available yet"; the empty sentence; `unavailable` shows "Nothing has been sealed yet".
  - `settings.test.tsx`: five links, the fourth "not in use" in the muted tone; the fields hold "0.15", "0.85", "0.90" and are read-only; the meter is named "12 percent of the daily budget used"; changing the checkbox leaves it checked and announces "Not available yet"; `unavailable` shows "Nothing to set yet".
  - `pnpm test` includes `screens.test.ts`; `pnpm visual` includes `quality.spec.ts` for all 15 rows.
- [ ] **Step 2: Run them.** `pnpm test` → FAIL.
- [ ] **Step 3: Implement** from the mockup lines above.
- [ ] **Step 4: Add to `screens.ts`** `{ mockup: 'Health.dc.html', path: '/health' }`, `{ mockup: 'AuditLog.dc.html', path: '/audit' }`, `{ mockup: 'Settings.dc.html', path: '/settings' }`, then run the four checks → PASS.
- [ ] **Step 5: Commit** — "Add the Health, Audit log and Settings screens on their pending interfaces".
