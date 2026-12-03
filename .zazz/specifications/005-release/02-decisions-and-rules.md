# 005-release, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

## 4. Decisions

Each decision answers "why this over the obvious alternative?"

### D-1 — Cold caches

**Decision.** A new directory, `git clone` from the remote; `GOMODCACHE`, `GOCACHE` and the engine cache pointed at empty directories; NFR-7's timing measured in a second, warm run.

**Why.** A warm machine hides missing downloads and slow starts.

### D-2 — One command per criterion

**Decision.** Every SC has one command; its output goes in the PR as printed, with the exit code.

**Why.** A summary of output is a claim; the output is evidence.

### D-3 — Nothing left behind, shown

**Decision.** A listing of processes, temporary directories and certificate files before and after (SC1).

**Why.** The stop check runs inside the suite; the release shows it from outside.

### D-4 — Documentation from the clone

**Decision.** Every command in `docs/setup-and-testing.md` and `README.md` is the one the clone ran.

**Why.** Invariant 3.

### D-5 — Step 4 recorded where it was delivered

**Decision.** The specifications index points at the Step 2 PRs and the Step 3 summary.

**Why.** Step 4 has no PR of its own (004).

### D-6 — The tag follows the merge

**Decision.** By the owner's hand; the agent proposes the name.

**Why.** Tags are releases; releases are the owner's.

### D-7 — SC8 by a deliberate breakage

**Decision.** One counterpart per family "fixed" in a scratch branch, never pushed, makes a test fail; the run recorded.

**Why.** SC8 is a claim about refactors; only a refactor proves it.

### D-8 — Outside tools brought in

**Decision.** Newman through `npx`, and Semgrep CE if expected findings are scored, installed in the clone's environment, versions recorded.

**Why.** They are not files of the repository.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-5-release-verify`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). In the clone, outside the working checkout:

```bash
git clone <remote> vcx-go-release && cd vcx-go-release
export GOMODCACHE=$PWD/.cold/mod GOCACHE=$PWD/.cold/cache VCX_ENGINE_CACHE=$PWD/.cold/engines
# then every command of AGENTS.md "Repository commands", in the order of SC1–SC13
```

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit and push at every green checkpoint** — the specification's revision, the revised specification, each criterion's record, the documentation. A checkpoint commit builds, its tests pass, and its message (Conventional Commits, the module as scope) says what changed and why. Nothing red is pushed. The draft PR is open from the first checkpoint.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- Public contracts / user-visible behavior: the success criteria SC1–SC13.
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/005-release-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/005-release-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent working alone; two Verifier Agents (`service-reviewer`), one per axis of `pr-review`, read the result.

All implementation happens in the single active worktree named above. The Lead Agent is a designated Contributor Agent and coordinates execution against the current specification. If it delegates work, it remains responsible for file-conflict serialization, integration, evidence quality, run-log updates, and PR-ready output. Contributor Agents may perform only the delegated phases or tasks below and must return concise evidence and changed-file summaries to the Lead Agent before integration.

Order work so overlapping file ownership is serialized. When two tasks may touch the same file, the Lead Agent sequences them and reconciles the diff before continuing.

| Phase / task | Responsible agent | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| Verification | Lead Agent | the clone; §3 | SC1–SC13 as printed |
| Review | Verifier Agents (two) | read only | one report per axis |

### Independent QA / Verification Agents

Use two fresh-context `service-reviewer` agents ([`.zcode/agents/service-reviewer.md`](../../../.zcode/agents/service-reviewer.md)), one per axis of the `pr-review` skill: **Standards** (AGENTS.md and the §1.d conventions) and **Spec** (this specification and the project plan). Each reads only the specification, the run log, the evidence and the focused code scope; neither modifies code; each returns PASS/FAIL findings with the file and line behind each.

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
9. A success criterion fails.
