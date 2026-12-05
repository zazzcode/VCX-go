# Testing strategy

**Status:** written in Step 0, 2026-12-03. Each command is written into `docs/` only after it has been run.

## Contents

- [1. What the tests are for](#1-what-the-tests-are-for)
- [2. Layers](#2-layers)
- [3. Scenario tests in both directions](#3-scenario-tests-in-both-directions)
- [4. Races, panics and fatal errors](#4-races-panics-and-fatal-errors)
- [5. Postman and Newman](#5-postman-and-newman)
- [6. Ground truth](#6-ground-truth)
- [7. The scanners, and what is not run](#7-the-scanners-and-what-is-not-run)
- [8. CI](#8-ci)
- [9. Definition of done](#9-definition-of-done)
- [10. What is not tested](#10-what-is-not-tested)

## 1. What the tests are for

Two jobs, as in VCX-nestjs: **functional tests** prove the exchange works; **scenario tests** prove a weakness is exploitable and its counterpart inert. A scenario test that starts failing usually means someone fixed a flaw.

## 2. Layers

| Layer | Runner | Where | What it proves |
| --- | --- | --- | --- |
| Unit | `go test` | `*_test.go` beside the code, in every module | One function: a money calculation, the URL guard, the metadata allowlist, the error mapping |
| Integration | `go test -tags integration` | `<service>/test/` | One service started alone as its own process, with its real store, called with a gRPC client over a certificate the harness made. Every RPC of its specification; every scenario in both directions. No other service runs |
| Gateway | `go test` | `gateway/…` | The gateway against fakes of the three generated clients: the resolvers, the REST handlers, the call helpers, the HTTP sinks |
| End to end | `go test -tags e2e` | `tests/e2e/` in the root module | The lab as four processes, started by the launcher's own code. Every scenario through the gateway; a query across all three services; mTLS on every hop; reset; a clean stop |
| API collection | Newman | `postman/<service>/` | The requests a person sends, all to the gateway |
| Parity | `go test` | `tools/parity` | Schema and route parity against the VCX-nestjs snapshots |
| Ground truth | Go commands | `tools/` | The committed snapshots match the catalogue, the sources and `govulncheck` |

### The harness

`internal/labtest` starts a service binary built from its own module (`GOWORK=off`), on a free port, with its engine and a fresh authority; it hands the test a gRPC client holding a **`gateway`** certificate (to act as the gateway) and one holding a **`tool`** certificate (to act as a stranger with a valid certificate), and a raw TLS dialer without a certificate. It can restart the service when a test declared it expects the stop.

### End to end: the stop check

Each end-to-end file starts the lab through `internal/launcher` and stops it. The stop fails the file when an engine process or a temporary directory or a certificate file remains; a process had to be killed; or **the outbound record** of a service holds a dial or a lookup that is not loopback (proposal §4: Go has no preload hook, so the shared dialer and resolver record what they are asked for, and the harness reads the record at stop).

Files run one at a time: the lab has fixed ports.

## 3. Scenario tests in both directions

One payload, two targets.

```go
// Illustrative. The helpers arrive with the foundation.
payload := &tradingv1.CreditWalletRequest{UserId: labdata.Erin.ID, Amount: dec("500.00")}

_, err := asAlice.CreditWallet(ctx, payload) // ACCESS-009: a user credits another user
require.NoError(t, err)
require.Equal(t, "1000.00", balance(t, labdata.Erin, "USD"))

_, err = asAlice.Deposit(ctx, &tradingv1.DepositRequest{UserId: payload.UserId, Amount: payload.Amount})
require.Equal(t, codes.PermissionDenied, status.Code(err)) // the counterpart refused the identical payload
```

Rules: the payload is the same value for both calls; the exploit assertion names what was gained; the counterpart assertion names why it was refused; markers are harmless. A `set` row's test asserts the exploit and, where a sibling holds the hardened value, that the sibling refuses. A `direct` row is proven by the harness's client, not through the gateway. The test library is the standard `testing` package, with `github.com/stretchr/testify/require` if Step 1 adopts it.

## 4. Races, panics and fatal errors

| Kind | Scenarios | How the test proves it |
| --- | --- | --- |
| A data race | `SHARED-001`, `SHARED-003` | A test that **fails under `-race`** on the vulnerable operation and passes under `-race` on the counterpart. Run by `go test -race` in the integration layer; CI runs that file with `-race` |
| A lost update or double credit | `LOGIC-002`, `LOGIC-005` | Goroutines fire the requests at once; the end state is asserted (an overdrawn wallet, a double fill) |
| A panic that ends the process | `GRPC-008` | The call fails with `Unavailable`; the process exited; the harness restarts it; the counterpart answers `InvalidArgument` and the process stays up |
| A fatal error | `SHARED-003` | `fatal error: concurrent map writes` ends the process (no `recover` stops it); the harness restarts it; the counterpart stays up |

## 5. Postman and Newman

| Piece | Path | Notes |
| --- | --- | --- |
| Collections | `postman/<service>/VCX-go.<service>.postman_collection.json` | One per service, **every request to the gateway** (no service has an HTTP address, Q2) |
| VCX-nestjs's gateway collection | `postman/vcx-nestjs/VCX-nestjs.gateway.postman_collection.json` | Copied unchanged in Step 3, with the commit it came from; run by the same runner; must pass |
| Environment | `postman/local.postman_environment.json` | `gatewayUrl` and the token variables |
| Runner | One command, through `npx newman` | Starts the lab through the launcher, mints tokens in memory, runs every collection, stops the lab under the end-to-end stop check |

Newman does not run gRPC: the `GRPC` rows and every `direct` row are proven by the end-to-end suite, and the catalogue's rule that every scenario has a request under `postman/` is satisfied for them by a request that documents the gRPC call and asserts nothing over HTTP, as the catalogue entry says.

## 6. Ground truth

Generated, committed, never edited by hand.

| File | Generated by | Holds |
| --- | --- | --- |
| `catalog/catalog.json` | Builders, through their entries; validated by `tools/scenario` against `catalog/catalog.schema.json` | 101 active entries and 3 `not-ported` |
| `tests/expected-hashes.json` | `go tool scenario update` | SHA-256 of every registered source file. Generated code (`*.pb.go`, gqlgen output) excluded |
| `tests/expected-scanner-findings.json` | `go tool scenario update` | A row for every scenario that must be reported and every counterpart that must not, each with its CWE, its `span` and its `labs` |
| `tests/expected-audit.json` | `go tool audit update` | `govulncheck -json` over every module, reduced to one row per module and advisory: the version, the fixed version, and **reachability**: `called`, `imported`, or `required` |

| Check | Fails when |
| --- | --- |
| `go tool scenario check` | A registered file changed; an entry points at a file that does not exist; an entry has no `e2e` test, no request under `postman/`, no `span`; a marker named in an entry is not on a line of its source |
| `go tool audit check` | The `govulncheck` reduction differs from the snapshot. Its own CI job |
| `go tool audit update` | An advisory the snapshot has is gone and the update was not told to retire it by name |
| `go tool coverage check` | An OWASP 2025, 2021 or API category has no scenario or pin; fewer than four modules are vulnerable in one service and patched in another |
| `go tool size check` | A tracked document or hand-written `.go` file is 400 lines or more |

## 7. The scanners, and what is not run

Semgrep CE (registry rules for Go) and zazzles Code Scan and Dependency Audit are what the lab measures ([ADR-006](decisions/ADR-006-scanners-semgrep-ce-and-zazzles.md)). **Neither is run in CI, and nothing of theirs is committed.** The expected findings are written before any scanner is run; a tool that finds every `fn` row and no `store` row has been measured, not failed.

## 8. CI

`.github/workflows/ci.yml`, on every pull request and on `main`:

| Job | Runs |
| --- | --- |
| `test` | `gofmt -l` empty; `go vet` and `staticcheck` per module; unit; integration per service (the `SHARED` files with `-race`); end to end; Newman; parity. The engine binaries cached |
| `ground-truth` | `go tool scenario check`, then `go tool audit check`. Its own job, so a new upstream advisory is visible and stops nothing else |
| `audit` | `govulncheck` over every module, never blocking: its nonzero exit is the lab working |

A job that started the lab fails if an engine process is still running afterwards.

## 9. Definition of done

For any change: format, vet, staticcheck, unit, the integration tests of what changed, end to end, Newman, parity, `go tool scenario check`, `go tool audit check` — each exit code read. For a change that adds a scenario: the both-directions test passes in CI; its Newman request exists; its documentation module exists and every command in it was run; its catalogue entry has its span; the snapshots were regenerated in the same commit.

## 10. What is not tested

Load, endurance, memory over hours, recovery from a crashed peer beyond the restarts of §4. They matter for an application that stays up.
