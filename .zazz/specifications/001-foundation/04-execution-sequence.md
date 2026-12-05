# 001-foundation, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

The first test that must fail, then pass — the smallest piece every process depends on, proving AC15's refusal before any process exists:

```go
// internal/labconfig/config_test.go
func TestLoadRefusesMissingSecret(t *testing.T) {
	// Loading without JWT_SECRET returns an error naming JWT_SECRET;
	// a JWT_SECRET shorter than 32 bytes returns an error naming its length.
}
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations.

**Phase 1: Repository and shared basics**

1.1. The root module with the `tool` directives; `tools/each`; `tests/modules_test.go` (AC1, AC2).
1.2. `internal/labconfig` (the TDD entry point first) and `internal/labdata` with its comparison to VCX-nestjs.
1.3. `internal/labtls`.
1.4. Run: `go tool each -- go test ./...`. Expect exit 0.

**Phase 2: Protos and interceptors**

2.1. `proto/`: `buf.yaml`, `buf.gen.yaml`, `common/v1/`, three skeletons; generate; record the generator pair (AC4).
2.2. `internal/rpcauth`, `internal/labnet` (AC5).
2.3. Run: `go tool buf lint`, the unit tests. Expect exit 0.

**Phase 3: Launcher and harness**

3.1. `internal/launcher`: fetch, check, prepare, start, stop for both engines; the pipe (AC13).
3.2. `internal/labtest`: one service with its engine; the `gateway` and `tool` clients; the raw dialer; the restart hook.
3.3. Run: their tests. Expect exit 0, nothing left running.

**Phase 4: Services**

4.1. `accounts` on MongoDB, then `trading` on MySQL (both pools), then `notifications` on SQLite: health, reset, pattern RPC, integration test — one commit each (AC6, AC7).
4.2. Run: each service's integration tests with `-race`. Expect exit 0.

**Phase 5: Schema and gateway**

5.1. `gql/`: `tools/parity snapshot` from VCX-nestjs on other ports; schema, snapshots, Go-only lists.
5.2. `gateway`: gqlgen, clients, hardened helpers, every operation as a stub, health, reset; stub-service tests (AC7, AC9, AC11).
5.3. Run: gateway tests; `go tool parity check`. Expect exit 0.

**Phase 6: The lab**

6.1. `tools/start` and the ordering; the stop check; `tests/e2e/` (AC8, AC10, AC12, AC14, AC18).
6.2. Run: `GOWORK=off go test -tags e2e ./tests/e2e/...`. Expect exit 0.

**Phase 7: Ground truth, collections, CI, docs**

7.1. `catalog/` (two fields of its schema as [OQ-5](05-completion-and-prompt.md#10-open-questions) is answered) and `tools/{scenario,audit,coverage,size}` (AC16).
7.2. The companion PR on VCX-nestjs (D-12).
7.3. `postman/` and the Newman script (AC17).
7.4. CI (AC19).
7.5. Documentation from the run log (AC20).
7.6. Run: the whole of §6 from a clean clone in a temporary directory; `git diff main --stat` (AC21).

### Skeleton: `module layout`

```text
go.mod                      # root: tool directives, tools/, tests/
internal/<lib>/go.mod       # seven shared modules, their files as the port map names them (D-14)
proto/go.mod                # common/v1 + <service>/v1, generated code beside
<service>/go.mod            # replace ../internal/<lib>, replace ../proto
<service>/cmd/<service>/main.go
<service>/internal/server/  # the gRPC server; server.go holds New
<service>/internal/api/     # the handlers, methods of *api.Server, one per RPC
<service>/internal/store/   # the store, seeded at start
<service>/test/             # integration tag
gateway/server/             # the HTTP listener and the GraphQL server; each hardened value in a file of its own
gateway/graph/              # a resolver's code in its domain file; generated/ is gqlgen's, committed
gateway/rest/               # the REST handlers
gateway/clients/            # the three gRPC clients; graph_call.go and rest_call.go
```

The packages and files are the port map's for everything it names, as [D-14](02-decisions-and-rules.md#d-14--the-skeleton-sits-where-the-port-map-puts-it) says: Step 1 lays the safe side where Step 2 will find it.
