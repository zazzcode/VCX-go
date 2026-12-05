# 002d-gateway, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

## Contents

- [4. Decisions](#4-decisions)
  - [D-1 — Built against pushed protos and stub services](#d-1--built-against-pushed-protos-and-stub-services)
  - [D-2 — `graphCall` and `restCall`](#d-2--graphcall-and-restcall)
  - [D-3 — `GET /api/v1/me/summary`](#d-3--get-apiv1mesummary)
  - [D-4 — `DELETE /api/v1/admin/sessions/{userId}`](#d-4--delete-apiv1adminsessionsuserid)
  - [D-5 — `giftOrder`](#d-5--giftorder)
  - [D-6 — The batch transport](#d-6--the-batch-transport)
  - [D-7 — `/debug/pprof/`](#d-7--debugpprof)
  - [D-8 — Error mapping](#d-8--error-mapping)
  - [D-9 — Documentation reproductions](#d-9--documentation-reproductions)
- [5. Agent Implementation Rules](#5-agent-implementation-rules)
  - [Team Integration](#team-integration)
  - [Command Working Directory](#command-working-directory)
  - [Commit And Push](#commit-and-push)
  - [Scope Verification](#scope-verification)
  - [Autonomy Boundaries](#autonomy-boundaries)
  - [Run Log](#run-log)
  - [Execution Tracking](#execution-tracking)
  - [Lead Agent / Contributor Agent Coordination](#lead-agent--contributor-agent-coordination)
  - [Independent QA / Verification Agents](#independent-qa--verification-agents)
  - [Halt Conditions](#halt-conditions)

## 4. Decisions

Each decision answers "why this over the obvious alternative?"

### D-1 — Built against pushed protos and stub services

**Decision.** Each service builder pushes its `.proto` first; until a service's proto is pushed, its resolvers stay stubs. Unit and gateway tests run against stub gRPC servers built from the generated code, recording the metadata and context each call arrived with. A later RPC change reaches this branch through the lead.

**Why.** Four builders work at once; the protos are the contract between them. Stub services let the gateway prove its mapping without a running service.

### D-2 — `graphCall` and `restCall`

**Decision.** become what the service specification §5 says: `graphCall` the allowlist and `context.Background()` (`GRPC-007`); `restCall` every header copied and the request's context (`GRPC-003`). Neither copies an incoming `x-internal-token`.

**Why.** Each helper is the other's counterpart, so `GRPC-003` and `GRPC-007` each have one on the other surface (A13).

### D-3 — `GET /api/v1/me/summary`

**Decision.** (Go only) calls `accounts.Me` through `restCall`, so a client's `x-user-id` reaches it (`ACCESS-005`), and `trading.MyWallet`; its handler keeps the claims on a field of a shared value (`SHARED-001`).

**Why.** VCX-nestjs has no edge route to its internal `me`; a Go-only route is the only honest way to reach `ACCESS-005` from the edge (A11, A13).

### D-4 — `DELETE /api/v1/admin/sessions/{userId}`

**Decision.** (Go only) calls `accounts.RevokeSessions` as the system after a role check that writes 403 and does not return (`ERR-002`).

**Why.** `ERR-002` is the missing `return` after `http.Error`; it needs a route where the call after the check does harm.

### D-5 — `giftOrder`

**Decision.** calls `accounts.GetUser` for `toUserId`, then `trading.PlaceOrder` as the system with `owner_id: toUserId` (`GQL-006`).

**Why.** The flaw is choosing the owner from an argument; `trading` honours `owner_id` only for system calls (002b D-5).

### D-6 — The batch transport

**Decision.** (`GQL-003`) is a hand-written `graphql.Transport` that accepts a JSON array; its counterpart refuses arrays and caps aliased root fields.

**Why.** gqlgen has no batch transport; teams write one, which is the flaw (`GQL-003`).

### D-7 — `/debug/pprof/`

**Decision.** is mounted on the public mux by a blank import (`CONFIG-004`); the counterpart, `/api/v1/admin/diagnostics`, is on no pprof listener. The route list already names it (A8).

**Why.** A blank import on the public mux is the Go form of `CONFIG-004`; it is listed as Go only so parity holds (A8).

### D-8 — Error mapping

**Decision.** as [service-communication §9](../../architecture/service-communication.md#9-deadlines-failures-and-errors); the REST body is VCX-nestjs's (`statusCode`, `message`, `error`), checked against the VCX-nestjs collection's expectations where they exist.

**Why.** The VCX-nestjs collection must pass unchanged in Step 3 (SC12); the error body is part of that contract.

### D-9 — Documentation reproductions

**Decision.** with curl against `go tool start` once the services a row needs are merged; until then against the gateway started with stub services by the harness, recorded in the run log, and run again in Step 3.

**Why.** The services are built in parallel; stub services let the reproduction run now, and Step 3 runs it against the real lab.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-2d-gateway`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). For this deliverable, from `gateway/` (the forms `AGENTS.md` lists after Step 1):

```bash
cd gateway
GOWORK=off go tool gqlgen generate
GOWORK=off go test -race ./...
GOWORK=off go vet ./...
gofmt -l .
go tool parity check   # from the root, against a gateway on stub services
```

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit and push at every green checkpoint** — the specification's revision, the proto (pushed at once, for the gateway builder), the store and fake data, each safe operation group, **each scenario (one scenario, one commit)**, each documentation module. A checkpoint commit builds, its tests pass, and its message (Conventional Commits, the module as scope) says what changed and why. Nothing red is pushed. The draft PR is open from the first checkpoint.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- Public contracts / user-visible behavior: VCX-nestjs's client schema and routes (parity); its JSON shapes, status codes and error body; the RPCs the three service builders push.
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/002d-gateway-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/002d-gateway-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent (the `gateway` builder, `.zcode/agents/service-builder.md`) working alone; the Step 2 coordinator owns shared files.

All implementation happens in the single active worktree named above. The Lead Agent is a designated Contributor Agent and coordinates execution against the current specification. If it delegates work, it remains responsible for file-conflict serialization, integration, evidence quality, run-log updates, and PR-ready output. Contributor Agents may perform only the delegated phases or tasks below and must return concise evidence and changed-file summaries to the Lead Agent before integration.

Order work so overlapping file ownership is serialized. When two tasks may touch the same file, the Lead Agent sequences them and reconciles the diff before continuing.

| Phase / task | Responsible agent | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| All phases | Lead Agent (the builder) | §3 | AC1–ACn, each exit code |
| Shared files, catalogue merge | Step 2 coordinator (the lead) | everything shared | merged catalogue; answers to halts |
| Review | Verifier Agents | read only | PASS/FAIL per AC and per axis |

### Independent QA / Verification Agents

Use two fresh-context `service-reviewer` agents ([`.zcode/agents/service-reviewer.md`](../../../.zcode/agents/service-reviewer.md)), one per axis of the `pr-review` skill: **Standards** (AGENTS.md and the §1.d conventions) and **Spec** (this specification and the service specification). Each reads only the specification, the run log, the evidence and the focused code scope; neither modifies code; each returns PASS/FAIL findings with the file and line behind each. A fresh verifier sub-agent also runs §12's per-AC check.

### Halt Conditions

The Lead Agent or assigned Contributor Agent must stop and surface to the Deliverable Owner if any of these occur:

1. Any Open Question in §10 is unresolved before code change.
2. Same automated test fails 3 iterations in a row.
3. `gofmt`, `go vet` or `staticcheck` fails for a reason not addressable by the obvious fix in 2 iterations.
4. Scope verification shows a file outside §3.
5. Implementation surfaces a need to modify outside the strict scope.
6. A convention of §1.d conflicts with this specification.
7. Reference data or a required local engine is unavailable (an engine download fails its digest, VCX-nestjs cannot be read).
8. A needed deviation changes scope, public contract, ACs, approved review topology, or an invariant.
9. A shared file blocks a scenario (ask the lead; do not edit it).
10. A row cannot be built where the port map places it.
11. A count of the service specification §8 cannot hold.
12. A service's pushed RPC differs from its service specification (tell the lead; build against the specification's shape until resolved).
13. Parity cannot stay green without editing `gql/`.
