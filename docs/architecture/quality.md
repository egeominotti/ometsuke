# Architecture: quality

What keeps the code DRY and correct. Back to the [overview](README.md).

## 1. Single sources of truth

| Concept | Source | Everything else |
|---|---|---|
| Event model | Tetragon's protobuf, `api` v1.8.0 | One mapper into domain types, used by live and replay |
| Domain rules | `internal/domain` | Used by use cases, replay and tests; never re-implemented in handlers or the UI |
| Wire contract | `api/openapi.yaml` | Generated into `shared/apitypes` for Go, used by both `httpapi` and `mcp`; TypeScript client types are generated from it too |
| Design values | `docs/design/tokens.json` | CSS variables and the Tailwind theme are generated from it |
| Icons | `brand/icons/*.svg` | React icon components are generated from them |
| Policy schema | Tetragon's JSON Schema at the pinned version | Embedded in `policyschema` |
| Severity | One function in `domain/ledger` | The API sends it; the UI only displays it |
| Thresholds to verdict | `decision.Thresholds.Verdict` | Live evaluation, replay and the gauge's labels |
| Audit record | Domain methods | Persisted by `sqlite`, shown by the UI |
| Fakes | `app/port/porttest` | Every test uses these; no test defines its own fake of a port |
| Configuration | `bootstrap.Config` | Flags, environment and file only fill it |

Generated files are never edited by hand; a check in CI fails if regenerating them changes anything.

## 2. Testing

| Layer | How it is tested |
|---|---|
| Domain | Table tests of every constructor and method. No fakes, no I/O |
| Application | Use cases against the fakes in `porttest` |
| Ports | One contract suite per port in `porttest`. The fake and the real adapter both run it, so a fake cannot drift from the real thing |
| Adapters | The contract suite, plus their own cases: golden files for `tetragonmap` from real recorded events, an in-memory SQLite for `sqlite` |
| Architecture | `internal/archtest`: the dependency rule and the 300-line limit, as in [README.md](README.md) section 4 |
| Whole binary | Replay a recording through the built binary and check the API's answers |
| On a kernel | Policy loading, counters and enforcement, on the Linux machine only |

## 3. Verified, assumed, open

- **Verified:** `github.com/cilium/tetragon/api` v1.8.0 imports into a separate module with Go 1.27, and parses an exported event with protobuf JSON.
- **Found, not yet tried:** the official MCP Go SDK, `github.com/modelcontextprotocol/go-sdk`, at v1.7.0 with the streamable HTTP transport ([releases](https://github.com/modelcontextprotocol/go-sdk/releases)).
- **Assumed, not yet checked:** a pure-Go SQLite driver (`modernc.org/sqlite`) builds a single static binary; `oapi-codegen` and `openapi-typescript` for the generated contract, and whether their output can be split to stay readable.
- **Open:**
  - How to tell that a binary is not part of its container's image.
  - How the two judges' question types map onto one `decision.Question`; this waits on their documentation.
  - Where graph files live, and where the data directory lives and who may read it.
  - Which language model is wired up first.
