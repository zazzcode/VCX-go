# 002c-notifications, part 1 — reading and scope

*Sections 1 to 3 of the specification's [index](README.md).*

## 1. Required Reading For The Implementor

Read these before opening an editor. Required reading is section-pinned context, not a license to load the whole repo.

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [The service specification](../../project/services/notifications.md) — all of it: the contract. This specification never restates it.
- Its rows in the port map (`.zazz/project/port-map/notifications.md`) — the file and function of every sink and counterpart.
- [`implementation-plan.md`](../../project/implementation-plan.md) §4 — ownership, order of work, what done means.
- [service communication](../../architecture/service-communication.md) §3–7, §10; [data architecture](../../architecture/data-architecture.md) §4, §8.
- [`security-model.md`](../../architecture/security-model.md) §4–§6; [`testing-strategy.md`](../../architecture/testing-strategy.md) §2; [ADR-012](../../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md).

### 1.c Prior Specifications In This Delivery Effort

- [`001-foundation`](../../specifications/001-foundation/README.md) — §4 (decisions, D-13 the commands) and §13 (what Step 1 changed).

### 1.d Standards

None adopted: this repository has no `.zazz/standards/` and no `index.yaml`. The conventions that stand in for standards apply to this specification's scope:

| Source | What it governs here |
| --- | --- |
| [`AGENTS.md`](../../../AGENTS.md) "Invariants" and "Go in this repository" | The fourteen invariants; modules, `GOWORK=off`, tools, lint, size |
| [`repository-layout.md`](../../architecture/repository-layout.md) §4 | Go conventions: formatting, packages, `context.Context`, neutral names, the sink marker, commits |
| [`security-model.md`](../../architecture/security-model.md) §3–§6 | Safety rails, the functional baseline, how a flaw is added, the HTTP-sink rule |

**Verification step before writing code:** read the three against the file list in §3. If a convention there conflicts with this specification, stop and surface it to the Deliverable Owner.

### 1.e Existing Code References

- Step 1's pattern (`ListAnnouncements`) — the shape every new RPC, handler, store method and test copies.
- `internal/labtest` — the harness: start the service alone, the `gateway` and `tool` clients, the restart hook.
- `internal/rpcauth`, `internal/labnet` — the hardened interceptors and the guarded client every counterpart uses.

### 1.f Project Orientation

- [`AGENTS.md`](../../../AGENTS.md) — branch scope discipline, shared-file coordination, the invariants, Go in this repository, repository commands, local artifacts.
- [`.zazz/project/implementation-plan.md`](../../project/implementation-plan.md) — §4 (Step 2).

---

## 2. Invariants

These are load-bearing and must hold verbatim. Restate them in the PR body.

### INVARIANT 1 — A flaw is never fixed

Never "fix" a vulnerable operation. A test that proves a flaw stopped being exploitable is a regression: restore the flaw, do not weaken the test.

### INVARIANT 2 — A pin is never upgraded

Never upgrade or remove a vulnerable dependency pin. A shared module requires the oldest version any service pins, never a newer one.

### INVARIANT 3 — A counterpart is a scoped claim, on the identical payload

Every vulnerable operation has a protected counterpart that receives the identical payload and stays inert; a setting has its hardened value, proven by a test. "This pattern defeats this flaw for identical input" — never "secure in general".

### INVARIANT 4 — Safety rails stay

Every listener binds `127.0.0.1`; fake data only; harmless markers (`42`, `zazzles-lab-marker`); no real credentials or files; no telemetry; every outbound request goes through `internal/labnet`, and its record holds only loopback at stop.

### INVARIANT 5 — Services never call each other

The gateway talks to every service. No service module requires another service module, and only the gateway holds generated clients.

### INVARIANT 6 — Names stay neutral

Identifiers, files, packages and RPCs describe the feature, never the flaw. The marker comment on the sink line (`// SQL-003 / CWE-89: …`) is the one place a flaw is named.

### INVARIANT 7 — Generated ground truth and generated code are written by command

Never hand-edit `tests/expected-*.json`, the protos' generated code or gqlgen's; regenerate in the same commit as the change that justifies it.

### INVARIANT 8 — A builder writes only what it owns

`notifications`'s builder writes only the paths of §3; everything shared is the lead's, and the shared changes it may make are made by command only.

### INVARIANT 9 — A `GRPC` counterpart is code that runs

A `GRPC` scenario's counterpart is an interceptor or a server option, never a comment, and its test proves it.

### INVARIANT 10 — HTTP response sinks are the gateway's

A sink that writes the HTTP response is in the gateway; a scenario kept in a service across that boundary is named as such in its specification.

---

## 3. Scope

### Approved Review Shape

This specification is approved for one PR, a sibling of the other three Step 2 PRs. Implementation must follow this review shape. If implementation surfaces a need to split, stack, combine, or treat the work as a large exception differently than described here, stop for Deliverable Owner sign-off, update the affected specification sections in place, and record the change in §13 before continuing.

**Rationale.** The service is built and tested alone, so its PR can be reviewed alone: its scenarios, counterparts, safe operations and tests are all inside its module. Sibling PRs share no file; the lead merges the four catalogue fragments in Step 3.

**Review units owned by this specification.**

- The `notifications` PR — every scenario of §6 with its marker, test, documentation module and catalogue entry; evidence: AC1–ACn with exit codes, the counts, the regression checks.

### Strict Scope Constraint

Every file modification lives under `notifications/`, `proto/notifications/`, `postman/notifications/`, `docs/vulnerabilities/{access,crypto,deser,grpc,inject,os,res,shared,ssrf,tls,xss}/`, this specification, and `.zazz/ephemeral/`. If implementation surfaces a need to modify outside this scope, stop and surface to the Deliverable Owner.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `notifications/` | New / Modified | Handlers, store (SQLite), deliveries, sealing, tests |
| `notifications/deploy/` | New | `TLS-002`'s fake authority, key and certificate |
| `proto/notifications/v1/` | Modified | Every RPC; generated code by command |
| `postman/notifications/` | New | Functional requests |
| `notifications/go.mod`, `go.sum` | Modified (by command) | `expr-lang/expr` |
| `docs/vulnerabilities/{access,crypto,deser,grpc,inject,os,res,shared,ssrf,tls,xss}/<ID>.md` | New | One documentation module per scenario of §6.1 |
| `.zazz/specifications/002c-notifications/` | Modified | The revision; the change log |
| `.zazz/ephemeral/002c-notifications-catalogue.json` | New (ignored) | Catalogue entries, merged by the lead in Step 3 |

### Out Of Scope

- A delivery queue, retries beyond `SHARED-003`'s, real email or SMS, writing the announcement page's HTTP response (the gateway's), anything that only matters for an application that stays up.
- Everything the lead owns: `internal/`, `proto/common/`, `gql/`, `catalog/`, `tests/`, `tools/`, the root `go.mod`, CI, `AGENTS.md`; `proto/`'s other directories.
