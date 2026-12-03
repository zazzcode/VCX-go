# Integration — Deliverable Specification

**Worktree / branch:** `phase-3-integration` · **Base:** `main`, once the four Step 2 branches are merged
**Deliverable:** Step 3: every scenario through the gateway, the collections, VCX-nestjs's gateway collection run unchanged
**Project Owner / Deliverable Owner:** @zazzcode · **Lead Agent:** the lead, alone
**Delivery topology:** single-deliverable branch · **Review artifact:** one draft PR against `main`, this specification as its first commit
**Merge policy:** PR review required — the lead commits and pushes the branch; the owner merges
**Drafted:** 2026-12-03, in Step 0. **Revised** as the first commit of `phase-3-integration`, against the four merged services; approved there
**Shared run log:** `.zazz/ephemeral/003-integration-run-log.md` (local only, ignored by Git)
**Companion skills:** `spec-driven`, `pr-builder`, `doc-check`

---

## 0. Capability

The lab as one thing. Every one of the 101 scenarios is attacked **through the gateway** — or, for a `direct` row, by a gRPC client the harness holds a certificate for — and refused by its counterpart the same way; a query spans all three services; every hop is mutual TLS; reset and the clean stop hold with the whole lab up. The Postman collections hold one request per scenario. **The gateway collection of VCX-nestjs, the file as it is in that repository, passes against VCX-go.** The catalogue is complete and merged, the scanners' expected findings carry a span on every row, and the per-scenario documentation is indexed.

---

## Contents

| File | Sections | What it holds |
| --- | --- | --- |
| [01-reading-and-scope.md](01-reading-and-scope.md) | 1, 2, 3 | Required reading, invariants, scope |
| [02-decisions-and-rules.md](02-decisions-and-rules.md) | 4, 5 | Decisions, agent implementation rules |
| [03-criteria-and-tests.md](03-criteria-and-tests.md) | 6, 7 | Acceptance criteria, test strategy |
| [04-execution-sequence.md](04-execution-sequence.md) | 8 | The execution sequence |
| [05-completion-and-prompt.md](05-completion-and-prompt.md) | 9, 10, 11, 12 | Definition of done, open questions, run log protocol, prompt |
| [06-change-log.md](06-change-log.md) | 13 | The implementation and review change log |
