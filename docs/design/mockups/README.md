# Ometsuke: screen mockups

The maintainer's rule: **the web interface must look identical to these mockups.** They are the reference for layout, spacing, type, colour, copy and behaviour of every screen. Where the running interface and a mockup differ, the mockup wins, unless the difference is a fix the maintainer approved.

The original boards came from the maintainer's [private canvas](https://claude.ai/artifact/WLd2RNm2PxqGUwavWH6zeR) on 2026-11-25. The local references incorporate the English copy, section icons, decision marks and model provider settings.

| File | Screen |
|---|---|
| `Main.dc.html` | Overview |
| `Events.dc.html` | Events: the ledger and the selected entry |
| `ProcessTree.dc.html` | Process tree of a container |
| `Decisions.dc.html` | Cases awaiting review and recorded decisions |
| `DecisionDetail.dc.html` | Case details, decision path, probability, evidence and operator decision |
| `Graphs.dc.html` | Decision graphs |
| `Policies.dc.html` | Policies |
| `PolicyDetail.dc.html` | One policy and its proof |
| `ConfirmEnforce.dc.html` | Enforcement confirmation |
| `Health.dc.html` | Loss by stage, kernel capabilities, the agent |
| `AuditLog.dc.html` | The audit log |
| `Settings.dc.html` | Settings |
| `ModelUsage.dc.html` | Provider activity, token sources, costs and calls over a UTC date range |
| `ModelProviders.dc.html` | Model provider settings |
| `Alert.dc.html` | Alert history, linked ledger evidence and notification channel settings |
| `Threats.dc.html` | Threat signals with links to evidence and a watch draft |
| `ExecutableReview.dc.html` | Exact executable, assessed evidence and human confirmation for a proposed socket block |
| `Autonomous.dc.html` | Directory-scoped monitoring and individually approved socket protection |
| `Protection.dc.html` | Manual control and a policy eligible for automatic monitoring |
| `Egress.dc.html` | Firewall, workload identity, outbound TCP evidence and allowlist review |
| `PageHelp.dc.html` | AI help open over Health |
| `Assistant.dc.html` | Contextual assistant, open from Policies |
| `FirstRun.dc.html` | No agent connected yet |
| `Topbar.dc.html`, `Sidebar.dc.html` | The shell every screen shares |
| `*Light.dc.html` | The light version of each file above |
| `canvas.json` | The canvas index: sizes and order |

**Light theme.** Every screen has a light reference named `<Screen>Light.dc.html`. The interface implements both themes using the shared [design tokens](../tokens.json).

**AI help.** Every page has a button in its header. The open panel stays above the current page, including on the first run and while reviewing a policy. It names the current page and offers a local guide. Operators can select a suggested question, edit it and submit it. Selecting a question only fills the field. Escape or Close help returns the keyboard to the button and preserves work on the page. Navigating to a different context clears the previous question and answer.

**How to read a file.** Each is an HTML page in the canvas's component format: markup inside `<x-dc>`, with sample data built by `renderVals()` in the script at the bottom. The inline styles are the exact values; translate them to the design tokens they correspond to. `/_blob/…` image paths are the logo files in `brand/`: `/_blob/ed9324c8e8656dcf4f78001b7873542d` is `brand/ometsuke-mark.svg` and `/_blob/a56677c34d16946b19552f18bbb598a5` is `brand/ometsuke-icon.svg` (checked: the same drawing, serialised with explicit closing tags). The sample data is invented and is replaced by the API's data.
