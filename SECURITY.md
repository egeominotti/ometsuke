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
- **Requests that change something.** Every method but GET, HEAD and OPTIONS must carry an `Origin` equal to the console's own loopback origin, the run's mutation token in `Ometsuke-Token`, and a JSON body of at most 1 MiB; anything else is refused (403, 415 or 413) before it reaches a handler. A request without `Origin`, as curl or an agent's HTTP client sends it, is refused. The token is new on every start, kept only in memory, written into the page the console is served as (a `<meta>` tag, which the Content-Security-Policy allows), compared in constant time, never logged and never given to the MCP server. This keeps out pages on other origins, form posts, and agents connected through MCP, which have no path to the token. It does not keep out a local program that fetches the console's page itself and copies the token: there is no sign-in, so anything that runs as a local user and can reach the port can act as the operator. Run Ometsuke on a host where you trust the local accounts.
- **No automatic enforcement.** Nothing kills a process, blocks an operation or switches a policy to enforce without a person's seal. Judges, language models and agents have no path to Tetragon, Docker or the audit log.
- **Event text is attacker-controlled.** Command lines, paths and names are shown as text only, with invisible and control characters made visible, and are never followed as instructions.
- **Headers.** Every response carries a strict Content-Security-Policy (own origin only, no inline script or style, no framing), `nosniff`, `no-referrer`, same-origin opener and resource policies, and a Permissions-Policy that denies every device.
- **Data at rest.** A missing data directory is created `0700` (an existing one is left as it is); the database files are `0600`; one instance at a time may use a data directory.
- **Supply chain.** Every GitHub Action is pinned to a commit SHA; CI runs `govulncheck` and `pnpm audit`; releases carry SBOMs, third-party notices and SHA-256 checksums, and build-provenance attestations only while the repository is public (GitHub attests private repositories only on Enterprise Cloud; the release notes say which). See the README, "Verifying a release".

## Out of scope

An attacker with root on the monitored host can forge events and stop the agent; Ometsuke cannot defend against that and says so where it matters. Findings that need the operator to expose the port beyond loopback are out of scope.
