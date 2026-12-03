# Verification and release — Deliverable Specification

**Worktree / branch:** `phase-5-release-verify`
**Feature:** VCX-go, the deliberately vulnerable Go lab
**Milestone:** M5 — Released
**Deliverable:** Step 5, verification from a clean clone and release
**Project Owner:** @zazzcode
**Deliverable Owner:** @zazzcode
**Delivery topology:** single-deliverable branch
**Review artifact:** one PR for this specification
**Approved review shape:** one PR
**Decomposition rationale:** one PR, because its evidence is of one tree: the verification, the documentation it refreshes and the plan's statuses must describe the same commit. Rejected: verifying in one PR and documenting in another
**Integration branch:** `main` (confirmed: VCX-go's only long-lived branch)
**Merge policy:** PR review required — agents commit/push feature branches only; the owner merges
**Drafted:** 2026-12-03, on `phase-0-plan-and-port-map`. Revised as the first commit of `phase-5-release-verify`; approved there.
**Shared run log:** `.zazz/ephemeral/005-release-run-log.md` (local only, ignored by Git) (Release section).
**Execution tracking:** local run log only. `AGENTS.md` records that the repository has no work tracker
**Implementation coordination:** Lead Agent working alone; two Verifier Agents (`service-reviewer`), one per axis of `pr-review`, read the result
**Companion skills for implementation:** `spec-driven`, `pr-builder`, `doc-check`

**Greenlight.** Drafted with the plan on `phase-0-plan-and-port-map`, awaiting greenlight. Approval of the revised specification in this deliverable's own PR is the greenlight to implement.

---

## 0. Capability

Proof that the lab is what the plan says, from a clone nobody has worked in: every success criterion of the project plan with the command that proves it and what the clone printed, the documentation rewritten from that output, and a tag proposed for the owner.

---

## Contents

| File | Sections | What it holds |
| --- | --- | --- |
| [01-reading-and-scope.md](01-reading-and-scope.md) | 1 to 3 | Required reading, invariants, scope |
| [02-decisions-and-rules.md](02-decisions-and-rules.md) | 4 and 5 | Decisions, agent implementation rules |
| [03-criteria-and-tests.md](03-criteria-and-tests.md) | 6 and 7 | Acceptance criteria, test strategy |
| [04-execution-sequence.md](04-execution-sequence.md) | 8 | The TDD entry point and the execution sequence |
| [05-completion-and-prompt.md](05-completion-and-prompt.md) | 9 to 12 | Definition of done, open questions, run log protocol, agent implementation prompt |
| [06-change-log.md](06-change-log.md) | 13 | The implementation and review change log, whole |
