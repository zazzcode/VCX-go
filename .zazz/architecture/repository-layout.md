# Repository layout

**Status:** written in Step 0, 2026-12-03, as the plan. Step 1 builds it and corrects this page to the tree as built. Versions are read again from the module proxy and pinned in Step 1.

## Contents

- [1. Shape](#1-shape)
- [2. Modules](#2-modules)
- [3. Tooling and versions](#3-tooling-and-versions)
- [4. Conventions](#4-conventions)
- [5. Commands](#5-commands)
- [6. Branches](#6-branches)

## 1. Shape

```text
VCX-go/
├── go.mod  go.sum              root module github.com/zazzcode/VCX-go: tools/, tests/, the `tool` directives. Requires no service
├── gateway/                    module: cmd/gateway/main.go, the schema's resolvers (gqlgen), REST handlers, the gRPC clients, the call helpers
├── accounts/                   module: cmd/accounts/main.go, handlers, store (MongoDB), seed, test/
├── trading/                    module: cmd/trading/main.go, handlers, store (database/sql, GORM), seed, test/
├── notifications/              module: cmd/notifications/main.go, handlers, store (SQLite), seed, test/, deploy/ (TLS-002's committed key)
├── internal/                   shared modules, the lead's, one go.mod each
│   ├── labdata/                the fixed identifiers of the fake users, the markets' starting prices
│   ├── labconfig/              typed environment, the service registry, the loopback assertion
│   ├── labtls/                 the run's authority, certificates, server and client credentials
│   ├── rpcauth/                the hardened interceptors: recovery, caller name, internal token, identity
│   ├── labnet/                 the recorded dialer and resolver, the guarded HTTP client
│   ├── labtest/                start a service or the lab from a test; gRPC and GraphQL clients
│   └── launcher/               engines, certificates, processes, the stop check
├── proto/                      module github.com/zazzcode/VCX-go/proto
│   ├── buf.yaml  buf.gen.yaml  the lead's
│   ├── common/v1/              the lead's: Decimal, JSON, the error detail, Lab, Page
│   └── accounts/v1/  trading/v1/  notifications/v1/   each builder's: .proto and the generated code beside it
├── gql/                        the lead's: schema.graphql, go-only.graphql, go-only-routes.txt, the VCX-nestjs snapshots
├── catalog/                    catalog.json, catalog.schema.json
├── postman/                    one folder per service; vcx-nestjs/ (Step 3); local.postman_environment.json
├── tests/                      the tests of the modules; e2e/, the expected-*.json snapshots, the first lab's committed list of fake data
├── tools/                      root module commands: start, each, scenario, audit, coverage, size, parity; modules, which finds the repository's
├── docs/                       for readers of the lab
├── .zazz/  .agents/  .zcode/   planning, skills, agent definitions
└── AGENTS.md  README.md  SECURITY.md  LICENSE
```

**Generated code is committed**, so a clone builds with the toolchain alone: `*.pb.go`, `*_grpc.pb.go` under `proto/`, and gqlgen's output under `gateway/graph/generated/`. It is excluded from the size rule and from the hash ground truth: it is written by `buf` and gqlgen, not by a builder.

## 2. Modules

[ADR-001](decisions/ADR-001-go-modules-one-per-service.md) is the reasoning. The rules:

| Rule | Why |
| --- | --- |
| Every service is a module, and holds its own `main` | Its binary is built from its own build list, so its pins are what runs |
| Builds, tests, vet, staticcheck and `govulncheck` of a module run in that module's directory with `GOWORK=off` | A workspace computes one build list across its modules and would raise every pin to its siblings' version |
| No `go.work` is committed; `.gitignore` names it | A local one would silently change what `go test` builds |
| A service reaches `internal/*` and `proto/` through `replace` directives to `../internal/<name>` and `../proto` | No published versions are needed for modules nobody else imports |
| A shared module requires the **oldest** version any service pins of a dependency | A requirement is a minimum; a shared module must never raise a pin |
| A service module requires no other service module, and imports no other service's generated package | The star (SC10), checked by a test over every `go.mod` and every import |
| The root module requires no service module | Its `tool` directives (buf, staticcheck, govulncheck…) would otherwise join a service's graph |
| Tools run from the root module: `go tool <name>`; against another module, the tool's binary (`go tool -n <name>`) is run with that module as its working directory | Tools never enter a service's `go.mod` |

| Module | Path | Owner |
| --- | --- | --- |
| root | `github.com/zazzcode/VCX-go` | lead |
| gateway, accounts, trading, notifications | `github.com/zazzcode/VCX-go/<service>` | its builder, from Step 2 |
| proto | `github.com/zazzcode/VCX-go/proto` | lead (`common/`, `buf*.yaml`); each builder its `<service>/` |
| internal | `github.com/zazzcode/VCX-go/internal/<name>` | lead |

## 3. Tooling and versions

The machine has Go 1.27.3 and nothing else of the toolchain on 2026-12-03. Every tool is a `tool` directive in the root `go.mod`.

| Concern | Choice | Version |
| --- | --- | --- |
| Language | Go | 1.27 (`go 1.27` in every `go.mod`; toolchain `go1.27.3`) |
| gRPC | `google.golang.org/grpc`, `google.golang.org/protobuf` | Current, except the pinned service ([ADR-013](decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md)) |
| Protos | `buf` (`github.com/bufbuild/buf/cmd/buf`), `protoc-gen-go`, `protoc-gen-go-grpc` | Step 1 pins the generator pair against the oldest grpc-go a pin needs |
| Validation | `buf.build/go/protovalidate` | Step 1 |
| GraphQL | `github.com/99designs/gqlgen` | Step 1 |
| JWT | `github.com/golang-jwt/jwt/v5` (and `v4` in `accounts`, a pin) | Step 1 / Step 4 |
| MongoDB | `go.mongodb.org/mongo-driver/v2` | Step 1 / Step 4 |
| MySQL | `github.com/go-sql-driver/mysql`, `gorm.io/gorm`, `gorm.io/driver/mysql` | Step 1 |
| SQLite | `modernc.org/sqlite` | Step 1 |
| Expressions | `github.com/expr-lang/expr` (`notifications`) | Step 2c / Step 4 |
| Backtracking regex | `github.com/dlclark/regexp2` (`accounts`, `RE-001`) | Step 2a |
| Lint | `go vet`; `staticcheck` (`honnef.co/go/tools/cmd/staticcheck`) | Step 1 |
| Vulnerabilities | `govulncheck` (`golang.org/x/vuln/cmd/govulncheck`) | Step 1 |
| A person's gRPC client | `grpcurl` (`github.com/fullstorydev/grpcurl/cmd/grpcurl`) | Step 1 |
| API collections | Newman, through `npx` — the one Node tool | Step 1 |
| Format | `gofmt` | the toolchain's |

## 4. Conventions

- `gofmt` formatting; `go vet` and `staticcheck` with zero warnings. A line a scenario marks may carry a `//lint:ignore` with the scenario's ID as the reason, never more.
- Package names short and lower case; no `util` or `common` packages outside `proto/common`.
- `context.Context` first in every function that does I/O; every error checked, except where a scenario's marker says otherwise (`ERR-001`).
- **Names stay neutral**: identifiers and paths describe the feature, never the flaw. The catalogue and the specifications hold the answers.
- **The sink marker**: `// SQL-001 / CWE-89: <what is wrong>` on the vulnerable line.
- A document or a hand-written code file stays under about 400 lines; a document of 150 lines or more has a table of contents.
- Commits: Conventional Commits, the service as scope, the body says why.

## 5. Commands

None exists yet. Step 1 writes this section, the `AGENTS.md` "Repository commands" table and `docs/setup-and-testing.md` from commands it ran. The plan for them is in [001-foundation, part 2](../specifications/001-foundation/02-decisions-and-rules.md).

## 6. Branches

`main` is the integration branch. One branch per deliverable: `phase-<n>-<slug>`, from its base, one pull request, opened as a draft with its specification as the first commit. Only the owner merges.
