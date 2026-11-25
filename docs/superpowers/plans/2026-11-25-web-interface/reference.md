# Web interface: reference

Shared by every task. Constraints and the task index are in [README.md](README.md). "Mockup" always means a file in `docs/design/mockups/`; `File:12-20` names its lines.

## 1. Screens

Canvas sizes are read from `canvas.json` by the identity check; they are repeated here for people.

| Screen | Mockup | Canvas | Route in the interface | Data in v0.0.2 |
|---|---|---|---|---|
| Overview | `Main` | 1440×1120 | `/` | density, 6 newest entries, containers; cases, policies and loss pending |
| Events | `Events` | 1440×1000 | `/events?entry=<id>&kind=&policy=&severity=&container=` | real |
| Process tree | `ProcessTree` | 1440×1000 | `/tree/<container id>?process=<exec id>` (`/tree` opens the first container) | real |
| First run | `FirstRun` | 1440×1000 | `/first-run` | real: shown while the ledger is empty |
| Decisions | `Decisions` | 1440×1000 | `/decisions` | pending, area `decisions` |
| Decision detail | `DecisionDetail` | 1440×1280 | `/decisions/<case id>` | pending, area `decisions` |
| Decision graphs | `Graphs` | 1440×1000 | `/graphs` | pending, area `graphs` |
| Policies | `Policies` | 1440×1000 | `/policies` | pending, area `policies` |
| Policy detail | `PolicyDetail` | 1440×1000 | `/policies/<name>` | pending, area `policies` |
| Confirm enforcement | `ConfirmEnforce` | 1440×1000 | `/policies/<name>/enforce` | pending, area `policies` |
| Health | `Health` | 1440×1000 | `/health` | pending, area `health` |
| Audit log | `AuditLog` | 1440×1000 | `/audit` | pending, area `audit` |
| Settings | `Settings` | 1440×1000 | `/settings` | pending, area `settings` |
| Top bar, sidebar | `Topbar`, `Sidebar` | 1440×48, 232×952 | `/__board/topbar`, `/__board/sidebar` (fixtures build only) | host real; the rest pending |

Every value in a URL is passed through `encodeURIComponent` (exec IDs are base64). The document title is the mockup's `<title>` followed by ` · Ometsuke`.

## 2. Colour roles

Dark values; the light references are the `*Light.dc.html` files (section 3). Translate each mockup value to its token (`tokens.json` has both themes), or to the figure variable of section 3 where no token holds it.

| Mockup value | Token |
|---|---|
| `#151619` as a ground or a button's background | `bg` |
| `#151619` as text on an `#e9a23b` ground | `on-accent` |
| `#151619` as text on an `#e27b62`, `#6fcd83` or `#e9e9ec` ground (filled tag, approved seal) | `bg` |
| `#1a1b1e`, `#222327`, `#111113` | `surface`, `surface-raised`, `surface-sunken` |
| `#2a2b30`, `#74767e` | `border`, `border-strong` (also when used as a mark's fill) |
| `#e9e9ec`, `#a3a4ab` | `ink`; `ink-muted` for text, `info` for a low-severity tag or mark |
| `#e9a23b` as the ground of an element whose text is `#151619` | `accent` |
| `#e9a23b` anywhere else (text, border, stroke, small mark, gauge segment) | `warning` |
| `#8db9f7` | `link` on a link; `live` on the stream marker, a route, corner ticks, a selection mark, a watching policy; `focus` on the ring |
| `#e27b62`, `#6fcd83` | `danger`, `success` |
| `#25262b` (the dot grid), `#2c2412` | `accent-soft`, `warning-soft` |
| `0 8px 32px rgba(5, 7, 16, 0.6)` | `shadow-overlay` |
| `#3d3f47`, `#8fdc9f`, `#4f9e63` | `--figure-routine`, `--figure-block-top`, `--figure-block-side` (section 3) |
| `a:hover{color:#e9e9ec}` | a link turns `ink` on hover |

The logo images keep their own colours in both themes.

## 3. Figure colours and the light references

`web/src/theme/figure.css` defines, per theme, the values no token holds. Both columns are read from the mockups: the dark files and their `*Light.dc.html` counterparts (checked colour by colour on 2026-11-25).

| Variable | Dark | Light | Used by |
|---|---|---|---|
| `--figure-routine` | `#3d3f47` | `#c9c9c5` | routine cells of the density strip and its legend |
| `--figure-block-top` | `#8fdc9f` | `#3fa35c` | top face of an enforcing block |
| `--figure-block-side` | `#4f9e63` | `#14532a` | right face of an enforcing block |
| `--figure-seal-on-action` | `var(--ink)` | as `<Screen>Light.dc.html` shows it | the 可 or 否 character on the dark chip inside a primary action |

The left face of an enforcing block is `success`.

The light references are the `*Light.dc.html` files themselves, rendered like the dark ones; nothing is derived. Where a light file's colour matches no light token of `tokens.json`, the renderer's test fails and names it, rather than passing it through.

## 4. Words

The interface prints what the API sent. These tables are the only place an API word becomes copy; each is one function in `web/src/domain/words.ts`. An unknown word is printed as it came.

**Times and IDs** (`domain/time.ts`, `domain/ids.ts`), all UTC:

| Function | Example | Used for |
|---|---|---|
| `clock(iso)` | `14:02:11.480Z` (always three decimals; the API sends `14:02:11.48Z`) | ledger, details |
| `clockSeconds(iso)` | `14:02:11Z` | waiting cases |
| `clockMinutes(iso)` | `13:47` | axis labels, "since 13:47" |
| `dayMinute(iso, zone = true)` | `24 Nov 22:18Z`; `22 Nov 09:14` with `zone` false (`PolicyDetail:107`) | sealed cases |
| `daySecond(iso)` | `25 Nov 14:02:11Z` | audit log, health |
| `shortExecId(id)` | `…NTI3MTQ=` (an ellipsis and the last 8 characters) | Exec ID; copying gives the full value |
| `shortContainerId(id)` | `9c41d07be2a1` (first 12 characters) | beside a container's name |
| `commandLine(p)` | `binary`, a space, `args`; `binary` alone when `args` is empty | every process |
| `count(n)` | `6,180` | counts |

**Gaps** (`gapWords`): `truncated` → "Arguments were truncated"; `parent-missing` → "Parent not found in the process cache"; `from-procfs` → "Read from procfs at startup, not observed"; `process-unknown` → "Tetragon did not know this process"; `read-error` → "Part of the entry could not be read". Several gaps are joined with "; ". On the process tree a `from-procfs` process carries the tag "not observed".

**What the kernel did** (`actionWords`, shown only when the entry names a policy): `sigkill` → "Killed the process" and `override` → "Refused the operation", both in `danger` at weight 600; `signal` → "Sent the process a signal" in `danger`; `post` or no action → "Recorded it"; an unknown action → its raw word. These repeat the entry's `action` field; they claim nothing the event did not report.

**Headline of an entry** (`headline`, used when no title comes from the language model): `exec` → "A program started"; `exit` → "A process ended"; a kind with a hook → "A {kind} event on {hook}"; any other → "A {kind} event".

**Hook arguments** (`hookArgsLabel`): `tcp_connect` → "Destination"; any other hook → "Arguments". The value is the entry's `args` joined with ", ".

**Lineage** (`lineageWords`): `in_init_tree` true → "Descends from the container's first process"; false → "Does not descend from the container's first process"; outside a container the row is left out.

**Container column:** the container's name from `listContainers`; without a name, `shortContainerId`; with an empty `container_id`, "host".

**Filters on Events:** Kind is "Every kind" and then each `Kind` of the contract. Severity is "Every severity" (no parameter), "Medium and above" (`min_severity=medium`), "Critical only" (`min_severity=critical`). Policy is "Every policy" and then each policy name seen in the entries loaded so far.

## 5. The unavailable state

No mockup draws it; this is its design. It uses tokens only.

**A whole screen** (`NotAvailable`): the mockup's page header (section seal and title, no action button), then one panel on `surface` with a `border` hairline and 48px padding, a column with 12px gaps: the `label` "Not available yet" in `ink-muted`; a heading in the `display` style (Jost 40/44, weight 500, `-0.01em`, `text-wrap: balance`); a paragraph at 15/22 in `ink-muted`, at most 56ch; a link "Open the ledger" to `/events` at 13/20.

| Area | Heading | Paragraph |
|---|---|---|
| `decisions` | No cases yet | Cases are opened by decision graphs, which this release does not run. When it does, each case appears here with its route, its evidence and a place for your seal. |
| `graphs` | No decision graphs yet | This release records and shows events; it does not judge them. Graphs appear here when judging is built. |
| `policies` | No policies to show yet | This release reads a recorded ledger and is not connected to Tetragon, so it cannot list, load or switch policies. Nothing is enforced from here. |
| `health` | No health readings yet | Loss by stage and kernel capabilities come from a running Tetragon agent. This release replays a recording, so there is nothing to measure. |
| `audit` | Nothing has been sealed yet | The audit log records every seal and every change Ometsuke makes. This release changes nothing in the kernel, so there is nothing to record. |
| `settings` | Nothing to set yet | This release is configured by flags when it starts: the listen address, the data directory and the recording to replay. |

**A section inside a live screen** (`NotAvailableInline`): a panel on `surface` with a `border` hairline, padding `16px 20px`, the `label` "Not available yet" and one sentence in `ink-muted`. Overview, On your desk: "Cases appear here when decision graphs run." Overview, Policies in the kernel: "Policies appear here when Ometsuke is connected to Tetragon."

**A single value:** a top bar instrument without a source reads "not available" in `ink-muted`; a row of a detail list without a source is left out; a link to something that does not exist yet is left out. The filter "evaluated inside Tetragon" is a disabled field whose placeholder is "Not available yet: it arrives with the live Tetragon connection".

**An action:** a control drawn on a pending screen whose action has no source ("Load a policy", "Edit a copy", "Replay 200 recorded events", "Export as JSON lines", "Last 15 minutes") stays focusable and announces "Not available yet" in a polite live region when used.

## 6. Approved differences and inferences

`web/visual/approved-differences.json` starts with the entries below; approving this plan approves them. Only the maintainer adds more: an implementer who cannot match a mockup stops and reports with the diff image.

| Screen | Difference | Reason |
|---|---|---|
| Process tree | The mockup prints "4 steps below the container's first process" (`ProcessTree:68`); the interface prints 3 | The mockup's own tree puts the process three levels below the first one (`ProcessTree:107-115`). The interface counts. |

Three things the mockups do not settle; the reference images rest on them, so they are named here and in the plan's report:

- `/_blob/ed9324…` (28px, top bar) is `brand/ometsuke-mark.svg` and `/_blob/a56677…` (380px, first run) is `brand/ometsuke-icon.svg`: the controller downloaded both canvas assets and they are the same drawings, serialised with explicit closing tags (see the mockups' README).
- A `<dc-import>` is replaced by the imported component's rendered nodes. The canvas runtime may wrap them in an element of its own.
- The light references are the canvas's own light files (section 3).

## 7. The client interface

`web/src/api/client.ts` is the only door between the screens and any data. Later plans replace an area's implementation; no component changes.

```ts
import type { components } from './generated/schema';
type S = components['schemas'];

import type { Area } from '../domain/sentence';   // 'decisions' | 'graphs' | 'policies' | 'health' | 'audit' | 'settings' | 'agent'
export type { Area };
export class NotAvailableError extends Error { readonly area: Area; constructor(area: Area) }
export class ProblemError extends Error { readonly problem: S['Problem']; constructor(problem: S['Problem']) }

export interface ConsoleClient {
  now(): Date;                       // the fixture client answers a fixed instant
  ledger: LedgerApi;                 // real in v0.0.2
  status: StatusApi;                 // Task 9: host real, the rest undefined until its plan
  desk: DeskApi; graphs: GraphsApi; policies: PoliciesApi;       // Tasks 10–15
  health: HealthApi; audit: AuditApi; settings: SettingsApi; agent: AgentApi;   // Tasks 12, 16
}

export interface EntryQuery { kind?: S['Kind'][]; minSeverity?: S['Severity']; container?: string; policy?: string; before?: string; limit?: number }
export interface LiveStatus { state: 'connecting' | 'live' | 'reconnecting'; perMinute: number }
export interface StreamHandlers { onEntry(e: S['Entry']): void; onStatus(s: LiveStatus): void; onReset(): void; onOpen(): void }
export interface LedgerApi {
  entries(q: EntryQuery, signal?: AbortSignal): Promise<S['EntryPage']>;
  entry(id: string, signal?: AbortSignal): Promise<S['EntryDetail']>;      // 404 rejects with ProblemError
  tree(containerId: string, signal?: AbortSignal): Promise<S['ProcessTree']>;
  containers(signal?: AbortSignal): Promise<S['Container'][]>;
  density(signal?: AbortSignal): Promise<S['Density']>;
  stream(h: StreamHandlers): { close(): void };
}
```

Every method of a pending area returns a promise and, in the production client, rejects with `NotAvailableError`. View models that carry a sentence use `Sentence` from `web/src/domain/sentence.ts` (a type only, so components may import it):

```ts
export type Area = 'decisions' | 'graphs' | 'policies' | 'health' | 'audit' | 'settings' | 'agent';
export type Tone = 'success' | 'warning' | 'danger';
export type Part = string | { strong: string } | { code: string } | { tone: Tone; text: string }
  | { link: string; to: string; code?: boolean } | { ref: number };
export type Sentence = Part[];
```

A view model carries times as ISO strings and words as the mockup prints them; it never carries a colour. Each area's methods and models are listed in the Interfaces block of the task that adds it.
