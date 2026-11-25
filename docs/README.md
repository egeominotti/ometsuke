# Ometsuke documentation

Nothing is built yet. These documents say what Ometsuke should be, how it is meant to be put together, and what was learned before designing it. The first three are drafts waiting for the maintainer's review.

| Document | What it answers |
|---|---|
| [product-requirements.md](product-requirements.md) | What problem Ometsuke solves, for whom, what the first prototype must do, and how we will know it works |
| [architecture/](architecture/README.md) | Clean architecture: layers, domain, ports, use cases, adapters, runtime, sources of truth, testing |
| [decision-graph.md](decision-graph.md) | How an event becomes a proposed action: the kinds of step, the file format, the rules |
| [design/](design/README.md) | The design language every screen follows, and the tokens it names |
| [research/](research/README.md) | What Tetragon, eBPF and the two decision models actually do, with sources |

Start with the product requirements. Read the research before stating anything about Tetragon or eBPF.
