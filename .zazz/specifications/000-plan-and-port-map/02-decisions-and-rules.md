# 000-plan-and-port-map, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

## 4. Decisions

Each decision answers "why this over the obvious alternative?"

### D-1 — The API is the built one

**Decision.** Operations come from VCX-nestjs's built schemas and gateway controllers.

**Why.** Parity compares with what VCX-nestjs serves; its design documents name operations it never built (`market`, `orderBook`, `prices`, `User.wallets`, `User.trades`).

### D-2 — Every §11 default is followed until overruled

**Decision.** The plan follows the proposal's defaults and the ambiguities note's; the owner's answers revise it on this branch.

**Why.** Stopping for every open item would stall the plan; each default is recorded so it can be overruled cheaply.

### D-3 — Paths follow repository-layout

**Decision.** The map names `<service>/internal/<area>/<file>.go`, the gateway's `gateway/graph/`, `gateway/rest/`, `gateway/clients/`; file names are feature names. A twin's code — its handler and every function only it calls — is named in files of their own inside the same package, never in a file that holds its counterpart ([security-model §5](../../architecture/security-model.md#5-how-a-deliberate-flaw-is-added); decided by the owner on 2026-12-04, so that the code used for training and the code used for remediation are in different files).

**Why.** A builder places code where the map says; a name that described the flaw would give the answer key away.

### D-4 — The map is a table per service

**Decision.** One Markdown table per service, one row per scenario, with the counts and the change list in the README.

**Why.** Builders read only their own service's file; the lead reads the README.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-0-plan-and-port-map`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). Step 0 runs no Go command. Its checks are scripts over Markdown, run from the repository root:

```bash
python3 <script> # AC2: every service table row equals a proposal §5 row
python3 <script> # AC3: every built operation appears in one specification
wc -l $(git ls-files "*.md") | sort -n | tail
```

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit and push at every green checkpoint** — the specification's revision, each area of the plan, and each service's file of the port map. A checkpoint commit builds, its tests pass, and its message (Conventional Commits, the module as scope) says what changed and why. Nothing red is pushed. The draft PR is open from the first checkpoint.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- Public contracts / user-visible behavior: the scenario rows of the proposal §5; the client API of VCX-nestjs `fbf436a`.
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/000-plan-and-port-map-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/000-plan-and-port-map-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent working alone.

All implementation happens in the single active worktree named above. The Lead Agent is a designated Contributor Agent and coordinates execution against the current specification. If it delegates work, it remains responsible for file-conflict serialization, integration, evidence quality, run-log updates, and PR-ready output. Contributor Agents may perform only the delegated phases or tasks below and must return concise evidence and changed-file summaries to the Lead Agent before integration.

Order work so overlapping file ownership is serialized. When two tasks may touch the same file, the Lead Agent sequences them and reconciles the diff before continuing.

| Phase / task | Responsible agent | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| Plan (done) | Lead Agent | `.zazz/`, `AGENTS.md`, `.agents/`, `.zcode/` | Commits 8942655 to c75d156 |
| Port map, per service | Lead Agent | `.zazz/project/port-map/` | One table per service, 101 rows in all |
| Review | Verifier Agent | read only | PASS/FAIL per AC |

### Independent QA / Verification Agents

One fresh-context verifier reads the port map against the four service specifications and the proposal, and checks AC4 to AC6 row by row. It modifies nothing.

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
9. A row cannot be placed in its service without moving it (report under "For the owner").
10. A recount puts a service's counterpart rule (one counterpart per vulnerable operation) out of reach.
