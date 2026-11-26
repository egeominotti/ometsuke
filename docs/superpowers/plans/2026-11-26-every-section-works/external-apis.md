# Every section works: external APIs

What each task may rely on, where it was read, and what was not found. Every source was read on 2026-11-25. Constraints and the task index are in [README.md](README.md). A statement marked **not verified** must be checked by the task that uses it, before the code that depends on it is written, and the result goes into `docs/research/`.

## 1. Tetragon v1.8.0 gRPC

Source: <https://raw.githubusercontent.com/cilium/tetragon/v1.8.0/api/v1/tetragon/sensors.proto> and `…/tetragon.proto`. Go package `github.com/cilium/tetragon/api/v1/tetragon` v1.8.0, already in `go.mod`.

```
service FineGuidanceSensors {
  rpc GetEvents(GetEventsRequest) returns (stream GetEventsResponse)
  rpc GetHealth(GetHealthStatusRequest) returns (GetHealthStatusResponse)
  rpc AddTracingPolicy(AddTracingPolicyRequest) returns (AddTracingPolicyResponse)
  rpc DeleteTracingPolicy(DeleteTracingPolicyRequest) returns (DeleteTracingPolicyResponse)
  rpc ListTracingPolicies(ListTracingPoliciesRequest) returns (ListTracingPoliciesResponse)
  rpc ConfigureTracingPolicy(ConfigureTracingPolicyRequest) returns (ConfigureTracingPolicyResponse)
  rpc ListDomains, GetVersion, GetInfo, RuntimeHook, GetDebug, SetDebug
  // deprecated: EnableTracingPolicy, DisableTracingPolicy, ListSensors, EnableSensor, DisableSensor, RemoveSensor
}
```

| Message | Fields |
|---|---|
| `AddTracingPolicyRequest` | `yaml` (1), `domain` (2). The response is empty |
| `DeleteTracingPolicyRequest` | `name`, `namespace`, `domain` |
| `ListTracingPoliciesRequest` | `domain`; empty lists every domain |
| `ConfigureTracingPolicyRequest` | `name`, `namespace`, `optional bool enable`, `optional TracingPolicyMode mode`, `domain`. The comment on the rpc: with several changes and an error, "the resulting state might have partial updates applied" |
| `TracingPolicyStatus` | `id`, `name`, `namespace`, `info`, `sensors`, `filter_id`, `error`, `state`, `kernel_memory_bytes`, `mode`, `optional stats`, `domain`, `hook_statuses` |
| `TracingPolicyState` | `TP_STATE_UNKNOWN` 0, `ENABLED` 1, `DISABLED` 2, `LOAD_ERROR` 3, `ERROR` 4, `LOADING` 5, `UNLOADING` 6, `SKIPPED` 7, `PARTIALLY_ENABLED` 8 |
| `TracingPolicyMode` | `TP_MODE_UNKNOWN` 0, `ENFORCE` 1, `MONITOR` 2, `MONITOR_ONLY` 3 |
| `TracingPolicyStats` | `action_counters`, `repeated selector_action_counters` (`hook`, `hook_index`, `selector_index`, `action_counters`, `selector_label`) |
| `TracingPolicyActionCounters` | `post`, `signal`, `monitor_signal`, `override`, `monitor_override`, `notify_enforcer`, `monitor_notify_enforcer`, `set`, `monitor_set`, `nopost` |
| `HookStatus` | `section`, `state`, `hook_description`, `hook_idx`; `HookState`: `STATUS_UNSPECIFIED` 0, `LOADED` 1, `DIGEST_REJECTED` 2, `CALL_NOT_FOUND` 3, `PARTIAL_CALL_NOT_FOUND` 4 |
| `GetVersionResponse` | `version` |
| `GetInfoResponse` | `version`, `name`, `repeated Probe probes` (`Name`, `BoolValue Enabled`), `repeated ConfVal conf` (`key`, `google.protobuf.Any value`), `BuildInfo build` (`go_version`, `commit`, `time`, `modified`) |
| `GetHealthStatusRequest` / `Response` | `repeated HealthStatusType event_set` / `repeated HealthStatus health_status` (`event`, `status`, `details`); `HealthStatusResult`: `UNDEF`, `RUNNING`, `STOPPED`, `ERROR`, `INITIALIZING` |

Read in `docs/research/tetragon-api.md` (from the proto at `262aef5`, not re-read at the tag): `GetEventsRequest{allow_list, deny_list, field_filters}`, `Filter.cel_expression`, and the event `rate_limit_info{number_of_dropped_process_events}`. Task 3 re-reads `events.proto` at `v1.8.0` before using them.

**How `tetra` does it** (<https://raw.githubusercontent.com/cilium/tetragon/v1.8.0/cmd/tetra/tracingpolicy/tracingpolicy.go>, `…/pkg/tracingpolicy/yaml.go`, `…/pkg/tracingpolicy/mode.go`, `…/cmd/tetra/common/client.go`):

- `add --mode m` calls `PolicyYAMLSetMode(yaml, m)`, which removes any `spec.options` entry named `policy-mode` and appends `{name: policy-mode, value: m}`, then sends the rewritten YAML. `m` is `enforce` or `monitor`.
- `set-mode` sends `ConfigureTracingPolicyRequest{Name, Namespace, Domain, Mode}` with `Enable` nil. `"enforce"` maps to `TP_MODE_ENFORCE`, `"monitor"` to `TP_MODE_MONITOR`; there is no string for `MONITOR_ONLY`.
- `--domain` defaults to empty; the help says "By default only acts against grpc domain".
- The client is `grpc.NewClient(address, insecure credentials, a retry policy on UNAVAILABLE, MaxCallRecvMsgSize)`.

**From the lab** (the VM report and `linux-validation.md`, run on 2026-11-25): the socket is `unix:///var/run/tetragon/tetragon.sock`, `root:root`, mode 0660; the metrics server is off (`metrics-server` is empty); the health server is on `:6789`; a policy without enforcement actions reports `TP_MODE_MONITOR_ONLY`; `tetra probe` shows `kprobe_multi` and `uprobe_multi` true and `override_return` false on this kernel.

**Not verified:** the names of every probe in `GetInfo.probes`, and how the `Any` values of `conf` decode (Task 3 captures `tetra info` on the VM and builds on the capture); whether a policy in watch mode still stamps its event with the action it held back (`docs/research/tetragon-tracing-policy.md` section 6 marks it *inferred*; Task 22 runs it); whether `domain: ""` in `ListTracingPolicies` returns the policies `tetra` added (Task 9 runs it on the VM, where three are loaded).

## 2. Tetragon metrics

Source: <https://raw.githubusercontent.com/cilium/tetragon/v1.8.0/docs/content/en/docs/reference/metrics.md>. The page does not say how the server is enabled; `docs/research/tetragon-operations.md` gives the flag `metrics-server` and the lab has it empty.

| Metric | Labels | Used for |
|---|---|---|
| `tetragon_observer_ringbuf_events_received_total`, `…_events_lost_total` | none | Kernel ring buffer: load and lost |
| `tetragon_bpf_missed_events_total` | `error`, `opcode`, `opstr` | Added to the ring buffer's lost |
| `tetragon_observer_ringbuf_queue_events_received_total`, `…_queue_events_lost_total` | none | Agent queue |
| `tetragon_events_missing_process_info_total` | not read | Missing process data: "sent incomplete" |
| `tetragon_notify_overflowed_events_total` | none | Stream: "events dropped because listener buffer was full", all listeners together |
| `tetragon_process_cache_size`, `…_capacity`, `…_evictions_total` | none | The agent's process cache row |
| `tetragon_build_info` | `version`, … | Cross-check of the version |

**Verified by Task 6 on the lab VM:** every name above is served as written; `tetragon_bpf_missed_events_total` appears only once a miss is counted (a labelled custom counter), so its absence reads zero. The capture is `internal/adapter/metrics/testdata/metrics-v1.8.0.txt`; the details are in `docs/research/tetragon-operations.md` section 6.

## 3. jev (TypeSafe)

Sources: <https://docs.typesafe.ai/api> (the API reference) and <https://docs.typesafe.ai/pricing> (the models page). Cross-checked with the package the maintainer uses, `@jkudish/jev-mcp` 0.15.0 (published 2026-11-20, <https://github.com/jkudish/jev-mcp>, tarball inspected without running it): it calls TypeSafe through `@typesafe-ai/sdk`, reads `TYPESAFE_API_KEY`, and its "compatible" transport posts to a URL "including the `/v1/systemone` path" with a bearer token.

- **Request:** `POST https://api.typesafe.ai/v1/systemone`, `Authorization: Bearer <key>`, JSON `{model, state, questions}`. `state` is a string, object or array. `questions` is a map from a name the caller chooses to `{type, instructions, criteria?}`. Types: `noul` (`criteria` optional, keys `true` and `false`), `choice`, `score`, `box`.
- **Response 200:** `{model, answers, usage: {input_tokens, output_tokens}}`. A `noul` answer is `{type: "noul", noul: <probability 0..1>}`.
- **Errors:** 400 with `detail` (string or object; an oversized request carries `detail.error_type: "max_tokens_exceeded"`, as the MCP package handles it), 422 with a `detail` array, 429 over the rate limit.
- **Models:** `GET /v1/models` lists them. `jev-1.14.0` (from 14 October 2026) and `jev-1.13.0`; `jev-latest` and `jev-preview` are aliases of `jev-1.14.0` today.
- **Limits and price:** 32k tokens per question (`state` plus that question), 64k per request; $0.042 per million input tokens, output free. Rate limits are per organisation and not published.
- **Not verified:** that the answer's `model` echoes the exact version when an exact version is asked (Task 15 treats a mismatch as no answer); the calibration of the probabilities on kernel events, which only a replay on our own cases can show.

## 4. Liquid AI d1-ultra

Sources: <https://www.liquid.ai/blog/d1-ultra> (15 October 2026) and <https://docs.liquid.ai/lfm/models/decision-models>.

- **Verified from the blog's sample:** `POST https://api.liquid.ai/decisions/v1/systemone`, `Authorization: Bearer <LIQUID_API_KEY>`, body `{model: "d1-ultra", state, images?, questions: {<name>: {type: "noul", instructions}}}`; the probability is read at `answers.<name>.noul`. $0.042 per million input tokens, input only.
- **Verified from the model page:** it "returns calibrated probabilities" and advises to "calibrate any decision threshold on data from your own use". The current models it lists are `d1.2-ultra`, `d1.2`, `d1-2B`, `d1-omni-2B`, `d1-omni-600M`; it calls `d1.1`, `d1-ultra` and `d1` **deprecated**.
- **Not verified:** the whole response body (`usage`, `model`), the error format, the context window (32,768 tokens is from resellers), rate limits, whether `d1-ultra` or the dated `d1-ultra-20261015` is still served, and any evidence behind the calibration claim.
- **Consequence:** Task 15 builds `judge/liquid` on the shared wire of section 3 with the model name taken from the graph's pin, treats a missing `usage` as an estimate, and marks the adapter in Settings as "not run against Liquid's API" until Task 22 has run it with a key. The maintainer chooses the model name to pin; the plan does not pin a Liquid model in the shipped graph.

## 5. Claude (the language model)

Source: the `claude-api` skill's reference for Go, cached 2026-11-03 (model table, thinking and tool rules, structured outputs, the Go SDK's README). Module `github.com/anthropics/anthropic-sdk-go/v2` v2.15.0 (2026-11-24, `proxy.golang.org`).

- **Client:** `anthropic.NewClient(option.WithAPIKey(key))`; `client.Messages.New(ctx, anthropic.MessageNewParams{Model, MaxTokens, System, Messages, …})`. `anthropic.Model` is a string. The base URL can be overridden (`ANTHROPIC_BASE_URL`, or `option.WithBaseURL`), which the tests use.
- **Model:** `claude-opus-5-5` by default ($4 and $20 per million input and output tokens); `claude-sonnet-5-5` ($2 and $10) when the operator sets it. No date suffix.
- **Thinking and effort:** on `claude-opus-5-5` thinking is always on and `thinking: disabled` is a 400; leave `Thinking` unset and set `OutputConfig` effort to `medium` explicitly.
- **Structured output:** forced `tool_choice` (`any`, `tool`) returns 400 on `claude-opus-5-5` and `claude-sonnet-5-5`, so "structured output via tool use" is not available as the brief worded it. Use JSON output, `output_config.format` with a JSON Schema: every object `additionalProperties: false`, no numeric or length constraints, no recursion. It cannot be combined with citations.
- **Refusals:** a response can be HTTP 200 with `stop_reason: "refusal"` and `stop_details.category` (for instance `cyber`); the output then may not match the schema. Attack command lines are exactly what can trigger it. The reference says to enable the server-side fallback by default: beta `server-side-fallback-2026-07-01` with `fallbacks: "default"` on `client.Beta.Messages.New` (Go: `anthropic.BetaFallbacksParamOfDefault()`). Task 17 enables it and treats a refusal that still comes back as "the model declined".
- **Errors:** one `*anthropic.Error` with `StatusCode`; branch with `errors.As`. The SDK retries 408, 409, 429 and 5xx twice by default.
- **Verified in v2.15.0 source and against the local HTTP stub on Linux:** `BetaOutputConfigParam`, `BetaOutputConfigEffortMedium`, `BetaJSONOutputFormatParam`, `AnthropicBetaServerSideFallback2026_07_01` and `BetaStopReasonRefusal`. At this tag `option.WithAPIKey` sets a bearer header. The adapter explicitly sends only `x-api-key`, disables environment defaults and refuses redirects. The live service still needs an authorized paid check.

## 6. MCP Go SDK v1.8.0

Sources: <https://raw.githubusercontent.com/modelcontextprotocol/go-sdk/v1.8.0/README.md>, `…/mcp/streamable.go`, `…/mcp/transport.go`, `…/mcp/protocol.go`. The module proxy gives v1.8.0 (2026-09-04) as the newest; `docs/architecture/quality.md` still says v1.7.0.

```go
server := mcp.NewServer(&mcp.Implementation{Name: "ometsuke", Version: version}, nil)
func AddTool[In, Out any](s *Server, t *Tool, h ToolHandlerFor[In, Out])
// handler: func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error)
server.Run(ctx, &mcp.StdioTransport{})
func NewStreamableHTTPHandler(getServer func(*http.Request) *Server, opts *StreamableHTTPOptions) *StreamableHTTPHandler
```

- `Tool{Name, Title, Description, InputSchema, OutputSchema, Annotations *ToolAnnotations}`; `ToolAnnotations{ReadOnlyHint bool, DestructiveHint *bool, IdempotentHint bool, OpenWorldHint *bool, Title}`; `CallToolResult{Content []Content, StructuredContent any, IsError bool}`; `&mcp.TextContent{Text}`.
- `StreamableHTTPOptions{Stateless, JSONResponse, Logger, EventStore, SessionTimeout, DisableLocalhostProtection, CrossOriginProtection (deprecated: wrap the handler), MaxRequestBodyBytes}`. By default the handler answers 403 to a request that arrives on a loopback address with a `Host` that is not loopback.
- `Transport{Connect(ctx) (Connection, error)}`; `Connection{Read(ctx) (jsonrpc.Message, error); Write(ctx, jsonrpc.Message) error; Close() error; SessionID() string}`; `StreamableClientTransport{Endpoint, HTTPClient, MaxRetries, DisableStandaloneSSE, …}`; `NewInMemoryTransports()`, `NewClient`, `Client.Connect`, `ClientSession.ListTools`, `ClientSession.CallTool` for tests.
- Protocol versions served by v1.7.0 and later: 2026-07-28, 2025-11-25, 2025-06-18, 2025-03-26, 2024-11-05.

## 7. Other

- **cel-go:** the module moved to `cel.dev/cel-go` (the `github.com/google/cel-go` path is refused: its go.mod declares the new one); Ometsuke requires `cel.dev/cel-go` v0.33.4 (2026-11-17), checked by Task 14. The API used is `cel.NewEnv(cel.Variable(…))`, `env.Compile`, `env.Program(ast, cel.CostLimit(…), cel.InterruptCheckFrequency(…))`, `prg.ContextEval(ctx, vars)`. Task 14 checked these four against v0.33.4: same signatures.
- **Docker Engine API:** `GET /containers/{id}/json` ("Inspect a container"), <https://docs.docker.com/reference/api/engine/version/v1.45.yaml>. Docker resolves the 31-character prefix Tetragon reports: run on the lab VM on 2026-11-25 (Docker 26.1.5, API 1.45) by Task 5's `TestLabPrefix` (`internal/adapter/docker/lab_test.go`). It resolves a container's name before an ID prefix (run the same day: a second container named after the first one's 31-character prefix answered for it), so the adapter checks that the answer's `Id` starts with the prefix asked for.
- **Go:** `net/http.CrossOriginProtection` (Go 1.25 and later) rejects unsafe-method requests whose `Sec-Fetch-Site` or `Origin` say they come from another origin.
- **TracingPolicy schema:** `pkg/tracingpolicy/schemas/tracingpolicy-cilium.io.json` exists at tag `v1.8.0` (517,880 bytes). The earlier lab validation used the copy at `main@262aef5`; Task 8 embeds the file of the tag.
