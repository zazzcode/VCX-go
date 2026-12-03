# 001-foundation, part 3 — criteria and tests

*Sections 6 and 7 of the specification's [index](README.md).*

## 6. Acceptance Criteria

Each names the command or the test that proves it; the command's exit code is read and recorded in the run log.

- **AC1 — Modules build alone.** For every module (root, `proto`, the seven under `internal/`, the four services), `GOWORK=off go build ./...` and `GOWORK=off go vet ./...` exit 0 from its directory; no `go.work` is tracked; every requirement is an exact version and `go.sum` is committed. Verified by: `go tool each -- go build ./...`, `go tool each -- go vet ./...`, `tests/modules_test.go`.
- **AC2 — The star in the module graph.** No service module requires another service module; only the gateway imports a generated client (`accountsv1.NewAccountsClient` and its siblings); a service imports no `net.Dialer`, `net.Resolver` or `http.Client` constructor except through `internal/labnet`. A deliberate violation in a scratch branch fails the test. Verified by: `tests/modules_test.go` (SC10, NFR-13, NFR-14) and one recorded failing run.
- **AC3 — Static checks.** `gofmt -l` prints nothing, `staticcheck` reports nothing, in every module. Verified by: the two `each` commands.
- **AC4 — Protos.** `buf lint` is clean; `buf generate` leaves the tree unchanged after a fresh clone; the generator pair is recorded. Verified by: the commands and `git status --porcelain` empty after them.
- **AC5 — Shared modules.** Each of the seven has unit tests that pass, among them: `rpcauth` refuses a token signed with `none` or RS256, a revoked session, a wrong internal token (in constant time), a certificate name not in the method's table, and turns a panic into `codes.Internal`; `labnet`'s guarded client refuses a URL whose name resolves to a blocked address on the dial, not on the lookup; `labtls` makes certificates a TLS 1.3 handshake accepts and refuses one from another authority; `labdata` equals the committed list taken from VCX-nestjs. Verified by: `go tool each -- go test ./...` over `internal/`.
- **AC6 — Every service starts alone.** For each of `accounts`, `trading`, `notifications`: the harness starts it with its own engine on a free port; `grpc.health.v1` answers `SERVING` over mTLS; the listener's address is exactly `127.0.0.1`; the pattern RPC returns the seeded record; a call without a client certificate fails the handshake; a call with the `tool` certificate to the pattern RPC is refused `PermissionDenied`. Verified by: `<service>/test/app_test.go`, integration tag.
- **AC7 — Authentication.** On `accounts`, `CurrentUser` answers `Unauthenticated` without a token, and the seeded user with one; `GetUser`, the second pattern RPC, refuses a `USER` token with `PermissionDenied`. Through the gateway the same calls answer `UNAUTHENTICATED` / `FORBIDDEN` and `401` / `403`. Verified by: `accounts/test/app_test.go`, `gateway/test/auth_test.go`.
- **AC8 — The graph.** One query whose fields come from all three services is answered (`me { id email orders { id } alerts { id } }` with alice's token). Verified by: `tests/e2e/graph_test.go`.
- **AC9 — The whole API as stubs; parity green.** Every operation of `gql/schema.graphql` and `gql/go-only.graphql` and every route of the two route lists is served; the non-pattern ones answer `NOT_IMPLEMENTED` / `501` in VCX-nestjs's error shape. `go tool parity check` exits 0 against a started gateway, and exits 1 when one field is removed from the served schema or one route from the mux. Verified by: `tools/parity` tests and one recorded failing run of each.
- **AC10 — mTLS on every hop.** Every gateway call reaches its service over TLS 1.3 with the `gateway` certificate; a TLS 1.2 client is refused by every service; the launcher's health probe uses the `launcher` certificate and can call nothing else. Verified by: `tests/e2e/transport_test.go`.
- **AC11 — Errors and deadlines.** A service's `ErrorDetail` reaches REST as VCX-nestjs's body with its status and GraphQL as `extensions.code`; a stub service that never answers gives `SERVICE_UNAVAILABLE` after 10 s with no retry. Verified by: `gateway/test/errors_test.go`.
- **AC12 — Health and reset.** `GET /api/v1/health` answers one entry per service and store, no version and no environment value; after seeded data is changed, `POST /api/v1/lab/reset` restores exactly the fake data, identifiers included, and names a service that failed. Verified by: `tests/e2e/lab_test.go`.
- **AC13 — Engines.** Both engines are fetched into the cache, checked against their digests, and started before any listener; a corrupted cached binary is refused and fetched again; a platform without a digest is refused by name. Verified by: `internal/launcher` tests; the download size and warm-start time recorded in repository-layout §3.
- **AC14 — Clean stop and nothing leaves.** After the end-to-end suite stops the lab, and after `go tool start` receives `SIGINT`: no `mongod` or `mysqld` process, no temporary directory, no certificate file remain; no process had to be killed; every service's outbound record holds only loopback. Verified by: the stop check of every end-to-end file, and one recorded interrupted run (SC1, SC13, FR-7.6).
- **AC15 — Secrets of a run.** `JWT_SECRET`, `INTERNAL_SERVICE_TOKEN` and every private key are generated at start and never written to disk (except what A3's answer allows); a service started without them refuses to listen. Verified by: `internal/labconfig` and `internal/launcher` tests; a recorded `find` of the temporary directory during a run.
- **AC16 — Ground truth.** `go tool scenario check` exits 0 and fails on a duplicate ID, an entry whose `source` does not exist, an entry with neither counterpart nor hardened value, and an active entry without `span`; `scenario update` leaves the committed files byte-identical; `go tool audit check` exits 0 and the snapshot carries a reachability value on every row; `go tool coverage check` and `go tool size check` exit 0. Verified by: the commands and their tests.
- **AC17 — One command per suite.** Unit, integration, end to end, Newman and parity each run with one command and exit 0. Verified by: the commands of [part 2](02-decisions-and-rules.md#the-planned-commands) as Step 1 made them.
- **AC18 — The launcher.** `go tool start` fetches what is missing, makes the authority, starts the three services in parallel, waits for each over mTLS, starts the gateway, waits for `/api/v1/health`, prints the URLs and the path of the person's files; interrupted, it stops in the order of [service-communication §11](../../architecture/service-communication.md#11-startup-order) and exits 0. Verified by: a recorded run.
- **AC19 — CI.** `.github/workflows/ci.yml` runs on pull requests and on `main`: format, vet, staticcheck, unit, integration, end to end, Newman, parity, ground truth in its own job, `govulncheck` as information. Verified by: a green run on this pull request.
- **AC20 — Documentation.** `docs/setup-and-testing.md` exists and every command in it was run before it was written; `AGENTS.md` "Repository commands" names exactly the commands that exist. Verified by: review against the run log.
- **AC21 — Scope clean.** `git diff main --stat` lists only the paths of §3. Verified by: the command.

## 7. Test Strategy

**Test value rule:** every test below proves an acceptance criterion, an invariant or a named risk. No test asserts only that a function was called.

**Test contract rule:** the intent of each test is the contract; names and mechanics may adapt. Coverage may not be weakened to make an implementation pass.

| Layer | Where | Proves |
| --- | --- | --- |
| Unit | beside the code in every module | AC5; the error mapping and the helpers of AC11, AC12 |
| Integration | `<service>/test/`, tag `integration` | AC6, AC7: one service, its engine, the harness's clients |
| Gateway | `gateway/test/`, against stub services built from the generated code | AC7, AC9, AC11 |
| End to end | `tests/e2e/`, tag `e2e`, the launcher's own code | AC8, AC10, AC12, AC14 |
| Repository | `tests/modules_test.go`, `tools/*` tests | AC1, AC2, AC16 |
| API collection | `postman/`, Newman | AC17: the environment and one health request per folder |

**Reference data:** `internal/labdata` (the only source of fake data); `tests/vcx-nestjs-lab-data.json`, the committed list from VCX-nestjs that AC5 compares with; `catalog/catalog.json` with the three retired entries (negative cases built in memory by the tests); `tests/expected-audit.json` written by `go tool audit update` on the day of the run.

**Markers:** none — no scenario in this step. The harness's restart hook is tested with a test-only service binary that exits on request.
