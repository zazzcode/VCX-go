# 001-foundation, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

## Contents

- [4. Decisions](#4-decisions)
  - [Modules and versions](#modules-and-versions)
  - [Protos and generated code](#protos-and-generated-code)
  - [The schema and parity](#the-schema-and-parity)
  - [Launcher, engines, authority](#launcher-engines-authority)
  - [Shared modules](#shared-modules)
  - [Ground truth](#ground-truth)
  - [The planned commands](#the-planned-commands)
- [5. Agent implementation rules](#5-agent-implementation-rules)

## 4. Decisions

Each decision cites the architecture that holds its reasoning. A decision the revision changes is recorded in the change log.

### Modules and versions

1. **Modules per [ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)**, or as the owner's answer to A1 changes it. Every module's `go.mod` says `go 1.27`, with no `toolchain` line (Q10's default). Local modules are reached with `replace ../internal/<lib>` and `replace ../proto`; no `go.work` is committed, and `.gitignore` already ignores one a person makes.
2. **Every check runs per module with `GOWORK=off`**, from the module's directory. The `each` tool (below) is how a person and CI run a command in every module.
3. **Shared modules require the oldest version any service will pin** of a module they share (A10). In Step 1 nothing is pinned, so every requirement is the current version; the rule is written into `AGENTS.md` for Step 4.
4. **Tools are `tool` directives of the root module** (NFR-6): `buf`, `protoc-gen-go`, `protoc-gen-go-grpc`, `staticcheck`, `govulncheck`, `grpcurl`, and the lab's own `tools/…`. **One exception, recorded:** gqlgen is a `tool` directive of the gateway module, because its generator must be the version of the runtime the generated code imports. The gateway pins nothing (its [specification §8](../../project/services/gateway.md#8-counts-and-pins)), so the tool cannot move a pin.
5. **Dependencies are the current versions on the day of the run** (exact, `go.sum` committed). The versions are written into [repository-layout §3](../../architecture/repository-layout.md) with the date.

### Protos and generated code

6. **`proto/` as [service-communication §5](../../architecture/service-communication.md#5-the-protos)**: `common/v1/` complete; per service, a skeleton `.proto` with the service, its `Lab` and health registration, and **one feature RPC** chosen from its specification as the pattern to copy: `accounts.CurrentUser` (with `accounts.GetUser` as a second, to show the role check), `trading.ListMarkets`, `notifications.ListAnnouncements`.
7. **Generation is local.** `buf.gen.yaml` uses local plugins run through `go tool` (no remote plugin). `buf.validate` comes from `buf.build/bufbuild/protovalidate` as a `buf.yaml` dependency with `buf.lock` committed: fetched when a person generates, never at run time.
8. **The generator pair is recorded** (B6): the `protoc-gen-go-grpc` version and the minimum grpc-go version its output requires, in repository-layout §3, so Step 4 knows how old a grpc-go pin can be.

### The schema and parity

9. **`gql/schema.graphql` is VCX-nestjs's composed client schema**, federation directives and `_entities`/`_service` removed, written by `tools/parity snapshot` from a VCX-nestjs started on other ports (A6, A12). The same run writes `gql/vcx-nestjs.introspection.json` and `gql/vcx-nestjs.routes.json`, each with VCX-nestjs's commit.
10. **`gql/go-only.graphql` and `gql/go-only-routes.txt`** list the Go-only operations of every service specification (ADR-009), including `/debug/pprof/` (A8). Builders add none.
11. **Every resolver and every REST route exists in Step 1**: the pattern ones answer; every other one answers GraphQL `extensions.code: "NOT_IMPLEMENTED"` or REST `501` with VCX-nestjs's error body. Parity is green from this step on.
12. **The two call helpers exist in their hardened form** in Step 1 — `graphCall` and `restCall` both with the allowlist and the request's context. Step 2d turns them into what the gateway's specification says.

### Launcher, engines, authority

13. **Engines per [data-architecture §3](../../architecture/data-architecture.md#3-the-engines-and-the-launcher)**: the versions VCX-nestjs runs, pinned with a SHA-256 digest per platform (macOS arm64 and amd64, Linux amd64 and arm64); a platform without a digest is refused with a message naming it.
14. **The authority and certificates per [service-communication §4](../../architecture/service-communication.md#4-the-runs-authority-and-its-certificates)**; each child receives its material on a pipe. The person's files follow the owner's answer to A3.
15. **Secrets of a run.** `JWT_SECRET` and `INTERNAL_SERVICE_TOKEN` generated per start, passed to each child on the same pipe, never written. A service started without them refuses to listen.
16. **Ports** are VCX-nestjs's (A12): gateway `3000`, services `3101`–`3103`; every port and the engine cache from environment variables with loopback defaults (FR-7.4).
17. **Every service's hardened settings are written in Step 1**: reflection not registered, `rpcauth.Recover` installed, grpc-go's message limits, TLS 1.3, the caller table, the gateway's `http.Server` with its four timeouts. Step 2 departs from them where a scenario says.

### Shared modules

18. **The seven shared modules of [repository-layout](../../architecture/repository-layout.md)**, each with unit tests. `rpcauth` holds the four interceptors for unary and stream calls; `labnet` the recorded dialer and resolver and the guarded client with its check in the dialer's `Control`; `labtest` the harness, including **the restart hook** a test declares when it expects the service to stop (B8).
19. **`labdata` is VCX-nestjs's fake data**, identifiers included, plus `trading`'s daily limits (A14).

### Ground truth

20. **`catalog/catalog.schema.json`** is VCX-nestjs's with the five fields of the [catalogue §7](../../project/scenario-catalog.md#7-the-catalogue-entry); the companion pull request on VCX-nestjs is opened (A7). The catalogue holds the three retired entries.
21. **The tools of VCX-nestjs's `scripts/`, in Go**, under `tools/`: `scenario` (`check`, `update`: hashes and scanner expectations from the catalogue), `audit` (`check`, `update`, `lab`: the `govulncheck` snapshot with reachability, [ADR-013](../../architecture/decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md)), `coverage` (`check`), `size` (`check`), `parity` (`check`, `snapshot`), `each`, `start`.

### The planned commands

These are **the names this specification plans**. Each is written into `AGENTS.md` "Repository commands" and `docs/setup-and-testing.md` only after it has been run, with what it printed; a command that turned out different is recorded in the change log.

| Purpose | Planned command, from the repository root |
| --- | --- |
| Start the lab; Ctrl-C stops it | `go tool start` |
| Format check | `go tool each -- gofmt -l .` (fails on any output) |
| Vet, staticcheck | `go tool each -- go vet ./...`; `go tool each -- staticcheck ./...` |
| Unit tests | `go tool each -- go test ./...` |
| One service's integration tests | `cd accounts && GOWORK=off go test -tags integration ./test/...` |
| All integration tests | `go tool each -tags integration -- go test ./test/...` |
| End to end | `GOWORK=off go test -tags e2e ./tests/e2e/...` |
| Races | the same commands with `-race` |
| Generate protos | `cd proto && go tool -modfile=../go.mod buf generate` — or the form Step 1 finds works; recorded |
| Generate the gateway's code | `cd gateway && GOWORK=off go tool gqlgen generate` |
| Ground truth | `go tool scenario check`, `go tool scenario update` |
| The audit | `go tool audit check`, `go tool audit update`, `go tool audit lab` |
| Coverage, size, parity | `go tool coverage check`, `go tool size check`, `go tool parity check` |
| Refresh the VCX-nestjs snapshots | `go tool parity snapshot` (needs a VCX-nestjs checkout started on other ports) |
| API collections | `npx newman run …` through a script under `tools/`, its name decided in Step 1 |
| A person's gRPC call | `go tool grpcurl -cacert … -cert … -key … 127.0.0.1:3101 list` |

## 5. Agent implementation rules

- AGENTS.md, and the [spec-driven](../../../.agents/skills/spec-driven/SKILL.md) checkpoints: commit and push the branch at every green step; a committed step is not lost work.
- Only this branch. Write only the paths of §3.
- Run every Go command with `GOWORK=off` from the module it names.
- A version, a path or a command that differs from this specification is a deviation: make it, record it in the run log and the change log, and continue unless it changes an acceptance criterion — then stop and ask.
- Halt and ask the owner when: an engine has no digest for the CI platform; the generator pair needs a grpc-go newer than the one the lab can pin; parity cannot be green without changing `gql/schema.graphql` by hand; an ADR would have to change.
