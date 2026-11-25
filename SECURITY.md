# Security policy

## Reporting a vulnerability

Report it privately, never in a public issue, pull request or discussion:

1. Use GitHub's private vulnerability reporting: the repository's **Security** tab, then **Report a vulnerability**.
2. If that is not available to you, write to the maintainer at the address on their GitHub profile and ask for a private channel before sending details.

Say which version you tested (`ometsuke -version`), what an attacker needs (local user, a crafted event, a page in the operator's browser), what they gain, and how to reproduce it. A recording that triggers the problem helps; remove any secrets from it first.

The maintainer acknowledges the report, agrees a disclosure date with you, and publishes the advisory with the fix in a new 0.0.x release, crediting you unless you ask not to be.

## Supported versions

Ometsuke is pre-1.0. Only the latest release receives security fixes; there are no backports.

| Version | Supported |
|---|---|
| 0.0.2 | Yes |
| 0.0.1 | No: upgrade to 0.0.2 |

## Security model in brief

The full model is in [docs/architecture/runtime.md](docs/architecture/runtime.md), section 5.

- **Loopback only, no authentication.** Ometsuke listens on a loopback address and refuses any other at start; a request whose `Host` is not a loopback address or `localhost` is refused with 403, which also defeats DNS rebinding. Anyone who can reach the port is trusted, as with Tetragon's own gRPC API. Never expose it through a proxy, a tunnel or a port forward.
- **Requests that change something.** Every method but GET, HEAD and OPTIONS must carry an `Origin` equal to the console's own loopback origin, this run's mutation token in `Ometsuke-Token`, and one JSON body of at most 1 MiB; anything else is refused (403, 415 or 413) before it reaches a handler, and a request without `Origin`, as curl sends it, is refused too. The token is drawn at every start, kept only in memory, compared in constant time, and leaves the process in one place only: the link Ometsuke prints once to its standard error when it starts, `Open the console: http://<listen>/#k=<token>`. No page, answer or log line carries it. The console reads it from the link's fragment (which a browser never sends to a server), removes it from the address bar, checks with Ometsuke that it is this run's token (`POST /api/v1/session`, which changes nothing), and only then keeps it in the browser's session and local storage for this origin. A link with any other token is refused and replaces nothing, so a page that opens a link of its own cannot take the place of a token that works. What that means:
  - A page on another origin cannot change anything: it can neither send the console's `Origin` nor read the token.
  - An agent limited to the MCP interface has no path to a change: the MCP tools only read, and the token is never given to them.
  - Any process that can read Ometsuke's own output (the terminal, a log file, the journal it is started under) or the browser's profile can act as the operator. There is no sign-in. Keep Ometsuke's standard error where only you can read it, and run it on a host where you trust the local accounts.
- **No automatic enforcement.** Nothing kills a process, blocks an operation or switches a policy to enforce without a person's seal. Judges, language models and agents have no path to Tetragon, Docker or the audit log.
- **Event text is attacker-controlled.** Command lines, paths and names are shown as text only, with invisible and control characters made visible, and are never followed as instructions.
- **Headers.** Every response carries a strict Content-Security-Policy (own origin only, no inline script or style, no framing), `nosniff`, `no-referrer`, same-origin opener and resource policies, and a Permissions-Policy that denies every device.
- **Data at rest.** A missing data directory is created `0700` (an existing one is left as it is); the database files are `0600`; one instance at a time may use a data directory.
- **Supply chain.** Every GitHub Action is pinned to a commit SHA; CI runs `govulncheck` and `pnpm audit`; releases carry SBOMs, third-party notices and SHA-256 checksums, and build-provenance attestations only while the repository is public (GitHub attests private repositories only on Enterprise Cloud; the release notes say which). See the README, "Verifying a release".

## Out of scope

An attacker with root on the monitored host can forge events and stop the agent; Ometsuke cannot defend against that and says so where it matters. Findings that need the operator to expose the port beyond loopback are out of scope.
