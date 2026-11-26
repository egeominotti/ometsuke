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
| Real local model | On the guest CPU, Qwen2.5-1.5B-Instruct Q4_K_M with llama.cpp b12776 produced both a structured explanation and a follow-up answer citing the single synthetic entry. The application used the OpenAI Chat Completions protocol and schema mode. [Weights](https://huggingface.co/Qwen/Qwen2.5-1.5B-Instruct-GGUF/tree/91cad51170dc346986eccefdc2dd33a9da36ead9) · [Runtime](https://github.com/ggml-org/llama.cpp/releases/tag/b12776) |
| Provider protocol tests | Separate complete-binary runs opened a case, explained it and answered a cited question through each of the five protocols. Local doubles checked credentials, output and errors independently of the two real inference tests. |
| Installation and demo | The source installer and the installer in the Linux release archive produced a user-local binary. The installed demo reported all 11 embedded events. The upgrade, custom prefix, file conflicts and private temporary ledger were also checked. |

`TestLabLive` passed first with the agent already running and again with restart and screenshots enabled. Its fixture names were reserved before use. It removed its own container, kernel policy and marker. The socket-access test removed its private configuration and runtime drop-in and restored the original root:root 0660 socket.

## Replay and browser validation

The scenario fixture is a synthetic reconstruction of 129 recorded events with preserved ordering and process relationships. The transformer read every source line on the guest, replacing raw event contents with an allowlisted vocabulary and synthetic identifiers. The replay produced one waiting case for `web-frontend` with the expected copy event and a local stub probability of 0.90.

The 300,000-entry WAL run completed at 23,802 entries/s with a 21.4 MB peak WAL and 17.7 ms p99 reads. Neither candidate filter index met the ingest criterion. Detailed measurements and the decision appear in [architecture quality](../architecture/quality.md). With 20,000 publications, the native decision producer peaked at 7.96 µs in the recorded idle measurement. The instrumented build reached 2.588 ms. CI enforces the 1 ms production limit on the native build and checks queue counts, saturation and memory under the race detector.

The HTTP and stdio MCP clients exercised nine read-only tools. The full synthetic journey compared the HTTP and MCP audit records and verified persistence after restart. Chromium exercised case questions, seals, policy monitoring, first-run connection, disabled sources and both themes. Recorded counts apply to the snapshot described by each run; hosted calibration and kernel enforcement are outside these results.

The integrated candidate passed 700 frontend unit tests, all 106 Chromium end-to-end tests and 132 visual and accessibility checks on the guest. An independent iteration repeated the 106 browser tests three times. Against live Tetragon, all nine navigation destinations passed accessibility and 1024-pixel layout checks in dark and light themes. The browser observed the current-minute watch refresh on host activity.

The first integration CI run exposed a screening latency of 12.46 ms for 100,000 already-normalized characters under the race detector, against a 5 ms limit. On the VM, copying only changed spans reduced the same input from 1.57 ms and 106 KB allocated per call to 0.35 ms and zero allocations. The mixed command-line benchmark fell from 1.48 ms to 1.05–1.07 ms. Thirty race-enabled repetitions passed the original limit. A separate comparison covered all Unicode scalar values and 5,000 arbitrary byte strings, including invalid UTF-8, with the same normalized output as before.
