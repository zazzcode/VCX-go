# 001-foundation, part 1 — reading and scope

*Sections 1 to 3 of the specification's [index](README.md).*

## 1. Required reading

| Document | Sections | Why |
| --- | --- | --- |
| [Implementation plan](../../project/implementation-plan.md) | §3 | What "complete" means for Step 1 |
| [Requirements](../../project/requirements.md) | FR-6, FR-7, FR-8.7, FR-8.9, FR-9; NFR-1 to NFR-15 | What this step delivers, by ID |
| [Service communication](../../architecture/service-communication.md) | all | mTLS, certificates, the interceptor chain, the call helpers, deadlines, errors |
| [Data architecture](../../architecture/data-architecture.md) | all | Engines, stores, fake data, reset |
| [API design](../../architecture/api-design.md) | all | The one schema, parity, the snapshots, the Go-only lists |
| [Repository layout](../../architecture/repository-layout.md) | all | Modules, paths, tools, versions |
| [Testing strategy](../../architecture/testing-strategy.md) | all | Layers, the harness, the stop check, ground truth |
| [Security model](../../architecture/security-model.md) | all | Safety rails this step builds |
| ADRs | [001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md), [003](../../architecture/decisions/ADR-003-grpc-over-mutual-tls-inside.md), [004](../../architecture/decisions/ADR-004-one-schema-in-the-gateway.md), [005](../../architecture/decisions/ADR-005-ephemeral-stores-and-the-go-launcher.md), [009](../../architecture/decisions/ADR-009-go-only-operations-outside-parity.md), [013](../../architecture/decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md), [014](../../architecture/decisions/ADR-014-one-http-idiom.md) | The decisions this step implements |
| The four [service specifications](../../project/services/README.md) | §1–6 | The RPC names the skeleton protos and the stubs carry |

VCX-nestjs, read and never written: its `gateway` routes and built schemas (the snapshots are taken from it), its `libs/lab-data` (the fake data), its `scripts/` (what the ground-truth tools do), its `001-foundation` specification (what worked and what the change log corrected).

## 2. Invariants

Those of [AGENTS.md](../../../AGENTS.md), restated in the PR body. For this step in particular:

- **No scenario.** No marker, no vulnerable line, no catalogue entry but the three retired ones. A setting that a later scenario changes (reflection, recovery, timeouts) is written here in its **hardened** value.
- **Loopback only, nothing leaves the machine** except the two engine downloads, which finish before any listener opens.
- **No service calls another; no service module requires another's.** Only the gateway holds clients.
- **Every pin a later step needs is absent.** Every module is at its current version; Step 4 lowers versions in services, never here.
- **Generated code is committed** and written by command only (`buf generate`, gqlgen).

## 3. Scope

Written by this step (paths per [repository-layout](../../architecture/repository-layout.md)):

| Area | Paths |
| --- | --- |
| Root module | `go.mod`, `go.sum` (with the `tool` directives), `tools/`, `tests/` |
| Shared modules | `internal/labdata`, `labconfig`, `labtls`, `rpcauth`, `labnet`, `labtest`, `launcher`, each with `go.mod` and unit tests |
| Protos | `proto/go.mod`, `buf.yaml`, `buf.gen.yaml`, `common/v1/`, and one skeleton per service (`<service>/v1/`): health, reset, and one feature RPC; generated code |
| Services | `accounts/`, `trading/`, `notifications/`: `go.mod`, `cmd/<service>/main.go`, configuration, server, store, seed with one record, one feature RPC, `test/` |
| Gateway | `gateway/`: `go.mod`, `cmd/gateway/main.go`, gqlgen config and generated code, every resolver and REST route as a stub except the pattern ones, the clients, the two call helpers, health, reset, `test/` |
| Schema | `gql/schema.graphql`, `gql/go-only.graphql`, `gql/go-only-routes.txt`, `gql/vcx-nestjs.introspection.json`, `gql/vcx-nestjs.routes.json` |
| Ground truth | `catalog/catalog.json` (three retired entries), `catalog/catalog.schema.json`, `tests/expected-*.json` |
| Collections | `postman/local.postman_environment.json`, one empty collection per service folder |
| CI | `.github/workflows/ci.yml` |
| Documentation | `docs/setup-and-testing.md`, `README.md`, `AGENTS.md` "Repository commands", `SECURITY.md` |
| Companion change | A pull request on VCX-nestjs adding the five catalogue fields (ambiguities note, A7) |

Out of scope: any scenario; any safe operation beyond the pattern RPC of each service; a pin; anything that only matters for an application that stays up.
