# Ometsuke: the decision graph

**Status:** draft for the maintainer's review. The file format of section 3 is read by `internal/adapter/graphfile` and its expressions are compiled by `internal/adapter/cel`; the first graph, [`graphs/exec-in-container.yaml`](../graphs/exec-in-container.yaml), is embedded in the `graphs` package. Entries are not walked through it yet, and the `investigated` step is not built (J-7).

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
| `check` | A CEL expression that also reads the confidence of the route so far | yes, no |
| `action` | Nothing answers. It proposes an action and waits for a seal | approved, rejected |

## 3. The file

A graph is one YAML file. Ometsuke reads the graphs built into the binary (`graphs/*.yaml`) and then the directory the operator names; a file there replaces the built-in graph of the same name, and two files of one place that declare the same graph are refused. An unknown key is an error, and so is an expression that does not compile: the graph is refused, naming the file and the step.

The first graph, as shipped:

```yaml
graph: exec-in-container
revision: 1
about: Every program started inside a container enters here. The graph asks the cheap questions first and calls a judgment only when it has to.
judge: {name: jev, version: jev-1.14.0}
enter:
  when: event.kind == "exec" && process.container_id != ""
  settle: 3s
start: writable-path
steps:
  writable-path:
    kind: read
    ask: Was the program started from a directory anyone can write to?
    expr: process.binary.startsWith("/tmp/") || process.binary.startsWith("/dev/shm/") || process.binary.startsWith("/var/tmp/")
    yes: dropped
    no: close
    says: {yes: ran from a writable directory, no: not from a writable directory}
  dropped:
    kind: judged
    ask: Was it put there and then executed by the same session?
    proposition: Within the entries shown, a program was copied or downloaded into a world-writable directory, made executable, and then executed.
    evidence: {scope: process-tree, window: 60s, max_entries: 40}
    no_at: 0.15
    yes_at: 0.85
    yes: called-out
    no: close
    uncertain: to-a-person
    says: {yes: put there and executed, no: not dropped by this session, uncertain: may have been dropped}
  called-out:
    kind: read
    ask: Did it open a connection to the outside?
    expr: entries.exists(e, e.kind == "kprobe" && e.hook == "tcp_connect" && e.binary == process.binary)
    yes: confident
    no: propose-kill
    says: {yes: called out, no: made no connection}
  confident:
    kind: check
    ask: Is the route confidence 0.90 or more?
    expr: route_confidence >= 0.90
    yes: propose-isolate
    no: to-a-person
    says: {yes: confident route, no: not confident enough}
  propose-isolate: {kind: action, ask: Propose to isolate the container, propose: isolate-container}
  propose-kill: {kind: action, ask: Propose to kill the process, propose: kill-process}
  to-a-person: {kind: action, ask: Bring it to a person, propose: review}
```

The keys:

| Key | Meaning |
|---|---|
| `graph`, `revision`, `about` | The name (lower case, digits and `-`), the revision from 1, and a sentence on what the graph is for |
| `judge {name, version}` | The judge the thresholds were tuned on. Required when a step is `judged`; the version must be exact (`-latest` and `-preview` are refused) |
| `enter {when, settle}` | The expression an entry must satisfy to enter, and how long it waits (at most a minute) so that the entries after it exist before it is walked |
| `start`, `steps` | The first step, and the steps by name in the file's order (at most 32). `close` is the exit that records the entry and ends the route |

A step's keys:

| Key | Steps | Meaning |
|---|---|---|
| `kind` | all | `read`, `judged`, `check` or `action` |
| `ask` | all | The question, as a person reads it |
| `expr` | read, check | The CEL expression that answers yes or no (section 5) |
| `proposition`, `evidence {scope, window, max_entries}`, `no_at`, `yes_at` | judged | What the judge puts a probability on; the entries sent with it (`process-tree` or `container`, from 1 s to 1 h before the entry, at most 40); at or under `no_at` is no, at or over `yes_at` yes, between them uncertain |
| `yes`, `no`, `uncertain` | all but action | The step, or `close`, each answer leads to; `uncertain` on judged steps only |
| `propose` | action | `isolate-container`, `kill-process` or `review`. Every action waits for a person's seal; there is no key to say otherwise |
| `says {yes, no, uncertain}` | optional | A few words per answer for the overview, at most 40 characters each |

The graph must have no cycle, every step must be reachable from `start`, and an action must be reachable.

## 4. Rules

- **A graph revision pins its judge and version.** Thresholds mean nothing for another judge or another version. Changing either makes a new revision.
- **Route confidence** is the product of the probabilities of the judged steps on the route. Keep routes short: five steps at 0.9 leave 0.59.
- **Uncertain is a real exit.** Between `no_at` and `yes_at` the graph does not guess. It investigates or goes to a person.
- **Every graph has a way out for the unfamiliar.** An event that fits no branch is recorded, or brought to a person, never dropped.
- **An `action` step never runs by itself.** It opens a case.
- **Evidence is bounded.** Each judged step says which entries go with the question and how many. The judge's context window sets the ceiling.
- **One small graph per kind of event,** not one graph for everything.

## 5. What an expression can see

An expression is CEL (`cel.dev/cel-go`). Everything it reads is read-only data taken from events, bound as values and never parsed as an expression. Each record is a map of string to dyn, so a key a record lacks fails at evaluation, not at compile.

| Name | What it is |
|---|---|
| `event` | The entry that entered the graph: `kind`, `hook` (the function or tracepoint), `args` (a list of text), `policy`, `tags` (a list of text), `action`, `severity` |
| `process` | Its process: `binary`, `args`, `cwd`, `pid`, `uid`, `in_init_tree` (whether it descends from the container's first process), `container_id` |
| `container` | `id`, `name`, `image` |
| `entries` | The related entries, each `kind`, `hook`, `args`, `policy`, `action`, `binary`, `process_args`, `pid` |
| `route_confidence` | The confidence of the route so far, a double |

The bounds, because the facts are attacker-controlled:

- **At compile:** at most 1,024 characters; it must parse and type-check, and its result must be a bool (or dyn, checked when it runs). Of CEL's macros only `has`, `all`, `exists` and `exists_one` are available: none that builds a new list (`map`, `filter`). No extension library is loaded.
- **At evaluation:** a cost limit of 100,000 and the caller's context, cut at 100 ms. A result that is not a bool, a missing key and a cost overrun are errors, never "no": the walk stops and the entry is not decided.
- **The facts:** each text at most 64 KiB, each list of text at most 256 items, at most 128 related entries and 1 MiB of text in all. A fact over a bound is an error, not cut short, so that a cut text never answers differently from the whole one.
- **The 100 ms limit is soft.** The context is checked between iterations of a comprehension, so on a saturated CPU an evaluation was seen to end after about 430 ms; the cost limit is the hard bound. Expressions are written by the operator, never taken from events.

Tetragon compiles the same expression language for its own event filters ([research/tetragon-api.md](research/tetragon-api.md)), which is why CEL was chosen.

## 6. Replay

Recorded events are kept as files. Replaying them through a graph revision gives, for each event, the route and the answers. This is used to:

- check a new revision against cases whose right answer is known;
- compare two judges on the same events before switching;
- tune `no_at` and `yes_at` from what the judge actually returned.

## 7. From graph to kernel

A branch made only of `read` steps over fields Tetragon can filter (binary, arguments, namespace, capabilities) can be written as a TracingPolicy, so the kernel does the work. This is a later step, and it is limited by Tetragon's own bounds: five selectors per hook, five arguments, three actions per selector, one kind of hook per policy.

## 8. Open questions

- How an `investigated` step hands its finding to the step after it.
- Whether thresholds are tuned per step by hand, or proposed from replay. The shipped graph's 0.15 and 0.85 are untuned.
- How "is the binary part of the container image" is answered: no source gives it yet, so the shipped graph asks where the program ran from instead.
