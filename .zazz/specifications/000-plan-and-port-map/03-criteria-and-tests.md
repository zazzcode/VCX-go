# 000-plan-and-port-map, part 3 — criteria and tests

*Sections 6 and 7 of the specification's [index](README.md).*

## 6. Acceptance Criteria

- **AC1** — **The plan.** `.zazz/project/` holds `project.md`, `project-plan.md`, `requirements.md`, `implementation-plan.md`, `scenario-catalog.md`, `services/`, `notes/`; `.zazz/architecture/` holds its documents and ADR-001 to ADR-014, each with its status — decided by the owner, or accepted as a default of §11 (ADR-001 was proposed in Step 0 and decided by the owner on 2026-12-04). Verified by: listing; review.
- **AC2** — **The rows.** Each service specification's scenario table is that service's table of the proposal's §5, row for row and character for character: 26, 31, 27, 17, 101 in all; the three retired IDs are in the catalogue with their reasons. Verified by: a script comparing every row with the proposal; its output in the PR.
- **AC3** — **Every operation has an RPC.** Every client-facing operation of VCX-nestjs's built schemas and gateway routes appears in exactly one service specification (or the gateway's) with the RPC behind it or the gateway's own handler. Verified by: a script over the built schemas, the controllers and the four specifications; its output in the PR.
- **AC4** — **The port map, rows.** Each of the 101 rows has a file and a function for its sink, and a file and a function for each counterpart or the hardened setting; each row's span is confirmed against where its source and sink sit. Verified by: `port-map/` tables, 101 rows; the verifier.
- **AC5** — **The port map, OWASP.** Each row's 2025 category is checked against OWASP's published CWE list for 2025; `CWE-209` (`GQL-004`, `INFO-002`, `GRPC-004`) is settled first; every change is written into the service specification and the catalogue and recorded in the map's change list. Verified by: the change list; the verifier.
- **AC6** — **The port map, counts.** The safe operations are counted again from the map's functions by the counting rule; each specification's **Counts** line and the catalogue's totals are updated and no longer provisional; every data-flow family of three or more keeps an `fn` row and an `svc`, `store` or `rpc` row (FR-8.8). Verified by: the counts table in `port-map/README.md`.
- **AC7** — **Methodology.** `AGENTS.md` carries VCX-nestjs's invariants in Go terms and the four rules of the proposal's §8; `.agents/skills/` is byte-identical to VCX-nestjs's; `.zcode/agents/` is adapted to Go. Verified by: `diff -r` against VCX-nestjs; review.
- **AC8** — **Size and links.** Every document under 400 lines; every relative link and anchor resolves. Verified by: `wc -l` and a link script; their output in the PR.

---

## 7. Test Strategy

Test value rule: every automated test below must prove an AC, invariant, public contract, realistic edge case, regression, or named risk. Prefer compact matrices that cover multiple realistic edge cases at the same behavior boundary. Do not add duplicate, mock-only, unrealistic permutation, or coverage-padding tests. If nearby coverage already proves an AC or edge case, cite it here instead of adding a new test.

Test contract rule: this section defines the required test intent, reference data, realistic edge cases, and verification layer before implementation starts. Implementers may adapt local mechanics, but they must not weaken or rewrite this coverage to make the implementation pass. Material changes require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

Reference data sources:

- The proposal §5 tables — the rows, character for character.
- VCX-nestjs `fbf436a` — built schemas and controllers, for AC3.
- OWASP Top 10:2025 published CWE mapping — for AC5.

Automated tests:

- AC2 script — compares each `| ID |` row of the four specifications with the proposal's lines; prints any row not found verbatim (expected: none).
- AC3 script — lists built operations missing from, or present twice in, the specifications (expected: none).
- Link script — every relative link and anchor in tracked Markdown resolves (expected: none broken).

Existing coverage intentionally reused:

- N/A — no code.

Manual verification:

- The verifier's row-by-row read of the port map (AC4–AC6).
