# 002c-notifications, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

## Contents

- [4. Decisions](#4-decisions)
  - [D-1 — Every outbound request goes through `internal/labnet`](#d-1--every-outbound-request-goes-through-internallabnet)
  - [D-2 — The webhook receiver](#d-2--the-webhook-receiver)
  - [D-3 — `OS-001` and `OS-002`](#d-3--os-001-and-os-002)
  - [D-4 — `SHARED-003` and `GRPC-008` end the process](#d-4--shared-003-and-grpc-008-end-the-process)
  - [D-5 — `CRYPTO-004`](#d-5--crypto-004)
  - [D-6 — `CRYPTO-005`](#d-6--crypto-005)
  - [D-7 — `TLS-002`](#d-7--tls-002)
  - [D-8 — `XSS-001`](#d-8--xss-001)
  - [D-9 — Pins](#d-9--pins)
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

### D-1 — Every outbound request goes through `internal/labnet`

**Decision.** the recorded dialer and resolver; the guarded client for the counterparts. `SSRF-004` is a guard of this service's own that checks one lookup and dials after another; the test's resolver answers differently on the second lookup, with no network.

**Why.** The record is how the lab proves nothing left the machine (SC13); a resolver the test controls proves `SSRF-004` without a network.

### D-2 — The webhook receiver

**Decision.** of every test is a loopback HTTP server on a free port; the fake data's `4010` URLs are rewritten to it by the test's configuration.

**Why.** A free port avoids collisions with a running lab or another builder.

### D-3 — `OS-001` and `OS-002`

**Decision.** run a `notify` helper the test builds into its temporary directory and puts first on `PATH`; markers are files in that directory. No shell, no system binary is touched.

**Why.** The command must really run to prove the injection, and must touch nothing outside the test. Rejected: a real system binary.

### D-4 — `SHARED-003` and `GRPC-008` end the process

**Decision.** The test declares the stop to `labtest`, which restarts the service (B8); every counterpart test proves the service stays up.

**Why.** A fatal error cannot be recovered in-process; the harness's restart hook (B8) lets the rest of the suite continue.

### D-5 — `CRYPTO-004`

**Decision.** this service's internal-token check compares with `==`; the test finds the comparison by its source line and measures a timing difference only as supporting evidence, never as the assertion.

**Why.** Timing measurements are noisy on a shared machine; the source line is deterministic.

### D-6 — `CRYPTO-005`

**Decision.** AES-GCM with a nonce derived from the user's id; two sealed secrets with one nonce, their XOR recovered. The counterpart draws a random nonce.

**Why.** A nonce derived from the id repeats by construction, which is the flaw; a random nonce is the counterpart.

### D-7 — `TLS-002`

**Decision.** the authority, key and certificate under `notifications/deploy/` are fake and made for the lab; the service uses them only when the launcher's material is missing, which the test arranges.

**Why.** The committed material is the flaw; it must be fake and used only as a fallback so a normal run never depends on it.

### D-8 — `XSS-001`

**Decision.** builds the announcement page's bytes here; the gateway writes them (the one HTTP-response row kept in a service, [ADR-011](../../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md)).

**Why.** The one HTTP-response row kept in a service ([ADR-011](../../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md)); naming it keeps the gateway's rule honest.

### D-9 — Pins

**Decision.** `expr-lang/expr` at the version Step 4 confirms (O1); `x/net` below 0.33.0 if Step 4 places it here.

**Why.** The advisory number is unconfirmed (O1); `DESER-002` does not depend on the version.

### D-10 — Documentation reproductions

**Decision.** as `accounts`' decision 11.

**Why.** As `accounts`.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-2c-notifications`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). For this deliverable, from `notifications/` (the forms `AGENTS.md` lists after Step 1):

```bash
cd notifications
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
- Public contracts / user-visible behavior: the RPCs of the service specification §4–§5; the delivery signature `X-VCX-Signature`; the fake data.
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/002c-notifications-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/002c-notifications-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent (the `notifications` builder, `.zcode/agents/service-builder.md`) working alone; the Step 2 coordinator owns shared files.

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
