# Ometsuke documentation

Built and released: the ledger core (v0.0.1) and the web console embedded in the binary (v0.0.2). Overview, Events and Process tree are live; the screens of the later plans are built from the mockups and show "Not available yet" until their backends exist. These documents say what Ometsuke should be, how it is put together, and what was learned before designing it. The project's front page is the [README](../README.md); changes per version are in the [changelog](../CHANGELOG.md).

| Document | What it answers |
|---|---|
| [product-requirements.md](product-requirements.md) | What problem Ometsuke solves, for whom, what the first prototype must do, and how we will know it works |
| [architecture/](architecture/README.md) | Clean architecture: layers, domain, ports, use cases, adapters, runtime, sources of truth, testing |
| [decision-graph.md](decision-graph.md) | How an event becomes a proposed action: the kinds of step, the file format, the rules |
| [design/](design/README.md) | The design language every screen follows, and the tokens it names |
| [design/mockups/](design/mockups/README.md) | **The specification of every screen.** Read a screen's mockup (dark and light) before changing what it shows; the web interface must be identical to it |
| [research/](research/README.md) | What Tetragon, eBPF and the two decision models actually do, with sources |
| [superpowers/plans/](superpowers/plans/README.md) | The roadmap of seven plans, and the detailed plan of each one built so far |
| [screenshots/](screenshots/) | The README's screenshots of the console, both themes |
| [../SECURITY.md](../SECURITY.md), [../CONTRIBUTING.md](../CONTRIBUTING.md) | How to report a vulnerability; how to contribute |

Start with the product requirements. Read the research before stating anything about Tetragon or eBPF.
