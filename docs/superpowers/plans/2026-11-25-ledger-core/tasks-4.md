# Ledger core: Task 13

Constraints, review focus and file map are in [README.md](README.md).

### Task 13: Continuous integration and delivery

**Files:**
- Create: `.github/workflows/ci.yml`, `.github/workflows/release.yml`, `.github/dependabot.yml`
- Modify: `AGENTS.md`, the "Commands" section; `README.md`, a short "Build and test" section

**Interfaces:**
- Consumes: the commands recorded in Task 12; `go generate ./...` from Task 11; the `e2e` package from Task 12.
- Produces: a check that every push and pull request must pass, and a release built from a version tag.

**`ci.yml`** runs on every push and on pull requests, on `ubuntu-latest`, with `permissions: contents: read` and one concurrency group per ref that cancels older runs. The job `check`, in order:

1. `actions/checkout`.
2. `actions/setup-go`, with `go-version-file: go.mod` and the module cache on.
3. Formatting: `test -z "$(gofmt -l .)"`, printing the files when it fails.
3b. Modern Go: `go fix -diff ./...` must print nothing. The project uses the newest Go (1.27) and its idioms; `go fix`'s modernizers are the check.
4. Generated code is current: `go generate ./...`, then `git diff --exit-code`.
5. `go vet ./...`.
6. `go test -race ./...`. This includes the architecture tests and the end-to-end tests of the built binary.
7. Known vulnerabilities: `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`.
8. A build check for `linux/amd64`, `linux/arm64` and `darwin/arm64`, with `CGO_ENABLED=0` and `go build ./cmd/ometsuke`.

**`release.yml`** runs only when a tag matching `v*` is pushed, with `permissions: contents: write`.
- It runs the same checks as `ci.yml` first, by calling it as a reusable workflow: `ci.yml` also declares `workflow_call`.
- It then builds `ometsuke` for `linux/amd64`, `linux/arm64` and `darwin/arm64` with `CGO_ENABLED=0`, `-trimpath` and `-ldflags "-s -w -X main.version=<tag>"`, and checks that the `linux/amd64` binary's `-version` prints the tag.
- Versioning: semantic versions starting at `v0.0.1`, the first tag, after this plan. `0.0.x` for fixes and each later plan, `v0.1.0` when the seven plans are done, `v1.0.0` when the API and the data format are stable.
- Each binary is packed as `ometsuke_<tag>_<os>_<arch>.tar.gz`, beside one `checksums.txt` holding SHA-256 sums.
- It creates the GitHub release for the tag with `gh release create <tag> --generate-notes`, attaching those files.
- Nothing is released from branches; only a tag the maintainer pushes starts it.

**`dependabot.yml`** checks the Go modules and the GitHub Actions weekly.

**Every action is pinned** to a full commit SHA, with its version tag in a trailing comment.

- [ ] **Step 0: Modernize the code.** Pin the toolchain in `go.mod` with `toolchain go1.27.4` (the latest stable release on 2026-11-25), keeping the `go` line at 1.27. Run `go fix ./...`, read every change, then `go vet ./... && go test -race ./...` → PASS. If `go fix` wants to change the generated `api.gen.go`, regenerating would undo it: leave generated files out of both the fix and the CI check, and say how in `ci.yml`. Commit — "Adopt Go 1.27 idioms with go fix".
- [ ] **Step 1: Write the three files.**
- [ ] **Step 2: Lint the workflows.** `go run github.com/rhysd/actionlint/cmd/actionlint@latest` from the repository root → no findings. If actionlint cannot be installed, stop and report.
- [ ] **Step 3: Run the CI steps locally, in the same order.** `test -z "$(gofmt -l .)"`, `go generate ./... && git diff --exit-code`, `go vet ./...`, `go test -race ./...`, `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`, and the three cross-builds → all pass. A govulncheck finding in a dependency is reported, not silenced.
- [ ] **Step 4: Document.**
  - In `AGENTS.md` "Commands", list the CI checks.
  - Add a "Build and test" section to `README.md` with the test command, the run command, and the fact that releases come from `v*` tags.
- [ ] **Step 5: Commit** — "Add continuous integration and tagged releases". Do not push: the workflows first run when the maintainer pushes the branch.
