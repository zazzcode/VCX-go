# The dependency pins — Deliverable Specification

**Worktree / branch:** none of its own. Each pin is installed on the Step 2 branch of the service where it sits, by that service's builder, by command; the snapshot tool is the lead's (Step 1)
**Deliverable:** Step 4: the pins of the [catalogue §6](../project/scenario-catalog.md#6-dependency-pins), each confirmed with `govulncheck` and confirmed *selected* in its service, and `tests/expected-audit.json` with its reachability column
**Project Owner / Deliverable Owner:** @zazzcode · **Lead Agent:** the coordinator of Step 2
**Review artifact:** the Step 2 pull request of each service that receives a pin; the lead's summary in the Step 3 pull request
**Drafted:** 2026-12-03, in Step 0. **Revised** by the lead once Step 1 has recorded the generator pair and before any Step 2 builder installs a pin; approved in the Step 2 coordination
**Standards index:** none adopted — AGENTS.md stands in.

## 0. Capability

About eight vulnerable module versions, each pinned in one service's `go.mod` and never upgraded, four with a patched version in a sibling service as the control, and one snapshot that lists every advisory of every chosen version with whether the vulnerable symbol is **called**, the package **imported and the symbol not called**, or the module **required and not imported** — at least one of each. A target for the dependency scanner alone: no scenario depends on a pin ([ADR-013](../architecture/decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md)).

## 1. Required reading

[ADR-013](../architecture/decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md); [ADR-001](../architecture/decisions/ADR-001-go-modules-one-per-service.md) (why each service is checked with `GOWORK=off`); the [catalogue §6](../project/scenario-catalog.md#6-dependency-pins); the ambiguities note A9, A10, B3, B6, B7; each service specification §8; repository-layout §3 (the generator pair Step 1 recorded).

## 2. Invariants

A pin is never upgraded, not by a person, a bot or a tool: **the owner turns off Dependabot security updates before Step 2** (implementation plan §1). A shared module requires the **oldest** version any service pins, never a newer one, so it never raises a pin. A pin enters a `go.mod` only by `go get <module>@<version>` and its `go.sum` by the same command. No `replace` hides a version.

## 3. Scope

Written by the builders, by command: `require` lines in `accounts/go.mod`, `notifications/go.mod`, and the service Step 4 chooses for `grpc`, `x/net` and `bluemonday`, with their `go.sum`. Written by the lead: `tests/expected-audit.json` by `go tool audit update`; the lowered minimums in `internal/rpcauth/go.mod` (A10). Out of scope: the toolchain's own advisories (Q10's default: no old toolchain).

## 4. Decisions

1. **The candidates and where each sits** are the catalogue's §6 table. The lead assigns the three unplaced ones (`grpc`, `x/net`, `bluemonday`) to a service in this specification's revision, from where a use exists in the code the port map placed.
2. **`grpc`'s pin is bounded by the generator.** The pinned grpc-go must compile the code `protoc-gen-go-grpc` generated in Step 1 (B6). If the advisory's vulnerable range lies entirely below what the generated code needs, the pin is not taken and the owner is told; the generator is not downgraded.
3. **Each pin is confirmed selected**: `GOWORK=off go list -m <module>` in the service prints the pinned version. One that minimum version selection raises (a newer requirement from grpc-go or another dependency) moves service or is dropped, with the owner (B7).
4. **Each advisory is confirmed by number** with `govulncheck -json` on the chosen version before the pin is recorded; `expr-lang/expr` is counted only when `govulncheck` names one (A9, O1).
5. **The control**: four modules — `grpc`, `jwt/v5`, `x/net`, and `bluemonday` if two services sanitize — at a vulnerable version in one service and a patched version in a sibling (SC7). Where no sibling uses the module, it has no control, as in VCX-nestjs.
6. **Reachability is measured, not declared**: `go tool audit update` runs `govulncheck -json` in every module with `GOWORK=off` and reduces its output; the value of a row is what `govulncheck` reports for that module, never edited.

## 5. Agent implementation rules

A builder installs only the pins its service specification names, with the first operation that imports the module, and runs `go tool audit update` in the same commit. Halt and ask when a pin does not hold (decision 3), when `govulncheck` reports no advisory for a chosen version, or when a pin would need a code change outside the builder's service.

## 6. Acceptance criteria

- **AC1** — Every pin of the revised table is in its service's `go.mod` at its version, and `GOWORK=off go list -m <module>` there prints it. Verified by: a test over the `go.mod` files and the command's output in the PR.
- **AC2** — `tests/expected-audit.json` has one row per module and advisory, its fixed version and a reachability value, with at least one `called`, one `imported` and one `required`. Verified by: `go tool audit check`.
- **AC3** — Four modules have a control. Verified by: `go tool coverage check` (SC7).
- **AC4** — `go tool audit update --retire <id>` exits 1 when `govulncheck` no longer reports an advisory the snapshot holds and the advisory was not named, so an upgrade fails loudly. Verified by: the tool's test.
- **AC5** — No shared module requires a newer version of a pinned module than a service pins. Verified by: `tests/modules_test.go`.

## 7. Test strategy

The tool tests of Step 1 cover the snapshot's shape and the retire rule; `tests/modules_test.go` covers AC1 and AC5; `coverage check` AC3. Each builder's commit that adds a pin passes `audit check`.

## 8. Execution sequence

1. The lead revises this specification after Step 1: the generator pair, the three placements, the versions. 2. Each builder installs its pins with the first operation that imports them, confirms selection, runs `audit update`. 3. The lead lowers `internal/rpcauth`'s minimums (A10) and confirms no shared module raises a pin. 4. In Step 3, `audit check` and `coverage check` over the merged lab; the summary in the Step 3 PR.

## 9. Definition of done

AC1 to AC5 true on `main` after Step 3; every pin's advisory confirmed by number; the reachability statements written into each pin's documentation in Step 3.

## 10. Open questions

O1 (the `expr-lang/expr` advisory); Q10 (the toolchain); whether a pin that does not hold moves or is dropped (B7) — the owner's, case by case.

## 11. Change log

Drafted in Step 0, 2026-12-03.
