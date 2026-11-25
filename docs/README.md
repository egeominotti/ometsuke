# Ometsuke documentation

The ledger core is built and released (v0.0.1); the web interface is being built from the mockups. These documents say what Ometsuke should be, how it is put together, and what was learned before designing it.

| Document | What it answers |
|---|---|
| [product-requirements.md](product-requirements.md) | What problem Ometsuke solves, for whom, what the first prototype must do, and how we will know it works |
| [architecture/](architecture/README.md) | Clean architecture: layers, domain, ports, use cases, adapters, runtime, sources of truth, testing |
| [decision-graph.md](decision-graph.md) | How an event becomes a proposed action: the kinds of step, the file format, the rules |
| [design/](design/README.md) | The design language every screen follows, and the tokens it names |
| [design/mockups/](design/mockups/README.md) | **The specification of every screen.** Read a screen's mockup (dark and light) before changing what it shows; the web interface must be identical to it |
| [research/](research/README.md) | What Tetragon, eBPF and the two decision models actually do, with sources |

Start with the product requirements. Read the research before stating anything about Tetragon or eBPF.
