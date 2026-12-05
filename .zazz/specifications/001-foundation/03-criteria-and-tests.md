# 001-foundation, part 3 — criteria and tests

*Sections 6 and 7 of the specification's [index](README.md).*

## 6. Acceptance Criteria

- **AC1** — **Modules build alone.** For every module, `GOWORK=off go build ./...` and `GOWORK=off go vet ./...` exit 0 from its directory; no `go.work` is tracked; every requirement is exact and `go.sum` committed. And what the ADR's verified facts leave to Step 1 is done once, as [ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md) says: one service built with an older version of a module than its sibling, each with `GOWORK=off`, and `go version -m` of the two binaries showing each its own version. That is a run in a scratch checkout, and nothing of it is committed (INVARIANT 4). Verified by: `go tool each -- go build ./...`, `go tool each -- go vet ./...`, `tests/modules_test.go`; the recorded run, in the PR and under the ADR's verified facts.
- **AC2** — **The star in the module graph.** No service module requires another service module; only the gateway imports a generated client; a service constructs no `net.Dialer`, `net.Resolver` or `http.Client` except through `internal/labnet`; a deliberate violation in a scratch branch fails. Verified by: `tests/modules_test.go` and `tests/imports_test.go`, one package of two files (SC10, NFR-13, NFR-14), and one recorded failing run.
- **AC3** — **Static checks.** `gofmt -l` prints nothing and `staticcheck` reports nothing in every module. Verified by: the two `each` commands.
- **AC4** — **Protos.** `buf lint` clean; `buf generate` leaves a fresh clone unchanged; the generator pair recorded. Verified by: the commands and an empty `git status --porcelain`.
- **AC5** — **Shared modules.** Each has passing unit tests, among them: `rpcauth` refuses a token signed with `none` or RS256, a revoked session, a wrong internal token (compared in constant time), a certificate name not in the method's table, and turns a panic into `codes.Internal`; `labnet`'s guarded client refuses a name that resolves to a blocked address on the dial, not the lookup; `labtls` makes certificates a TLS 1.3 handshake accepts and refuses one from another authority; `labdata` equals the committed list taken from VCX-nestjs. Verified by: `go tool each -- go test ./...` over `internal/`.
- **AC6** — **Every service starts alone.** For each service the harness starts it with its own engine on a free port; `grpc.health.v1` answers `SERVING` over mTLS; the listener is exactly `127.0.0.1`; the pattern RPC returns the seeded record; a call without a client certificate fails the handshake; the `tool` certificate is refused `PermissionDenied`. Verified by: `<service>/test/app_test.go` (integration tag).
- **AC7** — **Authentication.** `accounts.CurrentUser` answers `Unauthenticated` without a token and the seeded user with one; `GetUser` refuses a `USER` token with `PermissionDenied`; through the gateway the same calls answer `UNAUTHENTICATED` / `FORBIDDEN` and `401` / `403`. Verified by: `accounts/test/app_test.go`, `gateway/test/auth_test.go`.
- **AC8** — **The graph.** `me { id email orders { id } alerts { id } }` with alice's token is answered from all three services. Verified by: `tests/e2e/graph_test.go`.
- **AC9** — **The whole API as stubs; parity green.** Every operation of the schema and every route of the route lists is served; non-pattern ones answer `NOT_IMPLEMENTED` / `501` in VCX-nestjs's error shape; `go tool parity check` exits 0, and exits 1 with one field removed from the served schema or one route from the mux. Verified by: `tools/parity` tests and one recorded failing run of each.
- **AC10** — **mTLS on every hop.** Every gateway call reaches its service over TLS 1.3 with the `gateway` certificate; a TLS 1.2 client is refused by every service; the launcher's probe uses the `launcher` certificate and can call nothing else. Verified by: `tests/e2e/transport_test.go`.
- **AC11** — **Errors and deadlines.** A service's `ErrorDetail` reaches REST as VCX-nestjs's body with its status and GraphQL as `extensions.code`; a stub service that never answers gives `SERVICE_UNAVAILABLE` after 10 s, no retry. Verified by: `gateway/test/errors_test.go`.
- **AC12** — **Health and reset.** `GET /api/v1/health` answers one entry per service and store, no version, no environment value; after seeded data is changed, `POST /api/v1/lab/reset` restores exactly the fake data, identifiers included, and names a service that failed. Verified by: `tests/e2e/lab_test.go`.
- **AC13** — **Engines.** Both are fetched, checked against their digests and started before any listener; a corrupted cached binary is refused and fetched again; a platform without a digest is refused by name. Verified by: `internal/launcher` tests; size and warm-start time in repository-layout §3.
- **AC14** — **Clean stop; nothing leaves.** After the end-to-end suite stops the lab, and after `go tool start` receives `SIGINT`: no `mongod` or `mysqld`, no temporary directory, no certificate file; no process killed; every service's outbound record holds only loopback. Verified by: the stop check of every end-to-end file and one recorded interrupted run (SC1, SC13, FR-7.6).
- **AC15** — **Secrets of a run.** `JWT_SECRET`, `INTERNAL_SERVICE_TOKEN` and every service's private key are generated at start and never written. The one key on disk is the `tool` key: beside the `tool` certificate and the authority's certificate, in `<tmp>/vcx-run-<pid>/tls/`, for a person's client ([OQ-2](05-completion-and-prompt.md#10-open-questions), approved 2026-12-04), and removed at stop. A service started without the secrets refuses to listen. Verified by: `internal/labconfig` and `internal/launcher` tests; a recorded `find` of the temporary directory during a run, showing those three files under `tls/` and, the engines' own files aside, no other certificate or key of the lab's.
- **AC16** — **Ground truth.** `go tool scenario check` exits 0 and fails on a duplicate ID, an entry whose `source` does not exist, an entry with neither counterpart nor hardened value, and an active entry without `span`; `scenario update` leaves the files byte-identical; `go tool audit check` exits 0 with a reachability value on every row; `audit update` exits 1 when an advisory the snapshot holds is gone and `--retire <id>` did not name it; `size check` exits 0. `coverage check` carries SC4 and SC7 ([D-11](02-decisions-and-rules.md#d-11--ground-truth-tools-in-go)), proved by its tests on a catalogue and a snapshot built to satisfy them; over the three committed entries it exits 1, as it must while no category has a scenario or a pin (INVARIANT 1, INVARIANT 4). Verified by: the commands and their tests; the `coverage check` exit of 1, recorded in the run log.
- **AC17** — **One command per suite.** Unit, integration, end to end, Newman and parity each run with one command and exit 0. Verified by: the commands as Step 1 made them.
- **AC18** — **The launcher.** `go tool start` fetches what is missing, makes the authority, starts the three services in parallel, waits for each over mTLS, starts the gateway, waits for `/api/v1/health`, prints the URLs and the person's files; interrupted, it stops in the order of service-communication §11 and exits 0. Verified by: a recorded run.
- **AC19** — **CI.** `.github/workflows/ci.yml` runs on pull requests and `main`: format, vet, staticcheck, unit, integration, end to end, Newman, parity, ground truth in its own job, `govulncheck` as information. Verified by: a green run on this PR.
- **AC20** — **Documentation.** `docs/setup-and-testing.md` exists and every command in it was run first; `AGENTS.md` "Repository commands" names exactly the commands that exist. Verified by: review against the run log.
- **AC21** — **Scope clean.** `git diff main --stat` lists only the paths of §3. Verified by: the command.

---

## 7. Test Strategy

Test value rule: every automated test below must prove an AC, invariant, public contract, realistic edge case, regression, or named risk. Prefer compact matrices that cover multiple realistic edge cases at the same behavior boundary. Do not add duplicate, mock-only, unrealistic permutation, or coverage-padding tests. If nearby coverage already proves an AC or edge case, cite it here instead of adding a new test.

Test contract rule: this section defines the required test intent, reference data, realistic edge cases, and verification layer before implementation starts. Implementers may adapt local mechanics, but they must not weaken or rewrite this coverage to make the implementation pass. Material changes require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

Reference data sources:

- `internal/labdata` — the only source of fake data, copied from VCX-nestjs `libs/lab-data`.
- `tests/vcx-nestjs-lab-data.json` — the committed list from VCX-nestjs that AC5 compares with.
- `catalog/catalog.json` with three retired entries; negative cases built in memory by the tests; and a catalogue and a snapshot built in memory that satisfy SC4 and SC7, since the committed ones cannot in Step 1.
- `tests/expected-audit.json` — written by `go tool audit update` on the day of the run.
- `gql/vcx-nestjs.*.json` — the snapshots, with their source commit.

Automated tests:

- `internal/labconfig` `TestLoadRefusesMissingSecret` — AC15: missing or short `JWT_SECRET` and `INTERNAL_SERVICE_TOKEN`, each named in the error.
- `internal/rpcauth` interceptor matrix — AC5: `none`/RS256/expired/revoked tokens, wrong internal token, unknown certificate name, panic → `Internal`; unary and stream.
- `internal/labnet` guarded-client matrix — AC5: blocked loopback, private, link-local and allowlisted addresses, decided at the dial.
- `internal/labtls` — AC5, AC10: TLS 1.3 accepted, 1.2 refused, foreign authority refused, names checked.
- `<service>/test/app_test.go` — AC6, AC7 per service.
- `gateway/test/{auth,errors}_test.go` against stub services — AC7, AC9, AC11.
- `tests/e2e/{graph,transport,lab}_test.go` — AC8, AC10, AC12, AC14.
- `tests/modules_test.go` and `tests/imports_test.go`, one package — AC1, AC2.
- `tools/*` tests — AC9 (parity), AC16 (scenario, audit, coverage, size).

Existing coverage intentionally reused:

- N/A — no code before this step.

Manual verification:

- One interrupted `go tool start` run (AC14, AC18), recorded.
- One `find` of the run's temporary directory during a run (AC15): the three files under `tls/`, and, the engines' own files aside, no other certificate or key of the lab's.
- One failing run of each negative case of AC2 and AC9.
- One run of ADR-001's proof (AC1), in a scratch checkout that is never committed, with `go version -m` of both binaries recorded.
- One `coverage check` over the committed catalogue, exiting 1 (AC16), recorded.
