# Ometsuke 0.1.0 lab validation

On 26 November 2026, the test runner reached the Proxmox host over Tailscale and used it as an SSH jump host into QEMU guest 140, `ometsuke-lab`. The guest ran Debian 13, Linux 6.12.118+deb13-amd64 with BTF, Tetragon 1.8.0 and Docker 26.1.5. Build tools were Go 1.27.4, Node 26 and the locked pnpm 12.6.0. Local test snapshots preserved working-tree sources, including uncommitted integration changes, in temporary Git checkouts on the guest.

## Kernel and container observations

| Exercise | Result |
| --- | --- |
| Real Tetragon filter, invalid filter and GetInfo | Passed with the race detector. The response reported version 1.8.0. The accepted and rejected filters were distinguishable at the public API. |
| Real Tetragon metrics and Health | Passed. The page exposed five pipeline stages, the Linux kernel and BTF state. The sampled probes reported process termination available, syscall override missing and multi-attachment available. |
| Two policy fixtures | Both loaded in monitor or monitor-only mode. Hook status, positive and negative counters and cleanup were checked. The real switch to enforce was skipped. |
| Real binary and isolated Docker container | A named container ran a copy of `/usr/bin/true` from a temporary path, using a local image and no network. The binary identified its container by name and opened a waiting case. |
| Human-sealed load in monitor mode | The `ometsuke-lab-enforce` fixture reported enabled and monitor in `tetra tracingpolicy list -o json`. One read of the private marker succeeded and the console showed “Would have killed 1”. |
| Restart during a running session | The live binary passed through reconnecting, regained the agent and reloaded the kept policy in monitor mode. The audit recorded the reconciliation. Health, policy and case screenshots were captured in both themes. |
| Access controls | Root connected with a private 0600 config in `/etc/ometsuke`. The unprivileged `ometsuke` account connected with its primary group on the socket after a runtime systemd drop-in. The initial bare `chgrp` raced with socket creation. The bounded wait in the [operations guide](../operations.md) fixed it. |
| Guided policy setup | The browser generated, schema-validated and loaded all four combinations of file opens or TCP connections and exact path or directory. Each reported one loaded hook in monitor mode, zero matches for an outside control and one event for the matching control. Only temporary test policies were removed. |
| Real hosted model traffic | One authorized DeepSeek Flash call through Ometsuke's Chat Completions adapter in JSON mode answered that a synthetic process exited with status 0 and cited entry 1. The endpoint reported 266 input and 109 output tokens. No real host evidence was sent. The hosted judges were not called. |
| DeepSeek Flash through the console API | The binary opened a case from the three hand-written entries in `hostile-case.jsonl`. A hosted draft cited source evidence. Four questions identified PID 101, named the executable in Italian, named the kernel hook and acknowledged the missing destination IPv4 address. Factual answers cited the matching entry. The four requests took 1.40, 2.05, 2.38 and 4.24 seconds in the verified run. All four answers survived restart. A blank question returned 400. An invalid credential produced upstream 401 and console 502 without adding an answer or sealing the case. |
| Hosted policy assistance | In 2.78 seconds DeepSeek Flash returned four cited claims about a synthetic TCP observation. Ometsuke resolved the suggested target on the guest, yielding an exact executable watch and no kernel changes. The separate opt-in test is `TestDeepSeekPolicyDraftLive`. |
| Local assisted policy | On the live guest, Qwen cited the start of a dedicated test executable and suggested watching its future TCP connections. Chromium opened the suggested draft, validated its exact target and submitted the operator confirmation. Tetragon loaded the monitor hook, counted one loopback connection from that executable and zero from the control executable. The test removed its own policies and verified that the kernel inventory matched its starting state. |
| Runtime judge selection | In separate complete-binary tests, the dashboard selected jev and Liquid AI after process startup. Each matching graph revision called its local protocol double once, and the recorded probability of 0.94 survived restart. These values are synthetic test inputs. |
| Real local model | On the guest CPU, Qwen2.5-1.5B-Instruct Q4_K_M with llama.cpp b12776 produced both a structured explanation and a follow-up answer citing the single synthetic entry. The application used the OpenAI Chat Completions protocol and schema mode. [Weights](https://huggingface.co/Qwen/Qwen2.5-1.5B-Instruct-GGUF/tree/91cad51170dc346986eccefdc2dd33a9da36ead9) · [Runtime](https://github.com/ggml-org/llama.cpp/releases/tag/b12776) |
| Provider protocol tests | Separate complete-binary runs opened a case, explained it and answered a cited question through each of the five protocols. Local doubles checked credentials, output and errors independently of the two real inference tests. |
| Installation and demo | The source installer and the installer in the Linux release archive produced a user-local binary. The installed demo reported all 11 embedded events. The upgrade, custom prefix, file conflicts and private temporary ledger were also checked. |

`TestLabLive` passed first with the agent already running and again with restart and screenshots enabled. Its fixture names were reserved before use. It removed its own container, kernel policy and marker. The socket-access test removed its private configuration and runtime drop-in and restored the original root:root 0660 socket.

## Threat signal to live policy

On the Debian 13 Proxmox guest, `TestLabThreatToProtection` started a private executable under `/var/tmp` and sent a real HTTP request to a loopback listener. Ometsuke correlated its exec and TCP hook, resolved both ledger entries over HTTP and offered a scoped socket response. The test loaded that generated policy through the console API and verified the attached hook in Tetragon v1.8.0. Two requests from the normal system interpreter left its withheld override count at zero. A request from the selected executable succeeded in monitor mode, raised that count and opened the automatic review. A subsequent request still succeeded while the proposal awaited an operator. The profile returned to manual control. The run removed its own two policies and private executable.

With `OMETSUKE_LAB_ALLOW_ENFORCE=private-loopback-client`, the test also issued a separate operator seal for the exact response. The selected client received `EPERM` on a new loopback connection, the unselected client received HTTP 204, and the selected client received HTTP 204 again after its return to watch mode. This run exercised the manual kernel switch independently of autonomous operation.

The same journey passed in Chromium with the real guest, two kernel policies and a local Qwen model. The browser opened both evidence links, received a cited explanation with four local sources, validated and loaded the prepared policy, armed its profile, observed the review and disarmed it. Two control requests left the override count at zero. The selected executable produced one withheld override and zero applied overrides. The test verified the audit entries and removed its temporary policies. A separate complete-binary run asked Qwen thirteen questions across onboarding, the main sections, a selected graph step, a threat and its watch draft. Every answer cited a source present in that response.

To repeat the browser journey on a disposable Linux host, set `OMETSUKE_LAB_BROWSER_PROTECTION=1` and run `bun run --cwd web --bun e2e real-threat-journey.spec.ts --workers=1`. The lab account needs noninteractive access to `systemd-run`, `systemctl` and `tetra`. The test needs a live Tetragon Unix socket and an owner-only Ometsuke configuration for a loopback model. Set `OMETSUKE_LAB_MODEL_CONFIG` to the absolute path of that file and `OMETSUKE_LAB_MODEL_ID` to the expected model ID. The lab defaults are `/run/ometsuke-dashboard-preview/model.env` and `ometsuke-local-qwen`.

## Autonomous investigation on real kernel events

On the Proxmox guest, two distinct private executables contacted a local HTTP service under one directory investigation. The controller linked each execution to its TCP observation, verified an exact monitor and observed a later withheld intervention. DeepSeek Flash received only four process-independent facts. In this run one assessment produced a proposal for operator review. The other reported insufficient evidence and the executable remained monitored. The normal interpreter and both selected clients continued to return HTTP 204. The model usage register showed two hosted assessments. Revocation removed the investigation’s policies.

The same binary and kernel, using a deterministic loopback model, placed both exact executables into operator review. Both could still connect. This control isolates the behavior of the controller from the variability seen with DeepSeek. A proposal remains valid for up to ten minutes and only while the original monitor, agent session and evidence still match.

To repeat without blocking a connection, set `OMETSUKE_LAB_TETRAGON` to the lab socket, `OMETSUKE_LAB_TEST_PROTECTION=1` and run `go test -count=1 -v -run '^TestLabAutonomyReviewsTwoClientsOnOneDelegation$' ./e2e`. For the hosted variant also opt in with `OMETSUKE_TEST_DEEPSEEK=1`, provide `DEEPSEEK_API_KEY` to the test environment and select `TestLabDeepSeekAutonomousSocketProtection`.

## Model accounting and resilience

On the Proxmox guest a real binary saved a model request to SQLite, sent it to a loopback provider and was stopped while the request was in flight. After restart the call appeared as interrupted, with unknown token counts and latency. The provider observed one HTTP request in total. Separate binary tests exercised partial counts, estimated usage, upstream failures, a configured judge and model replacement. The hosted DeepSeek run used hand-written evidence. [Controlled comparison and observed results](defensive-evaluation.md)

An upgrade of the running synthetic preview exposed three layouts of the version 13 accounting table. Migration 14 accepts all three and retains the token provenance. On the existing preview database, two calls still accounted for 724 reported input tokens and 2,412 reported output tokens after the upgrade. Two new successful DeepSeek calls brought the register to 1,448 input and 4,906 output tokens. The same smoke run opened the 17 built-in console routes in both the DeepSeek replay and the live Tetragon service.

## Replay and browser validation

The scenario fixture is a synthetic reconstruction of 129 recorded events with preserved ordering and process relationships. The transformer read every source line on the guest, replacing raw event contents with an allowlisted vocabulary and synthetic identifiers. The replay produced one waiting case for `web-frontend` with the expected copy event and a local stub probability of 0.90.

The 300,000-entry WAL run completed at 23,802 entries/s with a 21.4 MB peak WAL and 17.7 ms p99 reads. Neither candidate filter index met the ingest criterion. Detailed measurements and the decision appear in [architecture quality](../architecture/quality.md). With 20,000 publications, the native decision producer peaked at 7.96 µs in the recorded idle measurement. The instrumented build reached 2.588 ms. CI enforces the 1 ms production limit on the native build and checks queue counts, saturation and memory under the race detector.

The HTTP and stdio MCP clients exercised nine read-only tools. The full synthetic journey compared the HTTP and MCP audit records and verified persistence after restart. Chromium exercised case questions, seals, policy monitoring, first-run connection, disabled sources and both themes. Recorded counts apply to the snapshot described by each run; hosted judge calibration is outside those runs. The scoped socket enforcement test is documented above.

The integrated candidate passed 700 frontend unit tests, all 106 Chromium end-to-end tests and 132 visual and accessibility checks on the guest. An independent iteration repeated the 106 browser tests three times. Against live Tetragon, all nine navigation destinations passed accessibility and 1024-pixel layout checks in dark and light themes. The browser observed the current-minute watch refresh on host activity.

The final console run included Model usage, Autonomous investigation and the exact-executable approval in both themes. All 758 frontend unit tests, 181 visual and accessibility checks and 139 standard complete-binary Chromium tests passed. The opt-in live Qwen and Tetragon browser journey passed separately. The separate 300,000-entry WAL run reached 22,264 entries/s with a 21.7 MB peak WAL and 15.2 ms p99 reads.

The universal help, threat signals and protection profile update passed 745 frontend unit tests, 134 complete-binary Chromium tests and 163 visual and accessibility checks on the Proxmox guest. The live-kernel browser journey above runs separately.

The provider editor, section assistant and directed graph update passed 710 frontend tests, 114 complete-binary Chromium tests and 145 visual and accessibility checks on the guest. The graph interaction test follows a branch by keyboard, opens a terminal proposal, checks narrow-screen navigation and verifies that the installed revision’s questions fit in their nodes.

The first integration CI run exposed a screening latency of 12.46 ms for 100,000 already-normalized characters under the race detector, against a 5 ms limit. On the VM, copying only changed spans reduced the same input from 1.57 ms and 106 KB allocated per call to 0.35 ms and zero allocations. The mixed command-line benchmark fell from 1.48 ms to 1.05–1.07 ms. Thirty race-enabled repetitions passed the original limit. A separate comparison covered all Unicode scalar values and 5,000 arbitrary byte strings, including invalid UTF-8, with the same normalized output as before.

To repeat the hosted case checks, supply `DEEPSEEK_API_KEY` through the test process environment. On the Linux lab guest run `OMETSUKE_TEST_DEEPSEEK=1 go test -count=1 -v -run "^TestDeepSeekFlashLive$" ./e2e`. An opted-in run requests one explanation, four follow-up answers and one authentication rejection. Ordinary CI skips hosted calls.

## Follow-up on the unreleased workload firewall

On 26 November 2026, `TestLabWorkloadEgress` passed in 122.63 seconds on this guest at disposable source revision `4ab8f71`. The systemd client received real socket refusals while another process retained access. The kernel expired an unconfirmed trial during a daemon outage, retained a confirmed revision through a second outage and restored connectivity after local recovery. [Workload firewall verification](../superpowers/plans/2026-11-26-workload-egress.md#guest-verification)

The run used the workload-specific opt-in from a root shell on the guest:

```sh
env -u OMETSUKE_LAB_ALLOW_ENFORCE OMETSUKE_LAB_WORKLOAD_EGRESS=1 \
  OMETSUKE_LAB_ALLOW_EGRESS_ENFORCE=private-loopback-workload \
  go test -count=1 -v -run '^TestLabWorkloadEgress$' ./e2e
```

A follow-up service run lasted 183.26 seconds and exercised replacement of a confirmed revision. The candidate exchanged the allowed and denied IPv4 ports. After the daemon stopped, the candidate expired and the old approved rule took effect on both probes. On restart the API retained the candidate as a draft and returned HTTP 409 on a late confirmation. The service, cgroup and owned pins were absent after cleanup.

## Single-host deployment and recovery checks after v0.1.0

A recovery rehearsal used a disposable directory, an unprivileged account and a network namespace with only loopback. A running binary ingested 11 synthetic events and accepted a provider budget edit. A hot ledger snapshot passed SQLite integrity checking. A separate cold archive restored all 11 API entries, the original audit entry and the committed provider budget of USD 2.50. A fresh operator link returned HTTP 204 and the old token returned HTTP 403. The captured service output contained no operator URL. [Backup and recovery](../backup-recovery.md)

A disposable systemd service using the shipped restrictions served the 11-event replay under the `ometsuke` account. The process had an empty effective capability set and an active seccomp filter. The data directory was 0700, the database and operator URL were 0600, and the URL disappeared on stop. After the temporary process stopped unexpectedly, systemd recorded one restart with a new PID and invocation ID. The API returned HTTP 200 and the operator token rotated. The journal contained neither token and the test unit was removed. [Service configuration](../systemd.md)

The release rehearsal used disposable source snapshot `2d2291f` from the feature working tree based on `0bd9510`. The release script built and checked three archives and four CycloneDX inventories. The backup tests covered live WAL rows, crash recovery with a missing shared-memory file, read-only source preservation, integrity failure, timeout, atomic publication and concurrent attempts to reuse a destination. The standard browser suite passed 146 tests, plus 195 visual and accessibility checks and 781 frontend unit tests.

The separately enabled live Chromium journey passed on disposable source snapshot `0f8e448` with Tetragon and a temporary loopback Qwen process. The browser followed two entries, loaded two monitors and displayed a withheld intervention on the selected executable. The model cited four local facts. The test verified cleanup of both policies.

A packaging regression check ran with a fresh temporary directory. After all three archives passed their checks and the Linux installer completed, the temporary directory was empty. It was also empty after a separate run stopped on a missing input binary.

On the final code snapshot `faf3083`, the Go race suite passed across 61 packages. The separate 300,000-entry test reached 10,676 entries/s with eight readers and a peak WAL of 20.9 MB. The backup regressions rejected a destination on a bind mount of the data tree. When the writer was killed just before SQLite opened its backup reader, the snapshot recovered a committed WAL row and preserved the contents and modification times of both WAL and SHM. A repeat of the full installation drill recovered the same 11 entries, audit and provider setting. The locked frontend build reproduced the embedded files, and all three release archives and four CycloneDX inventories passed their checksum checks.
