---
name: ometsuke-security-review
description: Use when reviewing pull requests, auditing trust boundaries, adding authentication, cryptography, HTTP/MCP/RPC endpoints, or containment actions, or checking compliance with Ometsuke hard security rules.
---

# Ometsuke Enterprise Security Review

## Overview

Every change to Ometsuke must preserve its non-negotiable security boundaries: zero automatic enforcement, strict loopback/auth/CSRF isolation, cryptographic non-repudiation, prompt-injection defense, and zero secret leakage.

## Mandatory 7-Point Security Audit

| # | Boundary | Concrete check |
|---|---|---|
| 1 | **Zero Auto-Enforce** | Can an AI model, MCP tool, decision graph, or fleet canary rollout kill a process, isolate a container, or set `mode: enforce` without an explicit human seal? Must be **NO** (refuse with `403`). |
| 2 | **Loopback, Host & CSRF** | Are mutating HTTP endpoints protected by `Ometsuke-Token`, strict `Origin` check, and RBAC? Does the server refuse non-loopback bind without auth? |
| 3 | **Cryptographic Seals & CAS** | Does Four-Eyes block case-insensitive self-cosign (`alice` vs `ALICE`), verify Ed25519 / WebAuthn P-256 ASN.1 over `challenge_hex`, and use atomic SQLite CAS (`WHERE status = 'pending_second_seal'`) returning `409` on race? |
| 4 | **Fleet & Reverse RPC Isolation** | Are enrollment tokens consumed via atomic conditional `UPDATE`? Does `Broker.DeliverReply` enforce `pending.nodeID == reply.NodeID` (`NoCrossNodeDelivery`)? Does `Ingest` stamp `e.Node = authenticatedNodeID`? |
| 5 | **Process Safety Rails** | Do `kill-process` and `freeze-process` refuse PID `0`, PID `1`, negative PIDs, and `os.Getpid()`, and require a non-empty audit reason? |
| 6 | **Hostile Event Framing** | Are all kernel/process strings treated as attacker-controlled data, sanitized via `printable()`, screened before LLM calls, and never interpolated into shell commands, SQL, or HTML? |
| 7 | **Secret & Artifact Hygiene** | Are keys/credentials stored `0600`, omitted from logs/JSON responses (`json:"-"`), kept out of git commits, and are Compliance/WORM signatures independently verifiable (`ed25519:`)? |

## CSP & Frontend Security

- No `'unsafe-inline'` in `style-src` or `script-src`; Radix overlays must use `modal={false}`.
- No `dangerouslySetInnerHTML` on attacker-controlled event text.

## Verification Proof Required

Never sign off on a security-sensitive change from code inspection alone:
- Run `./scripts/agent-harness.sh formal` (all 6 TLA+ / TLC specs) when touching state machines, auth, seals, RPC, or audit.
- Run `go test -race -count=1 ./...` and verify independent cryptographic verification of any new signature path.
- Report exact tests run, any unverified assumptions, and residual threat surfaces.
