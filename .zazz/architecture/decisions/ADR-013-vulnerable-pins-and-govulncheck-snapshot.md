# ADR-013 — Module pins, one service each, snapshotted by `govulncheck` with reachability

**Status:** Accepted as the default of Q6 and Q10, 2026-12-03. The candidates are confirmed in Step 4
**Date:** 2026-12-03

## Context

VCX-nestjs pins eight npm packages at vulnerable versions, one workspace each, snapshotted by `pnpm audit`, and writes its reachability statements by hand. Three of its pins exist because a scenario needs them. In Go, every scenario is a flaw of the application whatever the version, so a pin is a target for the dependency scanner alone. And Go says which vulnerable symbol is reached: `govulncheck` reports it.

## Decision

- One module pinned at a vulnerable version in one service's `go.mod`; a patched version in a sibling where the lab uses the module; never upgraded.
- The snapshot, `tests/expected-audit.json`, is `govulncheck -json` over every module (each with `GOWORK=off`, [ADR-001](ADR-001-go-modules-one-per-service.md)), reduced to one row per module and advisory: the version, the fixed version, and **reachability** — `called` (the vulnerable symbol is called), `imported` (the package is imported, the symbol not called), `required` (the module is required and not imported). At least one row of each.
- Every advisory of a pinned version is in the snapshot, not only the one that made it worth pinning.
- **No toolchain pin** (Q10): every module on the current Go; the standard library's advisories appear in the snapshot as reached and fixed.

### Candidates (proposal §6, read from `vuln.go.dev` on 2026-12-03)

| Module | Advisories | Fixed in | Where |
| --- | --- | --- | --- |
| `google.golang.org/grpc` | GO-2026-4762 (authorization bypass, `:path` without a leading slash); GO-2024-2978 (tokens in a log that prints a context) | 1.79.3; 1.64.1 | One service's server |
| `github.com/golang-jwt/jwt/v4` | GO-2024-3250 (`ParseWithClaims` returns a token beside an error) | 4.5.1 | `accounts`, the legacy guard (`AUTH-002`) |
| `github.com/golang-jwt/jwt/v5` | GO-2025-3553 (memory in header parsing) | 5.2.2 | `accounts`; current in the other three |
| `go.mongodb.org/mongo-driver/v2` | GO-2026-5327 (out-of-bounds read in GSSAPI errors) | 2.4.2 | `accounts`. Never reached: the `imported` or `required` row |
| `golang.org/x/net` | GO-2024-3333 (non-linear parsing in `html`) | 0.33.0 | The service that reads HTML it is given |
| `github.com/microcosm-cc/bluemonday` | GO-2022-0588 (script through a leaked `style` element) | 1.0.16 | A sanitizer that is one `XSS` row's counterpart elsewhere |
| `github.com/expr-lang/expr` | A memory-exhaustion advisory, **number to confirm** with `govulncheck` | to confirm | `notifications`, where `DESER-002` runs |

## Consequences

- Minimum version selection decides what a pin is: a pin is confirmed with `go list -m` in its service before it is snapshotted, and one raised by a sibling dependency moves service or is dropped, with the owner.
- `go tool coverage check` asks for four modules vulnerable in one service and patched in another.
- `go tool audit update` adds advisories freely; one leaves only by name.
- The owner turns off Dependabot security updates before Step 2.
