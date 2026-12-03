# Plan and port map — Deliverable Specification

**Worktree / branch:** `phase-0-plan-and-port-map` · **Base:** `main` (`36a8951`, the licence only)
**Deliverable:** Step 0: the plan, the architecture, the service specifications, the draft deliverable specifications, `AGENTS.md` and the skills — then the port map
**Project Owner / Deliverable Owner:** @zazzcode · **Lead Agent:** the planner of Step 0
**Review artifact:** one draft PR against `main`, opened by the owner's word; the plan and the port map are two parts of it
**Shared run log:** `.zazz/ephemeral/000-plan-and-port-map-run-log.md` (local only, ignored by Git)
**Drafted:** 2026-12-03. Standards index: none adopted — AGENTS.md stands in.

## 0. Capability

The planning layer of VCX-go, in VCX-nestjs's shape, and the **port map**: for each of the 101 scenarios the Go file and function that will hold its sink and those that will hold its counterparts, each retired ID with its reason, the safe operations counted again, and each row's OWASP 2025 category checked against OWASP's published CWE lists. After Step 0, every later step can be revised and built without reading the proposal.

## 1. Required reading

The owner's proposal (`VCX-go-proposal.md`, 2026-12-03), all of it; VCX-nestjs `main` at `fbf436a`: its `.zazz/`, `AGENTS.md`, `catalog/`, its built schemas (`apps/*/schema.gql`) and its gateway's controllers. Then this repository's [project plan](../project/project-plan.md), [architecture](../architecture/README.md), [service specifications](../project/services/README.md) and [catalogue](../project/scenario-catalog.md).

## 2. Invariants

No Go code is written in Step 0. The port map does not add, drop or move a row without the owner: a row that does not fit its service is reported in §11, not changed. Those of AGENTS.md hold.

## 3. Scope and review shape

**Part 1 — the plan (written).** `.zazz/` (project, requirements, plan, implementation plan, the ambiguities note, architecture with fourteen ADRs, the four service specifications, the catalogue, these specifications), `AGENTS.md`, `README.md`, `.agents/skills/`, `.zcode/agents/`, `.gitignore`.

**Part 2 — the port map (to do).** `.zazz/project/port-map/`: `README.md` and one file per service. Updates, where the port map finds them, to the service specifications' **Counts** lines, the catalogue's totals and 2025 values, and the ambiguities note (B1, B2, B4).

Out of scope: any `go.mod`, any `.go` or `.proto` file, any tool, CI.

## 4. Decisions

1. **The API is the built one.** Operations come from VCX-nestjs's built schemas and gateway controllers, not its design documents; parity compares with what it serves.
2. **Every default of the proposal's §11 is followed** ([project plan §6](../project/project-plan.md)), and every place the proposal is ambiguous has a default in the [ambiguities note](../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md). The owner's answers to section A of that note revise this plan in the same branch.
3. **The port map's paths follow [repository-layout](../architecture/repository-layout.md)**: `<service>/internal/<area>/<file>.go`, `<service>/cmd/<service>/main.go`, the gateway's `gateway/graph/`, `gateway/rest/`, `gateway/clients/`. A file name is a feature name (`order_lookup.go`), never a flaw name.
4. **Names are neutral.** No function, file or RPC in the port map names its weakness.

## 5. Agent implementation rules

AGENTS.md. Commit as you go on this branch; push and open the pull request only when the owner says so. Write only under `.zazz/`, `AGENTS.md`, `README.md`, `.agents/`, `.zcode/`, `.gitignore`.

## 6. Acceptance criteria

- **AC1 — The plan.** `.zazz/project/` holds `project.md`, `project-plan.md`, `requirements.md`, `implementation-plan.md`, `scenario-catalog.md`, `services/`, `notes/`; `.zazz/architecture/` holds its documents and ADR-001 to ADR-014; each ADR carries its status — decided by the owner, accepted as a default of the proposal's §11, or (ADR-001) proposed and waiting on the owner. Verified by: listing, review.
- **AC2 — The rows.** Each service specification's scenario table is that service's table of the proposal's §5, row for row: 26, 31, 27, 17, 101 in all; the three retired IDs are in the catalogue with their reasons. Verified by: a script comparing the tables with the proposal, its output in the PR.
- **AC3 — Every operation has an RPC.** Every client-facing operation of VCX-nestjs's built schemas and gateway routes appears in exactly one service specification (or the gateway's) with the RPC behind it or the gateway's own handler. Verified by: a script over the built schemas, the controllers and the four specifications, its output in the PR.
- **AC4 — The port map, rows.** Each of the 101 rows has a file and a function for its sink, and a file and a function for each counterpart or the hardened setting; the span of each row is confirmed against where its sink and source sit in those files. Verified by: `port-map/` tables, one row per scenario, 101 rows; review.
- **AC5 — The port map, OWASP.** Each row's 2025 category is checked against OWASP's published CWE list for 2025; `CWE-209` (`GQL-004`, `INFO-002`, `GRPC-004`) is settled first; every change is written into the row of the service specification and the catalogue, and recorded in the port map's change list. Verified by: the change list; review.
- **AC6 — The port map, counts.** The safe operations are counted again from the port map's functions by the [counting rule](../project/services/README.md#how-operations-are-counted); each specification's **Counts** line and the catalogue's totals are updated and no longer marked provisional. A family of three or more whose weakness is a data flow keeps an `fn` row and an `svc`, `store` or `rpc` row (FR-8.8). Verified by: the counts table in `port-map/README.md`.
- **AC7 — Methodology.** `AGENTS.md` carries VCX-nestjs's invariants in Go terms and the four rules of the proposal's §8; `.agents/skills/` and `.zcode/agents/` are VCX-nestjs's, adapted to the Go toolchain, with what was skipped listed. Verified by: review.
- **AC8 — Size.** Every document under about 400 lines; the longer ones a folder with an index. Verified by: `wc -l`, its output in the PR.

## 7. Test strategy

No code, so no test. Each criterion names a script or a listing whose output goes in the pull request.

## 8. Execution sequence

1. Part 1, committed area by area (done). 2. For each service, in the order gateway, accounts, trading, notifications: list the operations with their RPC and handler, assign files by feature, place each row's sink and counterparts. 3. Check the 2025 categories, CWE-209 first. 4. Recount; update the **Counts** lines and the catalogue. 5. The AC2, AC3 and AC8 scripts; their output into the PR body. 6. Hand-over note; the owner opens the review.

## 9. Definition of done

AC1 to AC8 true; the ambiguities note's B1, B2 and B4 settled in it; the owner has answered or deferred each item of its section A; the pull request open as a draft with the scripts' output.

## 10. Open questions

The ambiguities note, section A, is the list. None blocks the port map; A1 (modules) and A15 (the ratio) change what it counts and where it places files, so they are asked first.

## 11. The port map's format

`port-map/README.md`: how to read it, the counts table (per service: vulnerable operations, settings, safe operations, ratio), the change list (every 2025 value or span the map changed, with the reason). `port-map/<service>.md`:

| ID | Sink: file · function | Counterparts: file · function | Span | 2025 | Note |
| --- | --- | --- | --- | --- | --- |
| `SQL-001` | `trading/internal/orders/lookup.go` · `(*Store).LookupByID` | `trading/internal/orders/store.go` · `(*Store).ByID`; `…/reference.go` · `(*Store).ByReference` | fn ✓ | A05 ✓ | |

A row that the map cannot place without moving it to another service is listed under **For the owner** at the end of the service's file, with the reason, and left where the proposal put it.

## 12. Run log protocol

Append to `.zazz/ephemeral/000-plan-and-port-map-run-log.md` after each step: what was done, the scripts run and their output. Never rewritten, never committed.

## 13. Agent implementation prompt

The brief that started this session is the prompt for part 1. Part 2 starts from this section and §8, with the ambiguities note's answers.

## 14. Implementation and review change log

Part 1, 2026-12-03:

1. **The built API, not the design.** VCX-nestjs's design documents name operations it never built (`market`, `orderBook`, `prices`, `User.wallets`, `User.trades`, four routes); the specifications follow the built schemas, and `requirements.md` FR-4.4, FR-4.5 and FR-6.2 were corrected to match.
2. **Two call helpers in the gateway**, so `ACCESS-005` is reachable and `GRPC-003` and `GRPC-007` each have a counterpart (ambiguities note, A13).
3. **The counting rule** for operations whose sink and counterpart sit in two services (services README; A15).
