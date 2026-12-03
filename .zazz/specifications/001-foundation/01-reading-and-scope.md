# 001-foundation, part 1 — reading and scope

*Sections 1 to 3 of the specification's [index](README.md).*

## 1. Required Reading For The Implementor

Read these before opening an editor. Required reading is section-pinned context, not a license to load the whole repo.

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [`requirements.md`](../../project/requirements.md) — FR-6, FR-7, FR-8.7, FR-8.9, FR-9; NFR-1 to NFR-15.
- [`service-communication.md`](../../architecture/service-communication.md) — all: mTLS, certificates, interceptors, call helpers, deadlines, errors, outbound, startup order.
- [`data-architecture.md`](../../architecture/data-architecture.md) — §1–§4, §8, §10.
- [`api-design.md`](../../architecture/api-design.md) — §4–§7: the one schema, errors, parity, Go-only operations.
- [`repository-layout.md`](../../architecture/repository-layout.md) — all.
- [`testing-strategy.md`](../../architecture/testing-strategy.md) — all.
- ADRs [001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md), [003](../../architecture/decisions/ADR-003-grpc-over-mutual-tls-inside.md), [004](../../architecture/decisions/ADR-004-one-schema-in-the-gateway.md), [005](../../architecture/decisions/ADR-005-ephemeral-stores-and-the-go-launcher.md), [009](../../architecture/decisions/ADR-009-go-only-operations-outside-parity.md), [013](../../architecture/decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md), [014](../../architecture/decisions/ADR-014-one-http-idiom.md).
- The four [service specifications](../../project/services/README.md) — §1–§6, for the RPC names the skeletons and stubs carry.

### 1.c Prior Specifications In This Delivery Effort

- [`000-plan-and-port-map.md`](../../specifications/000-plan-and-port-map/README.md) — §4, §13; and the port map it produced.

### 1.d Standards

None adopted: this repository has no `.zazz/standards/` and no `index.yaml`. The conventions that stand in for standards apply to this specification's scope:

| Source | What it governs here |
| --- | --- |
| [`AGENTS.md`](../../../AGENTS.md) "Invariants" and "Go in this repository" | The fourteen invariants; modules, `GOWORK=off`, tools, lint, size |
| [`repository-layout.md`](../../architecture/repository-layout.md) §4 | Go conventions: formatting, packages, `context.Context`, neutral names, the sink marker, commits |
| [`security-model.md`](../../architecture/security-model.md) §3–§6 | Safety rails, the functional baseline, how a flaw is added, the HTTP-sink rule |

**Verification step before writing code:** read the three against the file list in §3. If a convention there conflicts with this specification, stop and surface it to the Deliverable Owner.

### 1.e Existing Code References

- No Go code exists before this step. VCX-nestjs, read and never written: its `libs/lab-data` (the fake data), its `scripts/` (what the ground-truth tools do), its gateway routes and built schemas (the snapshots), its `001-foundation` specification and change log (what worked and what was corrected).

### 1.f Project Orientation

- [`AGENTS.md`](../../../AGENTS.md) — branch scope discipline, shared-file coordination, the invariants, Go in this repository, repository commands, local artifacts.
- [`.zazz/project/implementation-plan.md`](../../project/implementation-plan.md) — §3 (Step 1).

---

## 2. Invariants

These are load-bearing and must hold verbatim. Restate them in the PR body.

### INVARIANT 1 — No scenario

No marker, no vulnerable line, no catalogue entry but the three retired ones. A setting a later scenario changes (reflection, recovery, timeouts, message limits) is written here in its hardened value.

### INVARIANT 2 — Safety rails stay

Every listener binds `127.0.0.1`; fake data only; harmless markers (`42`, `zazzles-lab-marker`); no real credentials or files; no telemetry; every outbound request goes through `internal/labnet`, and its record holds only loopback at stop.

### INVARIANT 3 — Services never call each other

The gateway talks to every service. No service module requires another service module, and only the gateway holds generated clients.

### INVARIANT 4 — No pin

Every module is at its current version. Step 4 lowers versions in services, never here.

### INVARIANT 5 — Generated ground truth and generated code are written by command

Never hand-edit `tests/expected-*.json`, the protos' generated code or gqlgen's; regenerate in the same commit as the change that justifies it.

### INVARIANT 6 — Never document a command that has not been run

A command enters `AGENTS.md`, `docs/` or a documentation module only after it has been run, with its output read.

---

## 3. Scope

### Approved Review Shape

This specification is approved for one PR. Implementation must follow this review shape. If implementation surfaces a need to split, stack, combine, or treat the work as a large exception differently than described here, stop for Deliverable Owner sign-off, update the affected specification sections in place, and record the change in §13 before continuing.

**Rationale.** The modules, the launcher, the services and the gateway prove each other; a reviewer needs the whole to judge any part. Sibling PRs would each be unprovable alone; a stack would force an order the code does not have.

**Review units owned by this specification.**

- The Step 1 PR — the whole skeleton; evidence: AC1–AC21, each with its command and exit code, grouped by area in the PR body.

### Strict Scope Constraint

Every file modification lives under the paths of the table below. If implementation surfaces a need to modify outside this scope, stop and surface to the Deliverable Owner.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `go.mod`, `go.sum`, `tools/`, `tests/` | New | Root module: the `tool` directives, the lab's tools, repository tests |
| `internal/{labdata,labconfig,labtls,rpcauth,labnet,labtest,launcher}/` | New | Shared modules, each with `go.mod` and unit tests |
| `proto/` | New | `go.mod`, `buf.yaml`, `buf.gen.yaml`, `common/v1/`, a skeleton per service, generated code |
| `accounts/`, `trading/`, `notifications/` | New | `go.mod`, `cmd/<service>/main.go`, server, store, seed, pattern RPC, `test/` |
| `gateway/` | New | `go.mod`, `cmd/gateway/main.go`, gqlgen config and output, clients, call helpers, every operation as a stub, `test/` |
| `gql/` | New | Schema, Go-only lists, VCX-nestjs snapshots |
| `catalog/` | New | Schema with the five new fields; three retired entries |
| `postman/` | New | Environment; an empty collection per service folder |
| `.github/workflows/ci.yml` | New | CI |
| `docs/setup-and-testing.md`, `README.md`, `AGENTS.md` "Repository commands", `SECURITY.md` | New / Modified | Commands, each run before it was written |
| `.zazz/architecture/repository-layout.md` §3 | Modified | Versions, the generator pair, engine sizes and start times, with the date |

### Out Of Scope

- Any scenario; any safe operation beyond each service's pattern RPC.
- Any pin.
- Anything that only matters for an application that stays up.
- Editing VCX-nestjs, except the companion PR of D-12.
