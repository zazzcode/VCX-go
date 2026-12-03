# 000-plan-and-port-map, part 6 — change log

*Section 13 of the specification's [index](README.md).*

## 13. Implementation And Review Change Log

Accepted steering, QA/UAT findings, PR review feedback, or implementation-discovered bugs that change the contract must update the affected sections above in place. This section records the audit trail; the current contract lives in the body of the specification.

### 2026-12-03 — Plan part delivered

**Source.** Implementation (the plan part of Step 0).

**Changed Sections.** [§1.b](01-reading-and-scope.md#1b-feature--milestone-context), [§3](01-reading-and-scope.md#3-scope), [§4](02-decisions-and-rules.md#4-decisions).

**Rationale.** VCX-nestjs's design documents name operations it never built; the gateway needed two call helpers to make `ACCESS-005` reachable; operations whose sink and counterpart sit in two services needed a counting rule.

**Summary.** The specifications follow the built API (requirements FR-4.4, FR-4.5 and FR-6.2 corrected); ambiguities A13, A15 and A16 recorded; the counting rule added to the services README.

**Verification Impact.** AC2 and the link script run on the plan part: clean.

### 2026-12-03 — Port map delivered

**Source.** Implementation (the port map part of Step 0).

**Changed Sections.** None of this specification's contract; the [port map](../../project/port-map/README.md) is new, and the service specifications, the catalogue, the ambiguities note, ADR-008 and ADR-012 are updated as §3 allows.

**Rationale.** AC4 to AC6: each row placed, each 2025 value checked, the operations counted again.

**Summary.** 101 rows placed in file and function, every span kept. OWASP 2025's published lists confirm 53 rows, move 21 (CWE-209 to A10: B1 settled) and leave 27 unlisted, which keep the proposal's value; the service tables stay verbatim and note their moves. The AC3 script found `POST /api/v1/auth/introspect` missing from `accounts` §4; it is added, so the lab counts 117 safe and 74 vulnerable operations (1.58). The skeleton of §8 follows the map. No row was added, dropped or moved to another service.

**Verification Impact.** AC2, AC3, AC5, AC6, the link and size scripts: clean (the port map's §8). The verifier's read of AC4 to AC6 is the owner's review of the PR.

---

*End of specification. Implementation proceeds from this specification and the run log; no separate execution document is created.*
