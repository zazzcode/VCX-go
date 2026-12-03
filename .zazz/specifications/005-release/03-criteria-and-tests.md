# 005-release, part 3 — criteria and tests

*Sections 6 and 7 of the specification's [index](README.md).*

## 6. Acceptance Criteria

- **AC1** — **SC1 to SC13.** Each holds on the clone, with its command, output and exit code in the PR (thirteen criteria, one record each). Verified by: the PR body.
- **AC2** — **Documentation.** `docs/` and `README.md` rewritten from the clone; `doc-check` clean. Verified by: `doc-check`; review.
- **AC3** — **Durable documents.** The implementation plan, the specifications index and the catalogue totals are current. Verified by: review.
- **AC4** — **Independent review.** Two `service-reviewer` agents, one per axis of `pr-review`, find nothing blocking; their reports in the PR. Verified by: the reports.

---

## 7. Test Strategy

Test value rule: every automated test below must prove an AC, invariant, public contract, realistic edge case, regression, or named risk. Prefer compact matrices that cover multiple realistic edge cases at the same behavior boundary. Do not add duplicate, mock-only, unrealistic permutation, or coverage-padding tests. If nearby coverage already proves an AC or edge case, cite it here instead of adding a new test.

Test contract rule: this section defines the required test intent, reference data, realistic edge cases, and verification layer before implementation starts. Implementers may adapt local mechanics, but they must not weaken or rewrite this coverage to make the implementation pass. Material changes require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

Reference data sources:

- The project plan §4.
- The suites as merged.

Automated tests:

- No new test; the suites as they are, on the clone (AC1).

Existing coverage intentionally reused:

- Every suite and tool of Steps 1–4.

Manual verification:

- D-7's scratch run, recorded.
- The before/after listing of D-3.
