# 000-plan-and-port-map, part 5 — completion and prompt

*Sections 9 to 12 of the specification's [index](README.md).*

## 9. Definition Of Done

- [x] All §1 required reading consumed; the §1.d conventions checked against §3.
- [x] All §10 Open Questions resolved with the Deliverable Owner and logged.
- [x] AC2, AC3, size and link scripts run; their output in the PR body.
- [x] The ambiguities note's B1, B2 and B4 settled; each item of section A answered or deferred by the owner.
- [x] Scope verification lists exactly the files in §3.
- [x] PR shape matches the approved review shape in §3.
- [x] All AC1–AC8 verified, with evidence cited.
- [x] Run log for this specification is up to date, including Contributor Agent outcomes when Contributor Agents were used.
- [x] Verifier sub-agent dispatched and returned all-pass.
- [x] PR draft body links this specification, restates §2, and lists each AC's verification.

---

## 10. Open Questions

Resolve these before code is written. Log each answer in the run log.

- **OQ-1** — A1 — modules, `GOWORK=off`, `main` per service module: changes the paths the map names. **Resolved 2026-12-04:** the owner approved the default; [ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md) is decided.
- **OQ-2** — A15 — the ratio per service or for the lab: changes what the recount must reach. **Resolved 2026-12-04:** the owner approved the default: held for the lab, reported per service.

---

## 11. Run Log Protocol

This specification uses the shared run log:

`.zazz/ephemeral/000-plan-and-port-map-run-log.md`

It lives under `.zazz/ephemeral/`, which `.gitignore` excludes; this repository does not use Zazz Board or another tracker, so `ephemeral/` is the exclusive record surface for run logs, handoff notes, QA findings and related execution records.

The agent appends entries; it does not rewrite prior entries.

Required sections for this specification:

- Standards Verification (the §1.d conventions)
- OQ Resolutions
- Phase Completions
- Deviations
- Manual Evidence Locations
- QA Findings & Rework
- Issues & Recoveries
- Verifier Sub-Agent Report

Session start protocol:

1. Read this specification end to end.
2. Read the entire run log.
3. Confirm the next phase based on the most recent Phase Completion entry and the branch's commits.
4. Resolve open questions with the Deliverable Owner before writing code.
5. Begin implementation.

---

## 12. Agent Implementation Prompt

Paste this into a fresh implementation session, **on this same branch, before the Step 0 PR merges** (the port map is the rest of Step 0):

```text
You are starting fresh in the worktree at <absolute path of the phase-0-plan-and-port-map worktree>, on branch `phase-0-plan-and-port-map`, whose plan part is committed.
Your task is to implement Step 0, the plan and the port map of VCX-go.

Specification: .zazz/specifications/000-plan-and-port-map/README.md
Shared run log: .zazz/ephemeral/000-plan-and-port-map-run-log.md
Execution tracking: local run log only
Implementation coordination: Lead Agent working alone
Companion skills to load: `spec-driven`, `pr-builder`, `doc-check`

Read AGENTS.md first, then the specification end to end, then the shared run log in full.
You are the Lead Agent of Step 0. The plan part is done; your task is the port map (§3, §8 Phase 2). Write no Go code.

FIRST COMMIT
- The specification is already committed. Read the owner's answers to section A of the ambiguities note in the PR first.

TRACKING SYSTEM
- Local run log only. Keep the run log and the PR's evidence current.

LEAD AGENT / CONTRIBUTOR AGENT OPERATING MODEL
- Work in the single active worktree named above, on its branch only.
- The Lead Agent is a designated Contributor Agent. It coordinates execution against the
  specification and is responsible for file-conflict serialization, integration,
  evidence quality, run-log updates, and final PR-ready output.
- Delegate only the phases/tasks listed in §5. Give each Contributor Agent its scope, ACs,
  required evidence, and halt conditions; require changed-file summaries, commands run with
  exit codes, evidence, risks, and unresolved questions back.
- If Contributor Agents are not available in the active harness, perform the phases directly
  and record that in the run log.

FRESH-CONTEXT QA / VERIFICATION
- Use the fresh-context verifiers named in §5 (.zcode/agents/service-reviewer.md, one per axis
  of the pr-review skill). They read the specification, the run log, the evidence and the
  focused code scope; they do not modify code.

NON-NEGOTIABLE RULES
1. Follow the specification's Agent Implementation Rules (§5) and AGENTS.md's invariants.
2. Resolve every Open Question before writing code; log answers in the run log.
3. Standards: none adopted; check the §1.d conventions against the file list in §3.
4. Every Go command with GOWORK=off from the module it names.
5. Tests and verification are not optional. Every AC must have evidence, every exit code read.
6. Commit and push at every green checkpoint; nothing red is pushed.

ORDER OF WORK
1. Read the specification, run log, required docs and code references.
2. Revise and commit the specification; open the draft PR; wait for the greenlight.
3. Resolve OQs.
4. Review ACs (§6) and Test Strategy (§7); start with the TDD entry point in §8.
5. Confirm the implementation still matches the approved review shape in §3.
6. Execute the specification's phases.
7. Run verification and complete the DoD (§9).
8. Dispatch a verifier sub-agent.
9. Prepare PR-ready output and mark the PR ready. Do not merge to `main`; the owner merges.

VERIFIER SUB-AGENT
After your own DoD checklist is green, dispatch a fresh sub-agent:

  "You are verifying Step 0, the plan and the port map of VCX-go in <worktree path>. Read the
  specification at .zazz/specifications/000-plan-and-port-map/README.md and the shared run log at
  .zazz/ephemeral/000-plan-and-port-map-run-log.md. Follow the Implementation Rules. For each AC,
  independently verify it by running the cited test or command with GOWORK=off from its
  module. Cross-check deviations and QA findings logged in the run log against the code.
  Verify the branch matches its scope with `git diff main --stat`. Do not modify code or
  the run log. Return PASS/FAIL per AC with evidence."

Only declare done after the verifier reports all-pass.
```
