# 003-integration, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

## 4. Decisions

Each decision answers "why this over the obvious alternative?"

### D-1 — Every scenario through the gateway

**Decision.** Each row is sent with the request a person would send: its operation, the payload of its Step 2 specification; a `direct` row (`GRPC-002`, `GRPC-006`, `TLS-004`) by the harness's `tool` client; a setting with no operation (`GRPC-001`, `TLS-002`, `TLS-003`, `TLS-005`) by the client its row needs. The counterpart gets the identical payload by the same route.

**Why.** Step 2 proved each service alone; only the gateway proves what a scanner sees from the edge.

### D-2 — Cross-service rows get files of their own

**Decision.** `GRPC-003` → `ACCESS-005`, `GQL-006`, `XSS-002`, `XSS-004`, `ERR-002`, `GQL-007` each in its own file.

**Why.** These rows are why the step exists; mixing them into families would hide a failure.

### D-3 — The VCX-nestjs collection runs unchanged

**Decision.** Copied from VCX-nestjs `main`, commit recorded; run by VCX-go's Newman runner with VCX-nestjs's environment values. A failing request is a parity defect in VCX-go, fixed where it lies, or reported to the owner when it cannot be fixed without breaking a scenario.

**Why.** It is the proposal's headline proof (SC12); editing it would prove nothing.

### D-4 — Collections go to the gateway

**Decision.** One request per scenario with a test script; the `GRPC` and `TLS` rows no HTTP request can show say they are proven by the end-to-end suite.

**Why.** A person reproduces through the gateway; the catalogue rule allows the exception.

### D-5 — Expected findings generated

**Decision.** `go tool scenario update` writes `tests/expected-scanner-findings.json` from the catalogue, `span` on every row, counterparts as `expectedFinding: false`.

**Why.** Hand-written expectations drift (invariant 5).

### D-6 — The launcher's probe of `accounts`

**Decision.** Moves to `TLS-003`'s cleartext listener.

**Why.** The proposal names the launcher's health check as the reason the listener exists; the launcher is the lead's (B5).

### D-7 — Run order

**Decision.** Files that end a service (`SHARED-003`, `GRPC-008`) use the restart hook and never run in parallel with another file.

**Why.** A stopped service would fail unrelated files.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-3-integration`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). From the repository root, with the whole lab:

```bash
GOWORK=off go test -tags e2e ./tests/e2e/...
go tool start &            # then the Newman runner of AGENTS.md
go tool scenario update && go tool scenario check
go tool coverage check && go tool audit check && go tool parity check
```

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit and push at every green checkpoint** — the specification's revision, the merged catalogue, each cross-service file, each family file, the collections, the VCX-nestjs run. A checkpoint commit builds, its tests pass, and its message (Conventional Commits, the module as scope) says what changed and why. Nothing red is pushed. The draft PR is open from the first checkpoint.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- Public contracts / user-visible behavior: the 101 catalogue entries; VCX-nestjs's gateway collection.
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/003-integration-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/003-integration-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent working alone.

All implementation happens in the single active worktree named above. The Lead Agent is a designated Contributor Agent and coordinates execution against the current specification. If it delegates work, it remains responsible for file-conflict serialization, integration, evidence quality, run-log updates, and PR-ready output. Contributor Agents may perform only the delegated phases or tasks below and must return concise evidence and changed-file summaries to the Lead Agent before integration.

Order work so overlapping file ownership is serialized. When two tasks may touch the same file, the Lead Agent sequences them and reconciles the diff before continuing.

| Phase / task | Responsible agent | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| All phases | Lead Agent | §3 | AC1–AC10 |
| Review | Verifier Agents | read only | PASS/FAIL |

### Independent QA / Verification Agents

Use two fresh-context `service-reviewer` agents ([`.zcode/agents/service-reviewer.md`](../../../.zcode/agents/service-reviewer.md)), one per axis of the `pr-review` skill: **Standards** (AGENTS.md and the §1.d conventions) and **Spec** (this specification and the four service specifications). Each reads only the specification, the run log, the evidence and the focused code scope; neither modifies code; each returns PASS/FAIL findings with the file and line behind each.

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
9. A counterpart is not inert through the gateway, or a scenario is not exploitable through it (report with request and response; change no service without the owner).
10. A request of the VCX-nestjs collection cannot pass without editing it or breaking a scenario.
