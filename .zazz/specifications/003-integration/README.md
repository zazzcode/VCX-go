# Integration — Deliverable Specification

**Worktree / branch:** `phase-3-integration`
**Feature:** VCX-go, the deliberately vulnerable Go lab
**Milestone:** M3 — Integrated lab
**Deliverable:** Step 3, integration
**Project Owner:** @zazzcode
**Deliverable Owner:** @zazzcode
**Delivery topology:** single-deliverable branch
**Review artifact:** one PR for this specification
**Approved review shape:** one PR
**Decomposition rationale:** one PR, because every scenario is attacked through the same started lab and the catalogue, collections and documentation index describe one merged state. Rejected: one PR per service (the cross-service rows belong to none), a separate PR for the VCX-nestjs collection (it is the step's headline evidence)
**Integration branch:** `main` (confirmed: VCX-go's only long-lived branch)
**Merge policy:** PR review required — agents commit/push feature branches only; the owner merges
**Drafted:** 2026-12-03, on `phase-0-plan-and-port-map`. Revised as the first commit of `phase-3-integration`, against the four merged services and their change logs; approved there.
**Shared run log:** `.zazz/ephemeral/003-integration-run-log.md` (local only, ignored by Git) (Integration section).
**Execution tracking:** local run log only. `AGENTS.md` records that the repository has no work tracker
**Implementation coordination:** Lead Agent working alone
**Companion skills for implementation:** `spec-driven`, `pr-builder`, `doc-check`

**Greenlight.** Drafted with the plan on `phase-0-plan-and-port-map`, awaiting greenlight. Approval of the revised specification in this deliverable's own PR is the greenlight to implement.

---

## 0. Capability

The lab as one thing. Every one of the 101 scenarios is attacked **through the gateway** — or, for a `direct` row, by a gRPC client the harness holds a certificate for — and refused by its counterpart the same way; a query spans all three services; every hop is mutual TLS; reset and the clean stop hold with the whole lab up. The Postman collections hold one request per scenario. **The gateway collection of VCX-nestjs, the file as it is in that repository, passes against VCX-go.** The catalogue is merged and complete, the scanners' expected findings carry a span on every row, and the per-scenario documentation is indexed.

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
