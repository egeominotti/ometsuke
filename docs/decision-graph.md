# Ometsuke: the decision graph

**Status:** draft for the maintainer's review. The file format below is a proposal; no parser exists yet.

A decision graph turns an event into either "record and close" or a proposed action. It is a file, kept under version control, that a person can read. The graph decides the route; the judge and the language model only answer the questions it puts to them.

## 1. Why a graph and not an agent

- **It can be read.** Every case shows the route it took and the answer at each step.
- **It is cheap.** Most events leave at a step that only reads the event. A judgment is asked for only when the cheap steps cannot decide.
- **It is hard to steer.** Text from the process being watched can move one probability. It cannot rewrite the route.
- **It can be tested.** Recorded events are replayed through a revision to check that a change does not break cases already understood.

## 2. Kinds of step

| Kind | What answers | Exits |
|---|---|---|
| `read` | A CEL expression over the event and its process | yes, no |
| `judged` | The judge: a probability compared with two thresholds | yes, no, uncertain |
| `investigated` | The language model, given an open question and a bounded set of entries | a finding, then a `judged` or `read` step |
| `check` | Code: for example, the confidence of the route so far | yes, no |
| `action` | Nothing answers. It proposes an action and waits for a seal | approved, rejected |

## 3. The file

```yaml
graph: exec-in-container
revision: 7
judge:
  name: jev
  version: jev-1.13.0
enter:
  when: event.kind == "exec" && process.container != null
start: in-image

steps:
  in-image:
    kind: read
    ask: Is the binary part of the container image?
    expr: container.image.contains(process.binary)
    yes: parent-shell
    no: downloaded

  downloaded:
    kind: judged
    ask: Was it downloaded from the network and then executed?
    proposition: >
      The binary that was executed had been fetched from a network address
      by the same process tree in the previous 60 seconds.
    evidence:
      scope: process-tree
      window: 60s
      max_entries: 40
    no_at: 0.15
    yes_at: 0.85
    yes: called-out
    no: close
    uncertain: look-closer

  called-out:
    kind: read
    ask: Did it open a connection to the outside?
    expr: entries.exists(e, e.kind == "kprobe" && e.function == "tcp_connect")
    yes: confident
    no: propose-kill

  confident:
    kind: check
    ask: Is the route confidence 0.90 or more?
    rule: route_confidence >= 0.90
    yes: propose-isolate
    no: to-a-person

  propose-isolate:
    kind: action
    propose: isolate-container
    needs_seal: true
```

Steps named `close`, `to-a-person`, `look-closer`, `parent-shell` and `propose-kill` are left out here for brevity.

## 4. Rules

- **A graph revision pins its judge and version.** Thresholds mean nothing for another judge or another version. Changing either makes a new revision.
- **Route confidence** is the product of the probabilities of the judged steps on the route. Keep routes short: five steps at 0.9 leave 0.59.
- **Uncertain is a real exit.** Between `no_at` and `yes_at` the graph does not guess. It investigates or goes to a person.
- **Every graph has a way out for the unfamiliar.** An event that fits no branch is recorded, or brought to a person, never dropped.
- **An `action` step never runs by itself.** It opens a case.
- **Evidence is bounded.** Each judged step says which entries go with the question and how many. The judge's context window sets the ceiling.
- **One small graph per kind of event,** not one graph for everything.

## 5. What an expression can see

*Proposed.* The CEL environment exposes:

| Name | What it is |
|---|---|
| `event` | The entry that entered the graph: kind, function or tracepoint, arguments, policy name |
| `process` | Its process: binary, arguments, PID, user, whether it descends from the container's first process |
| `container` | Name, ID, image |
| `entries` | The bounded set of related entries, as chosen by the step's `evidence` |
| `route_confidence` | The confidence of the route so far |

Tetragon evaluates the same expression language in its own event filters, which is why CEL was chosen.

## 6. Replay

Recorded events are kept as files. Replaying them through a graph revision gives, for each event, the route and the answers. This is used to:

- check a new revision against cases whose right answer is known;
- compare two judges on the same events before switching;
- tune `no_at` and `yes_at` from what the judge actually returned.

## 7. From graph to kernel

A branch made only of `read` steps over fields Tetragon can filter (binary, arguments, namespace, capabilities) can be written as a TracingPolicy, so the kernel does the work. This is a later step, and it is limited by Tetragon's own bounds: five selectors per hook, five arguments, three actions per selector, one kind of hook per policy.

## 8. Open questions

- The exact shape of `evidence` and how entries are chosen for a question.
- How an `investigated` step hands its finding to the step after it.
- Whether thresholds are tuned per step by hand, or proposed from replay.
- How `container.image.contains` is answered.
