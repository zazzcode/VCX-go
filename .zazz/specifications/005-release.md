# Verification and release — Deliverable Specification

**Worktree / branch:** `phase-5-release-verify` · **Base:** `main`, once Steps 3 and 4 are merged
**Feature:** VCX-go, the deliberately vulnerable Go lab · **Milestone:** M5 — Released
**Deliverable:** Step 5: a full verification from a clean clone, the documentation as the clone printed it, and the tag
**Project Owner / Deliverable Owner:** @zazzcode · **Lead Agent:** the lead, alone; two verifier agents (`service-reviewer`), one per axis of `pr-review`, read the result
**Delivery topology:** single-deliverable branch · **Review artifact:** one draft PR against `main`, this specification as its first commit
**Merge policy:** PR review required. The owner merges, and the tag follows the merge by the owner's hand
**Drafted:** 2026-12-03, in Step 0. **Revised** as the first commit of the branch; approved there
**Run log:** `.zazz/ephemeral/005-release-run-log.md` (ignored by Git) · **Companion skills:** `pr-review`, `pr-builder`, `doc-check`

## 0. Capability

Proof that the lab is what the plan says, from a clone nobody has worked in: every success criterion of the [project plan](../project/project-plan.md#4-success-criteria) with the command that proves it and what the clone printed, the documentation rewritten from that output, and a tag.

## 1. Required reading

The [project plan](../project/project-plan.md) §4 (SC1–SC13); [requirements](../project/requirements.md), all; the change logs of every earlier specification; `AGENTS.md` "Repository commands"; VCX-nestjs's `005-release.md` and its change log (what its verification found).

## 2. Invariants

AGENTS.md. **The verification changes no scenario and no pin.** A criterion that fails is a finding: fixed on its own branch with the owner's word, or recorded as not met. The clone is a fresh clone with cold caches.

## 3. Scope

In: the clone's run and its record in the PR; `docs/` and `README.md` rewritten from it; the statuses of the implementation plan and the specifications index; the [catalogue](../project/scenario-catalog.md) totals; the VCX-nestjs snapshots refreshed. Out: new scenarios, new pins, refactors.

## 4. Decisions

- **D-1 — The clone is a clone, and its caches start cold**: a new directory, `git clone` from the remote, `GOMODCACHE`, `GOCACHE` and the engine cache pointed at empty directories; the timing of NFR-7 measured with warm caches in a second run, both recorded.
- **D-2 — Every success criterion has one command**, and its output goes in the PR as printed, with the exit code.
- **D-3 — SC1's "nothing left behind"** is a listing of processes, temporary directories and certificate files before and after, in the PR.
- **D-4 — The documentation is rewritten from the clone**: every command in `docs/setup-and-testing.md` and `README.md` is the one the clone ran, with its output where it helps.
- **D-5 — Step 4 is recorded as delivered where it is**: in the Step 2 PRs and the Step 3 summary; the specifications index says so.
- **D-6 — The tag follows the merge**, by the owner's hand; the agent proposes the name.
- **D-7 — SC8's evidence**: the counterpart of one scenario per family "fixed" in a scratch branch makes a test fail; the scratch branch is never pushed, its run recorded.
- **D-8 — The tools the verification needs outside the repository** (Newman through `npx`, Semgrep CE if the expected findings are scored) are installed in the clone's environment and their versions recorded.

## 5. Agent implementation rules

AGENTS.md. Work only on this branch; the clone is outside the repository's folder; nothing from the clone is committed except the documentation it produced. A failing criterion stops the step and is reported to the owner.

## 6. Acceptance criteria

- **AC1 to AC13** — each of SC1 to SC13 holds on the clone, with its command, output and exit code in the PR.
- **AC14** — `docs/` and `README.md` rewritten from the clone; `doc-check` clean.
- **AC15** — The implementation plan, the specifications index and the catalogue totals are current.
- **AC16** — Two `service-reviewer` agents, one per axis of `pr-review`, find nothing blocking; their reports in the PR.

## 7. Test strategy

No new test; the suites as they are, on the clone. D-7 is the one deliberate breakage, in a scratch branch.

## 8. Execution sequence

1. This specification revised; the draft PR. 2. The clone, cold (D-1). 3. SC1 to SC13 in order, each recorded. 4. Warm run for NFR-7. 5. D-7's scratch run. 6. Documentation from the record. 7. Durable documents. 8. Review by the two verifiers. 9. Ready for the owner; the tag proposed.

## 9. Definition of done

AC1 to AC16 true, or each failure recorded as not met with the owner's word; the PR body holds the full record; nothing left running.

## 10. Open questions

None in Step 0.

## 11. Change log

Drafted in Step 0, 2026-12-03.
