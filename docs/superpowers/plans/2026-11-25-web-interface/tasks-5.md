# Web interface: Tasks 17–19

Constraints, decisions and the file map are in [README.md](README.md); shared tables in [reference.md](reference.md).

### Task 17: Embed and serve the console

**Files:**
- Create: `internal/adapter/web/web.go`, `internal/adapter/web/web_test.go`, `internal/adapter/web/dist/` (built, committed), `internal/adapter/httpapi/console_test.go`
- Modify: `internal/adapter/httpapi/server.go`; every caller of `httpapi.New` (`internal/bootstrap/serve.go`, `internal/bootstrap/server_test.go`, `internal/adapter/httpapi/{host,errors,server}_test.go`); `internal/bootstrap/serve_test.go`; `e2e/console_test.go`

**Interfaces:**
- Consumes: the web build of Tasks 3–16.
- Produces:
  - `web.Handler() http.Handler` over the embedded `dist` (`//go:embed all:dist`), and the unexported `handler(fsys fs.FS) http.Handler` the tests use.
  - `httpapi.New(v app.Viewer, f app.Feed, shutdown <-chan struct{}, log *slog.Logger, console http.Handler) http.Handler`; a nil `console` serves the API only.

Rules of the two handlers:

- **Routing in `httpapi`:** a path equal to `/api` or under `/api/` goes to the API mux exactly as today, so an unknown API path keeps its plain-text 404 and a wrong method its 405. Every other path goes to `console`. The Host check wraps both; nothing is served outside it.
- **The console handler:** GET and HEAD only, anything else 405 with `Allow: GET, HEAD`. A path that names an embedded file serves it. A path whose last segment has no dot serves `index.html`, so a reload of `/events` or `/tree/abc` works. Anything else is 404. `index.html` is sent with `Cache-Control: no-cache`; files under `/assets/` with `Cache-Control: public, max-age=31536000, immutable`.
- **Headers on every console response:** `Content-Security-Policy: default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`. Inline styles are allowed because the interface sets computed positions as `style` attributes; scripts are not.

- [ ] **Step 1: Build the console.** From `web/`: `pnpm build`. `internal/adapter/web/dist/index.html` and `dist/assets/` exist.
- [ ] **Step 2: Write the failing tests.**
  - `web_test.go`, on a `fstest.MapFS`: `TestServesIndexAtRoot`; `TestRoutesFallBackToIndex` (`/events`, `/tree/abc`, `/decisions/0142`, `/assets/` all answer the index with 200, never a listing); `TestMissingFileIs404` (`/assets/nope.js`, `/favicon.ico`); `TestAssetsAreImmutable`; `TestIndexIsNotCached`; `TestSecurityHeaders` (the three headers, exact strings, on the index, an asset and a 404); `TestOnlyGetAndHead` (POST `/` → 405 with `Allow`). On the real embedded files: `TestEmbeddedBuild` (`index.html` holds `<div id="root">` and every `/assets/…` address it names exists) and `TestEmbeddedBuildHasNoFixtures` (no embedded file contains `Case 0142`, `shadow-write-guard`, `lab-vm-01` or `__board`).
  - `console_test.go`: `TestConsoleIsBehindTheHostCheck` (`Host: evil.example` on `/` → 403 `application/problem+json`, the console never called); `TestAPIPathsNeverReachTheConsole` (`GET /api/v1/nope` → 404 `text/plain`; `POST /api/v1/entries` → 405; `GET /api` → 404; the console never called); `TestOtherPathsReachTheConsole` (`/`, `/events`); `TestNilConsoleIsAPIOnly` (`/` → 404).
  - `serve_test.go`: `TestServeServesTheConsole` (`GET /` → 200 `text/html`).
  - `e2e/console_test.go`: `TestBinaryServesConsole` — `GET /` is 200 HTML holding `<div id="root">`; the first `/assets/….js` it names is 200 with the immutable header; `GET /events` returns the same document; `GET /assets/missing.js` is 404; `GET /` with `Host: evil.example` is 403.
- [ ] **Step 3: Run them.** `go test ./...` → FAIL (undefined `web.Handler`, wrong argument count).
- [ ] **Step 4: Implement.** `web` imports only the standard library. `bootstrap.Serve` passes `web.Handler()`; the other callers pass nil.
- [ ] **Step 5: Run everything.** `go test -race ./...` → PASS; `gofmt -l .` and `go fix -diff ./...` print nothing; `go run ./cmd/ometsuke -replay testdata/recordings/checkout-attack.jsonl`, then open `http://127.0.0.1:7070/` and say in the report what the Overview shows.
- [ ] **Step 6: Commit** the Go files and `internal/adapter/web/dist` — "Embed the console in the binary and serve it behind the Host check".

From this task on, a commit that changes `web/src` also carries the rebuilt `dist`.

### Task 18: End to end on the real binary

**Files:**
- Create: `web/e2e/global-setup.ts`, `web/e2e/binary.ts`, `web/e2e/{ledger,tree,overview,pending,server,keyboard,hostile}.spec.ts`
- Modify: `web/playwright.config.ts` (the `binary` project)

**Interfaces:**
- Consumes: the binary of Task 17; `testdata/recordings/checkout-attack.jsonl`; `e2e/process_test.go` as the model for starting it.
- Produces:
  - `global-setup.ts` runs `go build -o <temporary directory>/ometsuke ./cmd/ometsuke` at the repository root and exports the path as `OMETSUKE_BIN`.
  - `binary.ts` exports `test`, extended with the option `replay: { file?: string; speed?: number }` and the fixture `console: { base: string }`. For each test it takes a free loopback port (listen on `127.0.0.1:0`, read the port, close), starts the binary with `-listen`, `-data` (a fresh temporary directory), `-replay` and, when set, `-replay-speed`, polls `GET /api/v1/entries` until it answers 200 for at most 5 seconds, and at the end sends SIGINT, kills after 5 seconds, and attaches the process's stderr when the test failed.

- [ ] **Step 1: Write the specs.** They fail only if the interface is wrong; each drives a real browser against the real process.
  - `ledger.spec.ts`: `the ledger shows the recording` — `/events` lists 11 rows, the first `14:02:11.483Z` of kind `exit`; the row at `14:02:11.482Z` carries "critical"; the row of pid 51944 holds an image named "Arguments were truncated"; the footer matches `11 of 11 entries in the (last 15 minutes|15 minutes before 14:02 UTC)\.` `selecting an entry shows its detail` — clicking the `14:02:11.482Z` row shows "14:02:11.482Z, kprobe on tcp_connect", "checkout-api", "9c41d07be2a1", "registry.example/checkout-api:2.4.1", "/bin/sh, pid 52707", "Destination" with "tcp 172.17.0.4:41922 -> 203.0.113.7:4444", "tmp-binary-connect" and "Killed the process"; the address holds `entry=`, and a reload keeps the selection. `entries arrive live` — with `speed: 20`, opened at once, the rows grow to 11 without a reload and the marker reads "live". `hold and resume` — with `speed: 20`, "Hold the stream" pressed at once: when the replay is over there are fewer than 11 rows and the marker reads "held, {n} waiting" with n above 0; "Resume the stream" brings 11.
  - `tree.spec.ts`: from that entry, "See its lineage" opens `/tree/9c41d07be2a1f3c5d8e0b7a6c4f2e1d` with the process selected; four rows are on the lit path; the row of pid 1 carries "not observed"; the aside shows "pid 52714, lived 3 ms", "14:02:11.483Z, SIGKILL", "3 steps below the container's first process" and "killed by tmp-binary-connect"; "Its entries in the ledger" returns to Events filtered to the container.
  - `overview.spec.ts`: the sentence matches `In the (last 15 minutes|15 minutes before 14:02 UTC) the kernel reported 11 events\.`; the strip has 30 columns; the legend says "each square one event"; six latest rows, one with "host"; the two inline sentences of reference section 5; the top bar's Host reads "lab-vm-01" and four instruments read "not available". `an empty ledger opens the first run` — with an empty recording file, `/` lands on `/first-run` with "No kernel to watch yet", and "Connect" shows the alert of Task 12.
  - `pending.spec.ts`: each pending route of reference section 1, sub-routes included, shows "Not available yet" and its area's heading, and its text holds none of "Case 0142", "1.8.0 connected", "shadow-write-guard", "exec-in-container".
  - `server.spec.ts`: `a deep link survives a reload`; `GET /api/v1/nope` is a plain-text 404; `a foreign host is refused` (a Node `http.request` with `Host: evil.example` gets 403); the document carries the policy header of Task 17; across a visit to every route, every request the page makes goes to the binary's own origin and the browser console shows no error (a blocked font or script would be one).
  - `keyboard.spec.ts`: the first Tab stop is "Skip to the page"; every sidebar link is reached by Tab alone; a focused control's computed outline is `2px solid` in the colour of `--focus` at an offset of `2px`; Down, Up, Home and End move the ledger's selection; Enter on "See its lineage" opens the tree; choosing "Light" in the Operator menu sets `data-theme="light"` and a reload keeps it.
  - `hostile.spec.ts`: `hostile recording` — writes a one-line recording from the kworkerd exec line of the fixture with `arguments` set to `"><img src=x onerror=window.__pwned=1><script>window.__pwned=1</script>`, a newline, and 4,000 letters, copies the recording's `.containers.json` beside it, and starts the binary on it. On `/events` the row and the well hold the text `<img src=x`; `window.__pwned` is undefined; the document holds one `img`, the logo; the row is 32px high; the page does not scroll sideways.
  - `no sideways scroll at 1024` in `server.spec.ts`: at 1024×768, on `/`, `/events`, the tree and `/policies`, `document.documentElement.scrollWidth` does not exceed `clientWidth`.
- [ ] **Step 2: Run them.** `pnpm e2e`
  Expected: PASS. A failure here is a defect in the interface or in a spec's assumption about the recording; fix the cause and say which it was. Do not loosen an assertion to make it pass.
- [ ] **Step 3: Run the whole suite once more, in the order CI will:** `pnpm lint && pnpm typecheck && pnpm test && pnpm generate && pnpm build && git status --porcelain && pnpm visual && pnpm e2e`, then `go test -race ./...` at the root.
  Expected: every command passes and `git status` lists nothing.
- [ ] **Step 4: Commit** — "Test the console end to end on the built binary".

### Task 19: CI, documents and version 0.0.2

**Files:**
- Modify: `.github/workflows/ci.yml`, `.github/dependabot.yml`, `api/openapi.yaml`, `web/package.json`, `AGENTS.md`, `README.md`, `docs/README.md`, `docs/product-requirements.md`, `docs/architecture/README.md`, `docs/architecture/adapters.md`, `docs/architecture/quality.md`, `docs/superpowers/plans/README.md`; regenerated: `internal/adapter/shared/apitypes/api.gen.go`, `web/src/api/generated/schema.d.ts`, `internal/adapter/web/dist`

**Interfaces:**
- Consumes: the scripts of Task 3; the existing `check` job, which stays as it is.
- Produces: a second CI job, `web`, that every push and pull request must pass; version 0.0.2 in the contract and the package.

- [ ] **Step 1: Resolve the actions.** The job needs `pnpm/action-setup`, `actions/setup-node` and `actions/upload-artifact`, each pinned to a full commit SHA with the version in a comment, like the two already in the file. Never write a SHA from memory. For each:

  ```bash
  gh api repos/OWNER/REPO/releases/latest --jq .tag_name
  gh api repos/OWNER/REPO/git/ref/tags/TAG --jq '.object.type + " " + .object.sha'
  # "tag" means an annotated tag: its commit is one step further
  gh api repos/OWNER/REPO/git/tags/SHA --jq .object.sha
  ```

  If `pnpm/action-setup` cannot install the pnpm named in `packageManager`, stop and report.
- [ ] **Step 2: Add the `web` job** to `ci.yml`, with `defaults.run.working-directory: web`, in this order:
  1. checkout and `setup-go`, at the SHAs the `check` job uses (the end-to-end tests build the binary);
  2. `pnpm/action-setup` reading `web/package.json`, then `setup-node` with `node-version-file: web/.node-version`, `cache: pnpm` and `cache-dependency-path: web/pnpm-lock.yaml`;
  3. `pnpm install --frozen-lockfile`;
  4. `pnpm lint`; `pnpm typecheck`; `pnpm test`;
  5. "Generated sources are current": `pnpm generate`, then fail when `git status --porcelain` prints anything;
  6. "The embedded build is current": `pnpm build`, then fail when `git status --porcelain -- ../internal/adapter/web/dist` prints anything, with the message "run pnpm --dir web build and commit internal/adapter/web/dist";
  7. `pnpm exec playwright install --with-deps chromium`;
  8. `pnpm visual`; `pnpm e2e`;
  9. on failure only, upload `web/test-results` and `web/playwright-report` as an artifact kept 7 days.
  The job has `permissions: contents: read` from the workflow and no secrets.
- [ ] **Step 3: Add** an `npm` entry for `/web`, weekly, to `dependabot.yml`.
- [ ] **Step 4: Set the version.** `info.version: 0.0.2` in `api/openapi.yaml` and `"version": "0.0.2"` in `web/package.json`; run `go generate ./...`, `pnpm generate` and `pnpm build`; commit whatever they change. The maintainer creates the tag `v0.0.2`; do not.
- [ ] **Step 5: Bring the documents up to the code.** Each stays under 300 lines.
  - `AGENTS.md`: the status paragraph (the console exists; which screens are live and which show the unavailable state); the frontend line (`web/`, the build committed and embedded, React Flow and CodeMirror arriving with graph and policy editing); "There are no coded components yet" removed; the repository map gains `web/` and `internal/adapter/web/`; Commands gain `pnpm --dir web dev`, `dev:fixtures`, `generate`, `lint`, `typecheck`, `test`, `build`, `visual`, `e2e`, and the rule that a change under `web/src` is committed with its rebuilt `dist`; "No lint command exists yet" is replaced; the CI paragraph describes the `web` job.
  - `README.md` and `docs/README.md`: what is built now ("Nothing is built yet" is no longer true).
  - `docs/product-requirements.md`: the status line.
  - `docs/architecture/README.md` and `adapters.md`: `ui/` becomes `web/`; the folder table gains `fixtures` (imports `api` and `domain`; imported only by `app/main.tsx`); `adapters.md` names `ConsoleClient` as the door to data and `web/visual/` as the identity check.
  - `docs/architecture/quality.md`: the testing table gains the web rows (unit, identity against the mockups, end to end on the binary); `openapi-typescript` moves from assumed to verified; the committed build joins the list of generated things CI checks.
  - `docs/superpowers/plans/README.md`: the web interface is the second plan, linked to this folder, with what it delivered and what it left to the later plans (each pending area and the plan that feeds it).
- [ ] **Step 6: Run what CI runs**, from a clean checkout of the branch (`git worktree add`), in the job's order, and both Go and web: the `check` job's commands, then the `web` job's.
  Expected: every step passes; steps 5 and 6 of the `web` job print nothing. Quote the output in the report. If the rebuilt `dist` differs between this machine and CI after the first push, stop and report with the differing file names: do not weaken the check.
- [ ] **Step 7: Commit** — "Check the console in CI and bring the documents to v0.0.2".
