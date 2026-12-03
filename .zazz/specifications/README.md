# Specifications

One deliverable specification per step of the build. A specification is the contract for one bounded piece of work: written before the work starts, approved before implementation begins, kept current while the work is done.

**Every specification here except 000 is a draft written in Step 0.** Each is revised as the first commit of its own branch, against what the steps before it actually delivered, and approved in that branch's pull request. Nothing is built from a draft.

## What a service's specification is built from

| Document | Answers | Where |
| --- | --- | --- |
| The **service specification** | What does the service do? Its operations and RPCs? Which weaknesses, and their counterparts? | [`.zazz/project/services/`](../project/services/README.md) |
| The **deliverable specification** | Who builds it, on which branch, in which order? The acceptance criteria, the tests, the evidence? When must the implementor stop and ask? | this directory |

A deliverable specification never restates the API. It cites its service specification and adds the execution contract around it.

## Workflow

1. **Branch.** `git checkout -b phase-<n>-<slug>` from the step's base branch (`main`, once the step before is merged).
2. **Revise the draft.** With the `spec-builder` skill ([`.agents/skills/spec-builder/`](../../.agents/skills/spec-builder/SKILL.md)), bring this directory's draft up to date: the commands that now exist, the paths Step 1 created, the port map's files and functions. Commit it as the first commit on the branch and open the pull request as a draft.
3. **Greenlight.** The owner approves the specification in the pull request, or asks for changes. No implementation before that.
4. **Implementation.** On the same branch. When implementation changes the contract, update the section in place and add an entry to the change log.
5. **Review.** When the definition of done is met and the evidence is in the pull request, mark it ready. The owner reviews and merges.
6. **Durable documents.** The same pull request updates the [implementation plan](../project/implementation-plan.md), the [architecture](../architecture/README.md), the [scenario catalogue](../project/scenario-catalog.md) and `docs/` for whatever the change made untrue.

## Index

The steps are defined in the [implementation plan](../project/implementation-plan.md#1-who-does-what).

| Specification | Step | Branch | Owner | Status |
| --- | --- | --- | --- | --- |
| [000-plan-and-port-map.md](000-plan-and-port-map.md) | 0 — Plan, architecture, service specifications, port map | `phase-0-plan-and-port-map` | lead | Plan written; port map to do |
| [001-foundation/](001-foundation/README.md) | 1 — Foundation | `phase-1-foundation` | lead | Draft |
| [002a-accounts.md](002a-accounts.md) | 2a — `accounts` | `phase-2a-accounts` | builder | Draft |
| [002b-trading.md](002b-trading.md) | 2b — `trading` | `phase-2b-trading` | builder | Draft |
| [002c-notifications.md](002c-notifications.md) | 2c — `notifications` | `phase-2c-notifications` | builder | Draft |
| [002d-gateway.md](002d-gateway.md) | 2d — `gateway` | `phase-2d-gateway` | builder | Draft |
| [003-integration/](003-integration/README.md) | 3 — Integration | `phase-3-integration` | lead | Draft |
| [004-dependency-pins.md](004-dependency-pins.md) | 4 — The pins, installed in Step 2 | none | Step 2's builders, the lead's snapshot | Draft |
| [005-release.md](005-release.md) | 5 — Verification from a clean clone, release | `phase-5-release-verify` | lead | Draft |

Follow-ups that VCX-nestjs needed after its Step 3 (a documentation pass, file-size splits, cleanup) get a specification here when they are needed, numbered `003a`, `003b`, … as there.

## The four builders and the lead

Step 2 runs four builders in parallel, one per service, each in its own worktree on its own branch, each writing only what it owns ([implementation plan §4](../project/implementation-plan.md#4-step-2--the-services-in-parallel)). The lead owns everything shared: `internal/`, `proto/common/`, `proto/buf*.yaml`, `gql/`, `catalog/`, `tests/`, `tools/`, the root `go.mod`, CI, `AGENTS.md`. A builder's catalogue entries are written to `.zazz/ephemeral/<spec>-catalogue.json` and merged into `catalog/catalog.json` by the lead.

## What every deliverable specification cites

| It decides | From |
| --- | --- |
| What the step delivers and how it is checked | [requirements.md](../project/requirements.md), by requirement ID |
| Which weaknesses it adds, and their counterparts | the [service specification](../project/services/README.md), by scenario ID, and the [catalogue](../project/scenario-catalog.md) |
| How the pieces talk, where the data lives | [architecture/](../architecture/README.md), by section |
| The invariants no step may break | [AGENTS.md](../../AGENTS.md) and [security-model.md](../architecture/security-model.md) |

## Rules for this repository

- One deliverable, one specification, one branch, one pull request.
- Acceptance criteria are testable from their own text: the behaviour, the boundary, the expected result, how it is verified.
- A specification may not add code that only matters for an application that stays up ([ADR-005](../architecture/decisions/ADR-005-ephemeral-stores-and-the-go-launcher.md)).
- A specification may not let a service call another service ([ADR-002](../architecture/decisions/ADR-002-star-services-never-call-each-other.md)).
- A builder's specification limits its writes to what it owns. Everything shared belongs to the lead.
- A weakness is not done until its marker, its both-directions test, its Postman request, its documentation module and its catalogue entry are in the same commit.
- Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../architecture/decisions/ADR-001-go-modules-one-per-service.md)).
- Commands are written into documentation only after they have been run.
- When the `spec-builder` skill asks for a standards index under `.zazz/standards/`, this repository has none. The rules above and `AGENTS.md` stand in for it.
