# Web interface Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship the Ometsuke console as a React application embedded in the Go binary and served at `/`, looking identical to the mockups in `docs/design/mockups/` in both themes, with the Watch screens on the real API and the live stream. It ships as v0.0.2.

**Architecture:** `web/` holds a Vite application in the same inward-only layering as the Go code: a thin API layer behind one interface (`ConsoleClient`), pure display functions, presentational components, one feature folder per screen. Its build is committed under `internal/adapter/web/dist`, embedded with `go:embed` and served by the existing loopback listener behind the existing Host check. A test-only renderer turns each mockup source into a page, and Playwright compares it with the running interface, pixel by pixel and word by word.

**Tech Stack:** Node 26, pnpm 12, Vite 8, React 19, TypeScript 6.0 (TypeScript 7, the native port, does not yet run openapi-typescript or typescript-eslint), Tailwind CSS 4 (no preflight), TanStack Query 5, TanStack Table 9 with TanStack Virtual 3, React Router 8, `radix-ui` 1 (one menu), `openapi-typescript` 7 with `openapi-fetch`, Vitest 5 with Testing Library and jsdom, Playwright 1.65 with `pixelmatch` 8, `pngjs` 7 and `@axe-core/playwright` 4, ESLint 9 (eslint-plugin-jsx-a11y needs it) with `typescript-eslint` 8 and `eslint-plugin-boundaries` 7, `@fontsource/*` 5 and `subset-font` 2; Go 1.27 for the three Go tasks. The majors were read from the npm registry on 2026-11-25; the lockfile pins the exact versions.

**Spec:** `AGENTS.md`; `docs/design/README.md`; `docs/design/tokens.json`; every file in `docs/design/mockups/`; `docs/product-requirements.md` (W-1 to W-6, S-6); `docs/architecture/adapters.md` section 3 and `quality.md` section 1; `api/openapi.yaml`.

**Files of this plan:** this file; [reference.md](reference.md) (screens, colour roles, words, the unavailable state, approved differences); [tasks-1.md](tasks-1.md) (Tasks 1–4); [tasks-2.md](tasks-2.md) (Tasks 5–8); [tasks-3.md](tasks-3.md) (Tasks 9–12); [tasks-4.md](tasks-4.md) (Tasks 13–16); [tasks-5.md](tasks-5.md) (Tasks 17–19).

## Global Constraints

- **The mockups win.** Layout, sizes, spacing, type, colour and copy come from the `.dc.html` files. Where an inline value equals a token, use the token; where it does not (10px gaps, 14px paddings, 13px links), keep the exact value. Never round to the scale.
- **One text node per mockup text node.** Chromium positions glyphs per text node, so a sentence React splits around an interpolation (`In the last {n} minutes`) shifts glyphs by under a pixel and fails the identity gate on a screen that looks identical. Build each mockup text node as one string (template literals; `Sentence`/`RichText` parts follow the mockup's node boundaries). Never add a region approval over text to get past this.
- **Measure, do not read.** The mockups rely on the browser's defaults: `content-box` unless the inline style says `border-box`, underlined links unless it says `text-decoration: none`. An outlined 32px link with a 1px border is 34px tall on screen. Build from the rendered mockup (Task 5), not from the style text.
- **Colours come from tokens only.** No hex, `rgb()` or named colour in `web/src` outside `theme/generated/` and `theme/figure.css`. Lengths may be literal.
- **No file written by hand over 300 lines**, plan files included. Generated files live in a folder named `generated/` or carry the Go generated-code header; `dist` is skipped by the length test already.
- **One source per concept.** API types from `api/openapi.yaml`, CSS variables from `docs/design/tokens.json`, icons and the wordmark from `brand/`. Never edit a generated file; regenerate it.
- **Imports point inward** in `web/src`: `domain` and `theme` import nothing; `api` imports `domain`; `components` imports `domain` and `theme`; `features` imports `api`, `components`, `domain`; `app` imports everything; `fixtures` imports `api` and `domain`, and only `app/main.tsx` imports `fixtures`. Components never fetch.
- **The interface holds no domain rule.** It shows the severity, kind, gaps and action the API sent, in the order the API sent them. It does not re-sort entries or tree nodes.
- **Event text is hostile.** Binaries, arguments, paths, container and policy names are rendered as React text only. `dangerouslySetInnerHTML` is banned by lint.
- **Never invented data.** The production build contains no fixture. A screen or a value whose backend does not exist shows the unavailable state of [reference.md](reference.md) section 5.
- **Same origin only.** Fonts are self-hosted; the page loads nothing from another host. The console is served by the existing loopback listener behind the existing Host check; no second listener, no CORS.
- **Copy:** sentence case; capitals only in the `label` style; a control is named by what it does; no emoji, no exclamation marks; timestamps are UTC with milliseconds (`14:02:11.482Z`).
- **Keyboard and focus:** every action is reachable from the keyboard; focus is a 2px solid `focus` outline with a 2px offset; motion is 150ms at most and removed under `prefers-reduced-motion`.
- **Go rules stand:** the dependency rule and the length test of `internal/archtest`, `gofmt`, `go fix -diff ./...`, generated code regenerated, never edited.
- **Tools:** install the newest stable release of each named package. If one fails to install, conflicts with another (for instance the lint stack not yet accepting TypeScript 7), or its installed major lacks the feature a step names, stop and report; do not substitute a package or hand-write what a generator should produce.
- **Evidence:** a task is done when its verification commands were run and their output is in the report. Nothing is "working" because it compiles.
- Code, comments and commit messages in English. Each task ends in one commit whose message ends with the attribution line the session's instructions give. Do not push; never create a tag.

## Decisions of this plan

These complete the maintainer's rulings; each is applied in the task named.

1. **The build is committed** at `internal/adapter/web/dist` and CI rebuilds it and fails on any difference: `go build`, `go install` and the release workflow stay free of Node, and CI proves the embedded bytes are what the sources produce. It is built by `pnpm --dir web build`, not by `go generate`, so the Go job never needs Node (Tasks 17, 19).
2. **Two operations join the contract:** `listContainers` and `getDensity`. The roadmap already assigns "the counts behind the overview's density strip" to this plan; container names are needed by the tree's selector and the ledger's container column (Tasks 1–2).
3. **React Flow and CodeMirror are not installed here.** The mockups draw the process tree as indented rows, the decision graph as a grid of steps and the policy text as static text; a canvas or an editor would break identity. They arrive with graph editing (J-9) and policy editing. shadcn's CLI and theme variables are not used either: the one menu is written on `radix-ui` in the shadcn manner, owned by the repository.
4. **Tailwind runs without its preflight**, so element defaults match the mockups (Task 3).
5. **Seven figure colours are not tokens.** They live in `web/src/theme/figure.css`, the only hand-written file with colour literals: the four of reference section 3 (`--figure-routine`, `--figure-block-top`, `--figure-block-side`, `--figure-seal-on-action`) and the three light-only ones the light mockups use and `tokens.json` lacks (`--figure-dot-grid` #d9d9d5, `--figure-selected` #eeeeeb, `--figure-on-filled` #ffffff). Both themes' values are read from the mockups; `tokens.json` has drifted from the canvas and should gain the three.
6. **Reference images are rendered by a test-only renderer** of the mockup component format, because the canvas runtime (`support.js`) is not in the repository (Task 5).
7. **Light references are the canvas's light files** (`docs/design/mockups/*Light.dc.html`), rendered like the dark ones; reference section 3.
8. **Identity means** (the strict gate of `web/visual/gate.ts`, Task 5): the page's scroll width and height equal the mockup's within 1px; whole pages are compared, overflow included; a pixel differs when `pixelmatch` (anti-aliased pixels included) finds it further from the mockup's than the closest pair of distinct colours of `tokens.json` and `figure.css` in either theme are from each other (the threshold is derived at test start, slightly below that pair's distance); no pixel may differ (the measured floor is 0 on macOS and Linux; the earlier 8-pixel cluster / 200-pixel budget let an icon swap and a 4px radius through); the visible text is equal; the seals and filled tags have the mockup's computed colours. A difference passes only when listed in `web/visual/approved-differences.json`; an approval whose difference did not occur fails as stale, and one for a screen without a row is reported as pending.
9. **Later areas return provisional view models**, hand-written in `web/src/api/pending/`. The generated-types rule covers the wire contract; these are replaced or fed by generated types when each area's plan adds its operations.
10. **Marks on the process tree are joined in the browser** from `listEntries` for the container, at most 2,000 entries, and the screen says so when it stopped there. A server-side aggregate belongs to the plan that revisits read performance.
11. **Live entries are never matched against filters in TypeScript.** Without filters they are prepended; with filters the first page is refetched, at most once a second.
12. **Theme:** follows the operating system; the Operator menu overrides it and remembers the choice in `localStorage` under `ometsuke.theme`.
13. **Selectable lists use `grid` and `treegrid` roles** where the mockups say `table`; nothing visible changes.
14. **`httpapi.New` takes the console's handler**, so one Host check covers the API and the console (Task 17).

## Review Focus

1. **Event text carrying markup, newlines or thousands of characters:** it appears as exact text, truncated with an ellipsis in rows and wrapped in wells; no element or script is created (Task 10 `shows hostile text as text`; Task 18 `hostile recording`).
2. **The stream resets, drops or the server restarts:** the ledger says it is reconnecting, reloads from `listEntries`, and shows every entry once (Task 8 `reset reloads and reconnects`, `an entry from both paths appears once`).
3. **A server newer than the interface:** an unknown kind, severity, gap or action is shown as its raw word; nothing crashes (Task 6 `unknown words pass through`; Task 10 `unknown kind renders`).
4. **A window narrower than the canvas (1024×768):** panels wrap as the mockups' flex rules say, wide ledgers scroll inside their panel, the page never scrolls sideways (Task 18 `no sideways scroll at 1024`).
5. **An empty ledger, a failing API, a slow first answer:** every live screen draws its loading, empty and error state; none is a blank page (Task 8 `Loadable` states; Tasks 10–12 state tests).

## File map

```
internal/domain/ledger/density.go (+ _test.go)                       Task 1
internal/app/port/store.go, porttest/{store,store_contract_density}.go   Task 1
internal/adapter/sqlite/{entries,containers}.go                      Task 1
internal/app/{api.go,view/density.go,apptest/viewer.go}              Task 2
api/openapi.yaml, internal/adapter/shared/apitypes/{mapping_density.go,api.gen.go}   Task 2
internal/adapter/httpapi/{density.go,density_test.go}, e2e/console_test.go            Task 2 (console_test.go grows in Task 17)
web/{package.json,pnpm-lock.yaml,.node-version,tsconfig.json,vite.config.ts,eslint.config.js,index.html}   Task 3
web/scripts/{gen-tokens,gen-icons,gen-api,gen-seal-font}.ts (+ tests)   Task 4
web/src/theme/{generated/,base.css,figure.css,fonts.css}             Tasks 3–4
web/src/components/icons/generated/, components/brand/generated/     Task 4
web/src/api/generated/schema.d.ts                                    Task 4
web/visual/{mockup/,sources.ts,compare.ts,gate.ts,capture.ts,screens.ts,*.spec.ts,approved-differences.json}   Task 5, a row per screen task
web/src/domain/{time,ids,words,severity}.ts                          Task 6
web/src/components/*.tsx                                             Tasks 6–7
web/src/api/{client.ts,unavailable.ts,provider.tsx,http/,hooks/}     Task 8
web/src/api/pending/*.ts, web/src/fixtures/*.ts                      Tasks 8–16, one area at a time
web/src/app/{main.tsx,App.tsx,routes.tsx,shell/,theme/}              Task 9
web/src/features/{events,tree,overview,first-run}/                   Tasks 10–12
web/src/features/{decisions,graphs,policies,health,audit,settings}/  Tasks 13–16
internal/adapter/web/{web.go,web_test.go,dist/}                      Task 17
internal/adapter/httpapi/server.go, internal/bootstrap/serve.go      Task 17
web/e2e/{binary.ts,*.spec.ts}, web/playwright.config.ts              Tasks 5 and 18
.github/workflows/ci.yml, .github/dependabot.yml, AGENTS.md, docs/   Task 19
```

## Task index

| # | Task | File |
|---|---|---|
| 1 | Ledger store: containers and density | tasks-1.md |
| 2 | Contract: `listContainers` and `getDensity` | tasks-1.md |
| 3 | The web workspace and its rules | tasks-1.md |
| 4 | Generated sources: tokens, icons, API types, fonts | tasks-1.md |
| 5 | The mockup renderer and the identity check | tasks-2.md |
| 6 | Design language: words, tags, seals, panels, actions | tasks-2.md |
| 7 | Design language: fields, wells, lists and figures | tasks-2.md |
| 8 | The client, the stream and the data hooks | tasks-2.md |
| 9 | The shell: top bar, sidebar, routes, themes | tasks-3.md |
| 10 | Events: the ledger and the selected entry | tasks-3.md |
| 11 | Process tree | tasks-3.md |
| 12 | Overview and first run | tasks-3.md |
| 13 | Decisions and one case | tasks-4.md |
| 14 | Decision graphs | tasks-4.md |
| 15 | Policies, one policy, the sealed switch | tasks-4.md |
| 16 | Health, audit log, settings | tasks-4.md |
| 17 | Embed and serve the console | tasks-5.md |
| 18 | End to end on the real binary | tasks-5.md |
| 19 | CI, documents and version 0.0.2 | tasks-5.md |

Tasks 1–2 and 3–5 are independent of each other. Every screen task (9–16) needs Tasks 4–8. Run every `pnpm` command from `web/`.
