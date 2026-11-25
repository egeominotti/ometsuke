# Ometsuke: screen mockups

The maintainer's rule: **the web interface must look identical to these mockups.** They are the reference for layout, spacing, type, colour, copy and behaviour of every screen. Where the running interface and a mockup differ, the mockup wins, unless the difference is a fix the maintainer approved.

The live canvas is at https://claude.ai/artifact/WLd2RNm2PxqGUwavWH6zeR (private to the maintainer). These files are a copy of its sources, taken on 2026-11-25, so every agent can read them.

| File | Screen |
|---|---|
| `Main.dc.html` | Overview |
| `Events.dc.html` | Events: the ledger and the selected entry |
| `ProcessTree.dc.html` | Process tree of a container |
| `Decisions.dc.html` | Cases waiting and sealed |
| `DecisionDetail.dc.html` | One case: route, gauge, explanation, evidence, seal |
| `Graphs.dc.html` | Decision graphs |
| `Policies.dc.html` | Policies |
| `PolicyDetail.dc.html` | One policy and its proof |
| `ConfirmEnforce.dc.html` | The sealed switch to enforce |
| `Health.dc.html` | Loss by stage, kernel capabilities, the agent |
| `AuditLog.dc.html` | The audit log |
| `Settings.dc.html` | Settings |
| `FirstRun.dc.html` | No agent connected yet |
| `Topbar.dc.html`, `Sidebar.dc.html` | The shell every screen shares |
| `canvas.json` | The canvas index: sizes and order |

**Light theme.** The canvas also holds a light version of every screen. Each is the dark file with its colours swapped for the light values in [../tokens.json](../tokens.json), so only the dark sources are kept here. The interface implements both themes from the tokens, never from hard-coded colours.

**How to read a file.** Each is an HTML page in the canvas's component format: markup inside `<x-dc>`, with sample data built by `renderVals()` in the script at the bottom. The inline styles are the exact values; translate them to the design tokens they correspond to. `/_blob/…` image paths are the logo files in `brand/`. The sample data is invented and is replaced by the API's data.
