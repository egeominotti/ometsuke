---
name: ometsuke-architecture-and-api
description: Use when adding or modifying Go domain logic, application use cases, SQLite migrations, HTTP API endpoints, OpenAPI specs, catalog policies or graphs, or MCP tools in Ometsuke, or when archtest, go generate, or catalog count tests fail.
---

# Ometsuke Architecture, Storage, API and MCP

## Overview

Ometsuke enforces strict clean architecture, a 300-line ceiling on every hand-written file, single-source code generation, and atomic SQLite transitions. Verify layer boundaries, codegen cleanliness, and cross-suite catalog counts whenever you extend the backend.

## Layer Boundaries (enforced by `internal/archtest`)

| Layer | Allowed imports | Forbidden imports |
|---|---|---|
| `internal/domain/*` | Go stdlib, other `internal/domain/*` | `internal/app/*`, `internal/adapter/*`, `bootstrap`, third-party |
| `internal/app/*` | stdlib, `domain/*`, `app/*` | `adapter/*`, `bootstrap`, third-party |
| `internal/adapter/<x>/*` | stdlib, `domain/*`, `app/*`, `adapter/shared/*`, own subtree, third-party | Any sibling `internal/adapter/<y>` — **even in `*_test.go`** |

Split any file approaching 260 lines before it crosses 300. In `httpapi/*_test.go`, use lightweight in-package stubs rather than importing `adapter/sqlite` or `adapter/catalog`.

## Single-Source Generation Pipeline

1. Edit wire contracts only under `api/openapi/` (never edit `api/openapi.yaml`, `api.gen.go`, or `web/src/api/generated/schema.d.ts`).
2. Run `go generate ./...` from repository root.
3. Run `cd web && bun run --bun generate`.
4. Confirm a second run of both commands produces zero `git diff`.

## SQLite & Concurrency Invariants

- **Never rely on read-then-write without an atomic `WHERE` guard.** Every single-use or terminal state transition MUST use SQLite Compare-And-Swap (`WHERE id = ? AND status = 'pending_second_seal'` or `WHERE id = ? AND (max_uses = 0 OR uses_count < max_uses) AND revoked_at IS NULL AND expires_at > ?`) and inspect `RowsAffected()`.
- Map CAS state conflicts to `errs.ErrConflict` (`HTTP 409`) and verify with a `go test -race` multi-goroutine test.
- SQLite ledger queries (`viewer.Entries`) return rows **newest-first (`DESC`)**; any correlation or parent/child aggregation MUST be order-independent (e.g., two-pass discovery + roll-up).
- Number new migrations sequentially under `internal/adapter/sqlite/migrations/` (`0029_*.sql`, etc.).

## Untrusted Data & Read-Only MCP

- Sanitize every process path, argument, env var, hostname, or container name before returning it or feeding it to an LLM.
- MCP tools in `internal/adapter/mcp/` default to strictly read-only (`26 read-only + 2 non-binding proposals`). Never add an MCP tool that enforces policies, kills/freezes processes, or cosigns Four-Eyes seals.

## Catalog & Tool Count Sync Checklist

Whenever you add a curated policy (`policies/`), starter pack (`packs.go`), decision graph (`graphs/catalog/`), or MCP tool (`internal/adapter/mcp/protocol/tools.go`), update every count assertion in the same change:

- `internal/adapter/catalog/catalog_test.go`
- `internal/integration/catalog_policies_test.go` and `catalog_graphs_test.go`
- `internal/adapter/mcp/server_test.go`
- `e2e/fleet_auth_test.go` and `e2e/mcp_test.go`
- `web/e2e/fleet-catalog-actions.spec.ts`
- `site/scripts/generate.test.ts` and `.agents/harness.json`

## Verification

Run `./scripts/agent-harness.sh go` (or `go test -race -count=1 ./internal/archtest/... ./internal/integration/... ./e2e/...`). Check `gofmt -l .` and `go fix -diff ./...` are empty.
