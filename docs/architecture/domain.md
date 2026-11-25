# Architecture: domain

Pure Go, standard library only. Constructors validate; zero values are not valid entities. Every type below has its rules next to it. Back to the [overview](README.md).

## ledger

- **Entry:** one event: time, node, kind, process reference, hook or tracepoint, arguments, policy, what the kernel did, and the gaps it arrived with.
- **Gap:** what is missing from an entry: truncated arguments, parent not found, read from procfs at startup, process unknown. Derived once, in the mapper, from Tetragon's flags.
- **Severity:** assigned by one domain function from the policy's tags (`severity:<level>`) and the kernel's action. Nothing else decides severity: the API sends it, the UI only displays it.
- **Process and Lineage:** keyed by exec ID, never by PID. Lineage is built from parent exec IDs and tolerates gaps: a missing parent ends the line, it does not fail it.
- **Container:** ID, name, image. Name and image may be unknown.

## decision

- **Thresholds:** `0 ≤ No < Yes ≤ 1`, checked at construction. `Verdict(p)` returns yes, no or uncertain, and is the only place that comparison is made.
- **Graph:** built by `NewGraph`, which rejects unknown step references, cycles, a judged step without thresholds, an action step with exits other than approved and rejected, and a graph without an exit for the unfamiliar. Graph files and replay both go through it.
- **Route:** the steps taken and the answer at each. `Confidence()` is the product of judged probabilities.
- **Walk:** the traversal algorithm, as a domain service over an `Oracle` that answers one step at a time. Live evaluation and replay share it.

```go
// Oracle answers a single step. The application implements it with the judge, the expression engine and the explainer.
type Oracle interface {
    Read(ctx context.Context, s ReadStep, f Facts) (bool, error)
    Judge(ctx context.Context, s JudgedStep, f Facts) (Judgment, error)
    Investigate(ctx context.Context, s InvestigatedStep, f Facts) (Finding, error)
}

func Walk(ctx context.Context, g Graph, f Facts, o Oracle) (Route, Outcome, error)
```

The graph's file format and its rules are in [../decision-graph.md](../decision-graph.md).

## casework

- **Case:** opened only by an action step's outcome. States: open, sealed approved, sealed rejected. No other transitions.
- **Seal:** operator, time, verdict, reason. The reason may not be empty. `Case.Seal(s)` returns the audit record it produces.
- **Explanation:** text plus references. `NewExplanation` rejects a reference to an entry that is not part of the case. Text from a model that cites nothing is accepted only as an answer to a question, and is labelled so.

## policy

- **Mode:** watch, enforce, watch-only. **Standing:** mirrors Tetragon's states, including partly attached and load error.
- **Proof:** the steps that must hold before enforcing: schema valid, loaded, every hook attached or deliberately ignored, matching cases matched, non-matching did not.
- **ModeChange:** built from a policy, a target mode, a seal and the name typed to confirm. It is refused if the name differs, or if switching to enforce while the proof is incomplete. It returns the audit record.

## audit, disclosure, budget

- **audit.Record:** actor, time, action, target, verdict, reason. Produced by domain methods, never assembled by a use case.
- **audit.Actor:** an operator, an agent, or Ometsuke itself. Only an operator can produce a seal; a seal built for any other actor is refused at construction, so no interface can let an agent approve anything.
- **disclosure:** the redaction rules and the function that applies them. Anything sent to a judge or a model passes through it.
- **budget:** a daily cap and what has been spent. `Reserve(cost)` fails when the cap would be passed.

## errors

The domain defines a small set of errors: not found, invalid, conflict, seal required, budget exhausted. Use cases wrap them with context and never invent new kinds; [runtime.md](runtime.md) says how they reach the screen.
