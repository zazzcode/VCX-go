# Implementation plan

**Written:** 2026-12-03, in Step 0, from section 9 of the owner's proposal
**Status:** current

The build order, from an empty repository to a released lab. The design is in the [service specifications](services/README.md); the reasoning is in the [architecture](../architecture/README.md); each step's execution contract is its [deliverable specification](../specifications/README.md).

## Contents

- [1. Who does what](#1-who-does-what)
- [2. Step 0 — plan and port map](#2-step-0--plan-and-port-map)
- [3. Step 1 — foundation](#3-step-1--foundation)
- [4. Step 2 — the services, in parallel](#4-step-2--the-services-in-parallel)
- [5. Step 3 — integration](#5-step-3--integration)
- [6. Step 4 — the dependency pins](#6-step-4--the-dependency-pins)
- [7. Step 5 — release](#7-step-5--release)
- [8. Conventions for every step](#8-conventions-for-every-step)

## 1. Who does what

| Step | Who | Branch | Deliverable | Needs | Specification |
| --- | --- | --- | --- | --- | --- |
| 0 | The lead | `phase-0-plan-and-port-map` | The plan, the architecture, the service specifications, the deliverable specifications, the port map | The proposal | [000](../specifications/000-plan-and-port-map/README.md) |
| 1 Foundation | The lead | `phase-1-foundation` | Modules, `proto/` and generated code, the launcher with the engines and the authority, four processes that start and stop, one query across three services, schema and route parity, the ground-truth tools, the outbound record, CI | Step 0, merged | [001](../specifications/001-foundation/README.md) |
| 2 Services | Four builders, in parallel | `phase-2a-accounts`, `phase-2b-trading`, `phase-2c-notifications`, `phase-2d-gateway` | Each service to its specification. A builder owns `proto/<service>/`; `proto/common/` is the lead's | Step 1, merged | [002a](../specifications/002a-accounts/README.md), [002b](../specifications/002b-trading/README.md), [002c](../specifications/002c-notifications/README.md), [002d](../specifications/002d-gateway/README.md) |
| 3 Integration | The lead | `phase-3-integration` | Every scenario through the gateway; the collections; the VCX-nestjs gateway collection run unchanged | Step 2, merged | [003](../specifications/003-integration/README.md) |
| 4 Pins | With Step 2 | none | The pins and the `govulncheck` snapshot with its reachability column | Steps 1, 2 | [004](../specifications/004-dependency-pins/README.md) |
| 5 Release | The lead | `phase-5-release-verify` | A verification from a clean clone, the documentation as the clone printed it, the tag | Steps 3, 4 | [005](../specifications/005-release/README.md) |

Step 2 is parallel because no service calls another and each builder writes only inside what it owns. **Before Step 2 starts**, the owner turns off Dependabot security updates for the repository.

## 2. Step 0 — plan and port map

This change, and one more on the same branch.

| Piece | State |
| --- | --- |
| `.zazz/project/`, `.zazz/architecture/` with fourteen decision records | Written |
| The four service specifications, each with its rows of the proposal's section 5, its safe operations and its RPCs | Written |
| `scenario-catalog.md`: 101 scenarios and 3 retired | Written |
| A draft deliverable specification for Steps 0 to 5 | Written |
| `AGENTS.md`, `.agents/skills/`, `.zcode/agents/` adapted to Go | Written |
| **The port map** (`.zazz/project/port-map/`): each of the 101 rows with its file and its function; each retired ID with its reason; the safe operations counted again; each row's OWASP 2025 value checked against OWASP's published CWE lists, CWE-209 first | Written: [port-map/](port-map/README.md) |

The port map does not add, drop or move a row without the owner.

## 3. Step 1 — foundation

"Complete" means all of this is true, and has been run.

| Area | What exists |
| --- | --- |
| Modules | The root module (`tools/`, `tests/`, the `tool` directives), one module per service, one per shared library under `internal/`, and `proto/`. Each service builds, tests and vets with `GOWORK=off` from its own directory ([ADR-001](../architecture/decisions/ADR-001-go-modules-one-per-service.md)) |
| `proto/` | `buf.yaml`, `buf.gen.yaml`, `common/v1/` (Decimal, the JSON value, the error detail, the lab service), one skeleton `.proto` per service with its health, reset and one feature RPC. Generated code committed. `go tool buf lint` and `buf generate` clean |
| Shared modules | `internal/labdata` (the fixed identifiers, the markets), `internal/labconfig` (typed environment, the service registry, the loopback assertion), `internal/labtls` (the run's authority, certificates, credentials for servers and clients), `internal/rpcauth` (the token, the session, the internal token in constant time, the caller's name from its certificate, the recovery interceptor, the deadline), `internal/labnet` (the recorded dialer and resolver, the outbound guard), `internal/labtest` (start one service or the lab from a test, a gRPC client with a harness certificate, a GraphQL client), `internal/launcher` |
| Four processes | Each service: `main`, configuration, the gRPC server over mTLS, its store started and seeded with one record, health and reset, one feature RPC as the pattern to copy, a unit and an integration test. The gateway: `net/http`, gqlgen with the full client-facing schema generated and every resolver answering "not implemented" except the pattern ones, the gRPC clients, health and reset |
| The graph | One query whose fields come from all three services, answered |
| Parity | The schema parity check and the route parity check, against a committed snapshot of VCX-nestjs's introspection and routes, with `gql/go-only.graphql` and the Go-only route list. Green, because every operation exists as a stub |
| Engines | MongoDB and MySQL fetched, checked against a pinned digest and started by `internal/launcher`; SQLite in process. Downloads finish before any listener opens |
| Ground truth | `catalog/catalog.json` with the three retired entries and its schema with the new fields; `tools/scenario` (`check`, `update`), `tools/audit` (`check`, `update`, `lab`), `tools/coverage`, `tools/size` |
| Tests | Unit, integration and end-to-end, one command each. The end-to-end suite proves mTLS on every service, a refused call without a certificate, a clean stop, and an outbound record of loopback only |
| Running | One start command; Ctrl-C stops everything |
| API collection | A Postman environment and an empty collection per service folder, run under Newman by one command |
| CI | `.github/workflows/ci.yml`: format, vet, staticcheck, unit, integration, end-to-end, Newman, parity; ground truth; `govulncheck` information |
| Documentation | `docs/setup-and-testing.md`, `README.md`, `AGENTS.md` "Repository commands", each command run before it was written |

**No scenario is added in Step 1.** The catalogue holds only the three retired entries, and the baseline audits clean of advisories the lab did not choose.

## 4. Step 2 — the services, in parallel

### Ownership

| Builder | May write | Reads, never writes |
| --- | --- | --- |
| accounts | `accounts/`, `proto/accounts/`, `postman/accounts/`, its specification, its documentation modules | everything else |
| trading | `trading/`, `proto/trading/`, `postman/trading/`, its specification, its documentation modules | everything else |
| notifications | `notifications/`, `proto/notifications/`, `postman/notifications/`, its specification, its documentation modules | everything else |
| gateway | `gateway/`, `postman/gateway/`, its specification, its documentation modules | everything else; `gql/schema.graphql` is the parity contract and changes only with the lead |

The lead owns everything shared: `internal/`, `proto/common/`, `proto/buf*.yaml`, `gql/`, `catalog/`, `tests/`, `tools/`, the root `go.mod`, the Postman environment, CI, `AGENTS.md`. A builder makes three shared changes without asking, each by running a command and never by editing a file: `go tool buf generate` after changing its own `.proto` (which rewrites only its generated directory), `go get <module>@<version>` of a pin its specification names, and `go tool audit update` after it. For anything else it stops and asks.

**The gateway builder and the protos.** The gateway's resolvers call RPCs that three other builders write at the same time. The RPC names, requests and replies are fixed by the service specifications, so each service builder writes its `.proto` first, as the first commit after the specification, and pushes it; the gateway builder builds against those pushed protos, and against fakes of the clients in its unit tests. A change to an RPC after that is announced to the lead, who tells the gateway builder.

### Order of work inside a service

1. **The proto.** Every RPC of the specification, with its request and reply, generated and pushed.
2. **Store, fake data, health, reset.** The full entities and seed.
3. **Safe operations.** The protected counterparts first, then the other safe operations, until the ratio of [ADR-012](../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md) holds. A counterpart outranks the ratio.
4. **Vulnerable operations.** Each with a both-directions test per scenario; one scenario, one commit.
5. **Documentation and catalogue.** One module per scenario with a reproduction that ran; catalogue entries; snapshots regenerated by command.

### What a service must show to be done

- Every operation and RPC of its specification exists, with the caller and behaviour its row gives.
- For every scenario: one payload, sent to the vulnerable operation and to each counterpart; the exploit assertion names what was gained, the counterpart assertion why it was refused. A setting's test asserts the exploit and names the hardened value.
- Every scenario has a marker on its sink line, a documentation module and a catalogue entry with its span.
- The service's tests start the service alone.
- `gofmt`, `go vet`, `staticcheck`, the unit and integration tests and `go tool scenario check` pass.
- After the service stops, no engine process and no temporary directory remain.
- The counts in the specification match the code.

## 5. Step 3 — integration

- `tests/e2e/`: the whole lab, every one of the 101 scenarios attacked through the gateway and refused by its counterpart through the gateway; a `direct` row by a gRPC client the harness holds a certificate for; a query across all three services; mTLS on every hop; reset; a clean stop with the outbound record.
- The Postman collections: one request per scenario, all to the gateway; the `GRPC` rows say they are proven by the end-to-end suite, as the catalogue rule allows.
- **The gateway collection of VCX-nestjs**, copied as it is in that repository, run by VCX-go's Newman runner, passing.
- The scanners' expected findings complete, with spans; `docs/vulnerabilities/index.md` the table of every scenario.

## 6. Step 4 — the dependency pins

No branch of its own. Each pin is installed by the Step 2 builder of the service where it sits, by command, and `go tool audit update` is run with it. The lead's Step 1 tool writes the snapshot: one row per module and advisory, its fixed version, and whether the vulnerable symbol is **called**, **imported and not called**, or **required and not imported**. At least one row of each. The candidates and where each sits are in [004](../specifications/004-dependency-pins/README.md).

## 7. Step 5 — release

A fresh clone, built, started, exercised and stopped, against every success criterion of the [project plan](project-plan.md#4-success-criteria), each with its command and what the clone printed, in the pull request. The documentation rewritten from it. Then the tag, by the owner's hand.

## 8. Conventions for every step

- Branch from the step's base; one branch and one pull request per deliverable, opened as a draft with its specification as the first commit. The owner merges.
- The invariants in [AGENTS.md](../../AGENTS.md) hold.
- A command is written into the documentation only after it has been run.
