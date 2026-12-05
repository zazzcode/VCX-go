# 002b-trading, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

## Contents

- [4. Decisions](#4-decisions)
  - [D-1 — Two pools](#d-1--two-pools)
  - [D-2 — GORM](#d-2--gorm)
  - [D-3 — Money](#d-3--money)
  - [D-4 — Daily limits](#d-4--daily-limits)
  - [D-5 — `giftOrder`](#d-5--giftorder)
  - [D-6 — `WatchOrders`](#d-6--watchorders)
  - [D-7 — `TLS-004`](#d-7--tls-004)
  - [D-8 — Concurrency tests](#d-8--concurrency-tests)
  - [D-9 — Reports and bundles](#d-9--reports-and-bundles)
  - [D-10 — Documentation reproductions](#d-10--documentation-reproductions)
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

### D-1 — Two pools

**Decision.** The main pool for every safe operation; the legacy pool, DSN with `multiStatements=true`, for the seven `SQL` twins only. Each `SQL` write-up says what stacked statements add.

**Why.** `multiStatements=true` lets an injection stack statements; confining it to the twins keeps every safe operation on a pool where that cannot happen. Rejected: one pool with the option on, which weakens the counterparts.

### D-2 — GORM

**Decision.** for `SQL-002` and `SQL-004` and their counterparts, `database/sql` elsewhere ([ADR-010](../../architecture/decisions/ADR-010-gorm-for-sql-002-and-004.md)).

**Why.** Two rows are flaws of ORM misuse and need an ORM ([ADR-010](../../architecture/decisions/ADR-010-gorm-for-sql-002-and-004.md)); everything else stays on `database/sql` so the lab shows both.

### D-3 — Money

**Decision.** in integer minor units (`Decimal` on the wire); `LOGIC-004` is the one `float64` path, and its counterpart parses the decimal string.

**Why.** Integer minor units are the baseline every counterpart relies on; `LOGIC-004` is the one deliberate `float64` path. Rejected: a decimal library, which would hide the flaw.

### D-4 — Daily limits

**Decision.** are a `trading` table; alice, bob and carol have a row, dave and erin none (A14), which is `ERR-001`'s precondition.

**Why.** `ERR-001` needs a user with no row so the ignored `sql.ErrNoRows` leaves zero (A14).

### D-5 — `giftOrder`

**Decision.** is the gateway's flaw: `PlaceOrder` honours `owner_id` only on a call carrying `x-internal-token`, and ignores it otherwise. The functional test proves both.

**Why.** The flaw is the gateway's choice of owner (`GQL-006`); `trading` must make that possible for a system call only, so no client can set an owner directly.

### D-6 — `WatchOrders`

**Decision.** is registered on a server whose stream interceptor chain is empty (`GRPC-002`); every unary call keeps the full chain. The harness's `tool` client proves it.

**Why.** The scenario is a stream left without the interceptors unary calls get (`GRPC-002`); keeping the unary chain intact is its counterpart.

### D-7 — `TLS-004`

**Decision.** this service's caller check accepts any certificate the run's authority signed as the gateway's; the counterpart is `rpcauth.CallerName` on the other two services.

**Why.** The flaw is a missing name check; the counterpart is the same check, running, on the other services (invariant: a `GRPC`/TLS counterpart is code).

### D-8 — Concurrency tests

**Decision.** (`LOGIC-002`, `LOGIC-005`) run ten goroutines against the vulnerable RPC and the counterpart, and assert on the balances afterwards, not on timing.

**Why.** Timing assertions are flaky; balances after the race are deterministic evidence.

### D-9 — Reports and bundles

**Decision.** Files live in the service's temporary directory; `FS-004`'s marker is the repository's `go.mod`; `FS-005`'s zip entry writes `outside-zazzles.txt` beside the reports directory, never outside the test's temporary directory.

**Why.** Markers must never escape the test's temporary directory (safety rails).

### D-10 — Documentation reproductions

**Decision.** as `accounts`' decision 11: `grpcurl` now, curl through the gateway in Step 3.

**Why.** As `accounts`: the gateway is built in parallel.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-2b-trading`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). For this deliverable, from `trading/` (the forms `AGENTS.md` lists after Step 1):

```bash
cd trading
GOWORK=off go test ./...
GOWORK=off go test -tags integration -race ./test/...
GOWORK=off go vet ./...
gofmt -l .
# staticcheck, buf, audit: through the root module's tools, as AGENTS.md lists them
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
- Public contracts / user-visible behavior: the RPCs of the service specification §4–§5, including `PlaceOrder`'s `owner_id` rule (D-5); the fake data.
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/002b-trading-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/002b-trading-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent (the `trading` builder, `.zcode/agents/service-builder.md`) working alone; the Step 2 coordinator owns shared files.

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
