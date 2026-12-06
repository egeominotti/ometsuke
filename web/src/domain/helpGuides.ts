interface PageGuide {
  title: string
  guide: string
  prompts: [string, string]
}

export const HELP = {
  alerts: {
    title: 'Alert', guide: 'Open an alert’s ledger entries to investigate its evidence. Check each channel’s delivery status and attempt count. In Notification channels, operators can configure webhook, email and Telegram delivery.',
    prompts: ['Which alerts are awaiting delivery?', 'Where can I check the evidence for an alert?'],
  },
  threats: {
    title: 'Threats', guide: 'Inspect a finding and follow its linked evidence. Check whether the observations support a targeted watch before reviewing any suggested policy.',
    prompts: ['What evidence supports this finding?', 'How can I monitor this activity with a targeted watch?'],
  },
  overview: {
    title: 'Overview', guide: 'Choose a watch window to compare recent activity. Open a case awaiting review to read its evidence, or open Events to inspect individual records.',
    prompts: ['How should I choose a watch window?', 'Which recent activity warrants a closer look?'],
  },
  events: {
    title: 'Events', guide: 'Filter the ledger by kind, policy or severity. Select a row for its evidence and collection limits. Pause live updates to keep the current rows in view.',
    prompts: ['What does the selected event establish?', 'Which filter would narrow this investigation?'],
  },
  tree: {
    title: 'Process tree', guide: 'Choose a container and select a process. Follow its parents to see what started it, then use the recorded events to check what it did.',
    prompts: ['What can the selected process tell me about its parent?', 'Where are there gaps in the recorded lineage?'],
  },
  graphs: {
    title: 'Decision graphs', guide: 'Select a graph and follow its labeled branches from the starting step. Select a judgment to read its question and thresholds. A recorded path links to its case.',
    prompts: ['What makes a judgment uncertain?', 'How do I compare a recorded path with the other branches?'],
  },
  decisions: {
    title: 'Decisions', guide: 'Open a case awaiting review to inspect the proposal and its supporting ledger entries. Completed reviews record the operator’s decision and reason.',
    prompts: ['Which cases are waiting for review?', 'What evidence should I check before recording a decision?'],
  },
  case: {
    title: 'Case review', guide: 'Follow this case’s decision path and open the referenced ledger entries. Compare the proposed action with the evidence before recording your decision and reason.',
    prompts: ['What evidence supports the proposal in this case?', 'Which parts of this case remain uncertain?'],
  },
  autonomy: {
    title: 'Autonomous investigation', guide: 'Choose a directory where programs should never connect to sockets. Review the monitor evidence and model assessment for each executable. An operator must type its exact path and record a reason before the kernel blocks connections.',
    prompts: ['What evidence should I check before approving a block for an executable?', 'How do I revoke this delegation and verify cleanup?'],
  },
  egress: {
    title: 'Firewall', guide: 'Choose a workload to review its TCP destinations. Check the observation window, missing evidence and timed exceptions before sealing a trial. Confirm the trial separately to keep enforcement active.',
    prompts: ['What should I review before a trial?', 'Where can I check a workload change?'],
  },
  protection: {
    title: 'Protection mode', guide: 'Review the monitored policy, its selectors, enforcement effect and trigger. Automatic protection needs an operator confirmation. You can return the profile to manual control from this page.',
    prompts: ['What should I check before activating automatic protection?', 'How do I return this policy to monitoring?'],
  },
  policies: {
    title: 'Policies', guide: 'Open a policy to check its mode and recorded activity. Use Suggest a watch policy for an evidence-based draft, or start a watch policy from the setup form.',
    prompts: ['Which policies are watching activity on this host?', 'What should I compare before reviewing a mode change?'],
  },
  policy: {
    title: 'Policy details', guide: 'Check the policy’s current mode, recorded activity and saved definition. Its mode change has a separate confirmation screen.',
    prompts: ['What does this policy currently observe?', 'What evidence is available for reviewing this policy?'],
  },
  load: {
    title: 'Load a policy', guide: 'Validate the definition and review any reported field errors. Check the resulting policy and affected activity before choosing to load it in watch mode.',
    prompts: ['How do I investigate a policy validation error?', 'What should I verify before loading a policy in watch mode?'],
  },
  guided: {
    title: 'Guided policy setup', guide: 'Choose the activity, match and absolute path, then name the policy. Review the generated definition and validation result before loading it in watch mode.',
    prompts: ['When should I use an exact path match?', 'What should I check in the generated policy before loading it?'],
  },
  enforce: {
    title: 'Confirm enforcement', guide: 'Read the proposed effect, matching activity and warnings. To confirm the change, enter the policy name and a reason. You can keep watching while you investigate.',
    prompts: ['What should I review before switching this policy to enforce?', 'How can I check the likely impact on running programs?'],
  },
  watch: {
    title: 'Return to watch mode', guide: 'Read the effect of the change and check the policy name. Enter a reason and confirm only when you are ready to return this policy to observing activity.',
    prompts: ['What changes when this policy returns to watch mode?', 'Where will the mode change be recorded?'],
  },
  health: {
    title: 'Health', guide: 'Inspect event loss by collection stage, the agent connection and kernel capabilities. Compare missing records with the reported collection gaps.',
    prompts: ['Where might this host be losing events?', 'How should I interpret a gap in collection?'],
  },
  audit: {
    title: 'Audit log', guide: 'Read entries from newest to oldest. Check the actor, change and reason, then follow any link to the related case or policy.',
    prompts: ['Which kinds of changes appear in the audit log?', 'How can I trace a decision back to its case?'],
  },
  usage: {
    title: 'Model usage', guide: 'Choose a UTC date range. Compare provider-reported tokens with local estimates and check which calls lack counts. AI help summarizes all providers and operations in the selected period.',
    prompts: ['Which operations account for the most tokens in this period?', 'How do missing token counts affect the cost estimate?'],
  },
  settings: {
    title: 'Settings', guide: 'Review service connections, judgment thresholds, access and retention. Open Model providers to configure the language model, decision judges and daily budget.',
    prompts: ['How does the daily budget affect judgments?', 'Where can I check which services are configured?'],
  },
  providers: {
    title: 'Model providers', guide: 'Choose a provider and model, verify the endpoint and set its credential. Review the decision judge and daily limit before saving. Keep API keys in the credential fields.',
    prompts: ['When does a new endpoint require new credentials?', 'What happens when the daily budget runs out?'],
  },
  onboarding: {
    title: 'Connect to Tetragon', guide: 'Confirm that Tetragon is running and the Ometsuke account can open its local socket. Enter the socket address and connect. Use the replay guide to explore a recorded ledger.',
    prompts: ['How do I check access to the Tetragon socket?', 'How can I try the console with recorded events?'],
  },
  replay: {
    title: 'Replay guide', guide: 'Run ometsuke demo in a terminal on the host and open its printed link. Select an event, then follow its process to see the recorded history.',
    prompts: ['What can I explore in the recorded demo?', 'How do I switch from a demo to the local Tetragon socket?'],
  },
  navigation: {
    title: 'Console navigation', guide: 'Open Overview for recent activity, Events for individual records or Decisions for cases awaiting review. Health shows whether events are reaching the console.',
    prompts: ['Where should I start investigating an event?', 'Where can I find the history of an operator decision?'],
  },
  assistant: {
    title: 'Using the assistant', guide: 'Use the question field on this page for the selected section. Follow the numbered sources to verify an answer. A suggested policy opens for review before it can be loaded.',
    prompts: ['How can I verify an answer against its sources?', 'What happens when I review a suggested policy?'],
  },
  kernelLive: {
    title: 'Kernel live', guide: 'Inspect live Ring 0 kernel threads, Ring 3 processes, loaded modules and active Tetragon eBPF bridges. Click any process node to inspect its lineage or jump straight into Memory forensics.',
    prompts: ['Which user-space processes are firing eBPF hooks right now?', 'How do I inspect a container process across Ring 3 and Ring 0?'],
  },
  firewallLive: {
    title: 'Firewall live', guide: 'Follow live connections from workloads through the eBPF firewall verdict gate to classified destinations (IMDS, C2/Stratum, SSH lateral, external, loopback). Inspect Listening ports to spot exposed bindings.',
    prompts: ['Which outbound flows are flagged or blocked?', 'How do I turn an observed flow into an egress allowlist rule?'],
  },
  memory: {
    title: 'Memory forensics', guide: 'Inspect live virtual memory areas (VMAs), RAM composition, executable SHA-256, open FDs and Linux namespaces per PID without reading raw process memory. Investigate RWX pages and fileless memfd mappings first.',
    prompts: ['Why are RWX pages and fileless memfd regions high risk?', 'How do I check if a container shares host namespaces?'],
  },
  forensics: {
    title: 'DFIR sweep', guide: 'Review host kernel taint flags, hidden-PID cross-view checks, persistence vectors, SUID/GTFOBins binaries and custom IOC hunts. Export sealed JSON, Markdown, STIX 2.1 or SARIF reports for incident response.',
    prompts: ['What does a non-zero Linux kernel taint mask mean?', 'How do I hunt a custom IP, SHA-256 or path indicator across the host?'],
  },
  hardening: {
    title: 'Kernel hardening', guide: 'Audit live CIS/KSPP sysctl and LSM posture on the host and review the 24 monitor-first kernel hardening TracingPolicies. Load controls in watch mode first and verify them before any enforcement.',
    prompts: ['Which host sysctl controls are currently exposed?', 'Which kernel hardening policies should I load first in watch mode?'],
  },
  timeline: {
    title: 'Incident timeline', guide: 'Follow chronologically correlated detections grouped into MITRE ATT&CK kill chains per workload. Export the timeline in Markdown or JSON for handoff.',
    prompts: ['Which kill-chain stages were observed on this host?', 'How do I pivot from a timeline step to its raw ledger evidence?'],
  },
  graphCatalog: {
    title: 'Graph catalog', guide: 'Browse the curated CEL decision graphs, inspect their MITRE coverage and required TracingPolicies, and open any template in the Graph editor or Compare view.',
    prompts: ['Which decision graph matches my loaded TracingPolicies?', 'How do I compare a new graph revision on recorded events?'],
  },
  graphCompare: {
    title: 'Compare decision graphs', guide: 'Replay two decision graph revisions against the same recorded events and compare verdicts, uncertain calls and escalations side by side before activating a new version.',
    prompts: ['Which events changed verdict between these two graph revisions?', 'Why did a step become uncertain during replay?'],
  },
  graphEditor: {
    title: 'Graph editor', guide: 'Author or adjust a CEL decision graph, validate every condition and branch target against the schema, and preview replay impact before saving.',
    prompts: ['How do I validate CEL expressions before saving a graph?', 'What happens to existing cases when a new graph version is saved?'],
  },
  nodes: {
    title: 'Post-Quantum fleet nodes', guide: 'Inspect enrolled Linux agents, PQ tunnel health, risk scores and cluster topology. Mint time-limited enrollment tokens, run fleet-wide IOC hunts, or scope the console to a remote node over its reverse RPC tunnel.',
    prompts: ['Which fleet nodes have degraded tunnels or high DFIR risk?', 'How do I scope live kernel and memory views to a remote node?'],
  },
  governance: {
    title: 'AI Guard & Governance', guide: 'Review AI coding agents observed in Ring 0, cosign Four-Eyes approvals before high-impact enforcement, inspect lateral movement edges and export signed compliance or GitOps bundles.',
    prompts: ['Which Four-Eyes approvals are waiting for a second operator seal?', 'How do I verify the Ed25519 signature of a compliance WORM export?'],
  },
  actionExecute: {
    title: 'Execute response action', guide: 'Review the target process or container, record an audit reason and provide a cosigned Four-Eyes approval ID when required. Nothing executes automatically without your explicit seal.',
    prompts: ['What is the difference between freezing (SIGSTOP) and terminating a process?', 'Which Four-Eyes subject string is required for this containment action?'],
  },
} satisfies Record<string, PageGuide>

export type GuideKey = keyof typeof HELP
