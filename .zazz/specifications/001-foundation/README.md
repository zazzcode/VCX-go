# Foundation — Deliverable Specification

**Worktree / branch:** `phase-1-foundation` · **Base:** `main`, once Step 0 is merged
**Feature:** VCX-go, the deliberately vulnerable Go lab
**Milestone:** M1 — Running skeleton
**Deliverable:** Step 1, the foundation
**Project Owner / Deliverable Owner:** @zazzcode
**Delivery topology:** single-deliverable branch
**Review artifact:** one draft PR against `main`, this specification as its first commit
**Approved review shape:** one PR
**Decomposition rationale:** one PR, because nothing in it can be reviewed on its own: a shared module is only proven by the service that uses it, a service only by the gateway that calls it, the launcher only by the four processes it starts. The PR body groups the diff by area so that each area can be reviewed separately
**Integration branch:** `main`
**Merge policy:** PR review required — agents commit and push the feature branch only; the owner merges
**Drafted:** 2026-12-03, in Step 0. **Revised** as the first commit of `phase-1-foundation`, against the merged Step 0 and the owner's answers to section A of the [ambiguities note](../../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md); approved there
**Shared run log:** `.zazz/ephemeral/001-foundation-run-log.md` (local only, ignored by Git)
**Execution tracking:** local run log only; the repository has no work tracker
**Implementation coordination:** the lead alone. The four services are Step 2, one builder each, after this PR lands
**Companion skills for implementation:** `spec-driven` (checkpoints), `pr-builder`

---

## 0. Capability

The repository skeleton. Go modules — one per service, one per shared library, `proto/` and the root — in which the four processes start over mutual TLS, each service with its own store loaded with fake data, and the gateway answers a GraphQL query whose fields come from all three services and serves every REST route of VCX-nestjs as a stub. The launcher fetches and checks both engines, makes the run's authority, starts everything in order and stops it leaving nothing behind. The shared modules, the three test layers, the ground-truth tools, the parity check, the outbound record, the Postman environment and CI exist and have been run. **No scenario is added**: the catalogue holds only the three retired entries and the baseline audits clean of any advisory the lab did not choose, which is what makes every later advisory attributable to a pin.

---

## Contents

| File | Sections | What it holds |
| --- | --- | --- |
| [01-reading-and-scope.md](01-reading-and-scope.md) | 1, 2, 3 | Required reading, invariants, scope |
| [02-decisions-and-rules.md](02-decisions-and-rules.md) | 4, 5 | Decisions, the planned commands, agent implementation rules |
| [03-criteria-and-tests.md](03-criteria-and-tests.md) | 6, 7 | Acceptance criteria, test strategy |
| [04-execution-sequence.md](04-execution-sequence.md) | 8 | The TDD entry point and the execution sequence |
| [05-completion-and-prompt.md](05-completion-and-prompt.md) | 9, 10, 11, 12 | Definition of done, open questions, run log protocol, agent implementation prompt |
| [06-change-log.md](06-change-log.md) | 13 | The implementation and review change log |
