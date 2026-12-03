# 001-foundation, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

## 8. TDD Entry Point + Prescriptive Execution Sequence

The sequence is derived from §6 and §7.

### TDD Entry Point

The first test that must fail, then pass: in `internal/labconfig`, **loading the environment without `JWT_SECRET` returns an error that names `JWT_SECRET`**, and loading it with a `JWT_SECRET` shorter than 32 bytes returns an error that names its length. It is the smallest piece every process depends on, and it proves AC15's refusal before any process exists.

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer one. Log each deviation. Commit and push at the end of every numbered step that is green (the `spec-driven` checkpoints).

| # | Step | Done when |
| --- | --- | --- |
| 1 | This specification revised and committed; the draft PR opened | The owner's greenlight in the PR |
| 2 | The root module with the `tool` directives; `tools/each`; `tests/modules_test.go` with the rules of AC1 and AC2, failing on the empty tree only where a module is missing | `go tool each -- go vet ./...` runs over what exists |
| 3 | `internal/labconfig` (the TDD entry point first), `internal/labdata` with the comparison to VCX-nestjs's list | AC5 for the two |
| 4 | `internal/labtls`: the authority, the five kinds of certificate, server and client credentials, TLS 1.3 | AC5 for `labtls` |
| 5 | `proto/`: `buf.yaml`, `buf.gen.yaml`, `common/v1/`, the three skeleton services; generate; record the generator pair | AC4 |
| 6 | `internal/rpcauth`: the four interceptors, unary and stream | AC5 for `rpcauth` |
| 7 | `internal/labnet`: the recorded dialer and resolver, the guarded client | AC5 for `labnet` |
| 8 | `internal/launcher`: fetch, check, prepare, start, stop for both engines; the pipe that hands a child its material | AC13 |
| 9 | `internal/labtest`: start one service with its engine; the `gateway` and `tool` clients; the raw dialer; the restart hook | Its own tests, with a test-only binary |
| 10 | `accounts` skeleton with MongoDB, then `trading` with MySQL (both pools), then `notifications` with SQLite: each with health, reset, the pattern RPC, its integration test | AC6, AC7 for each, one commit per service |
| 11 | `gql/`: `tools/parity snapshot` against a VCX-nestjs started on other ports; the schema and the two snapshots committed; the Go-only lists from the specifications | The snapshot files and their source commit |
| 12 | `gateway`: gqlgen config and generation; the clients; `graphCall` and `restCall` (hardened); every resolver and route as a stub; the pattern ones answering; health, reset; its stub-service tests | AC7, AC9, AC11 |
| 13 | `tools/start` and the launcher's ordering; the stop check; `tests/e2e/` | AC8, AC10, AC12, AC14, AC18 |
| 14 | `catalog/` with the schema and the three retired entries; `tools/scenario`, `tools/audit`, `tools/coverage`, `tools/size` and their tests; the snapshots | AC16 |
| 15 | The companion PR on VCX-nestjs (A7), linked from this PR | The PR's URL in the run log |
| 16 | `postman/`: the environment and one folder per service; the Newman script | AC17 |
| 17 | CI | AC19, green on the PR |
| 18 | `docs/setup-and-testing.md`, `README.md`, `AGENTS.md` "Repository commands", `SECURITY.md`, from the run log | AC20 |
| 19 | The whole of §6 run once more from a clean clone in a temporary directory; `git diff main --stat` | AC21; the PR body's evidence |

### Skeletons

The skeletons are the pattern every builder of Step 2 copies, so they are written as the finished services will be: the handler calls `protovalidate` first; the store method takes a `context.Context`; the error is a status with an `ErrorDetail`; the integration test starts the service alone and calls it with the harness's `gateway` client. A builder adds RPCs beside the pattern one and changes nothing in it without the lead.
