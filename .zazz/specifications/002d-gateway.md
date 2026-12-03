# `gateway` — Deliverable Specification

**Worktree / branch:** `phase-2d-gateway` · **Base:** `main`, once Step 1 is merged
**Deliverable:** Step 2d, the `gateway` service complete against its [service specification](../project/services/gateway.md)
**Project Owner / Deliverable Owner:** @zazzcode · **Lead Agent:** the coordinator of Step 2 · **Implementor:** the `gateway` builder (`.zcode/agents/service-builder.md`)
**Review artifact:** one draft PR against `main`, this specification as its first commit
**Shared run log:** `.zazz/ephemeral/002d-gateway-run-log.md` (local only, ignored by Git)
**Drafted:** 2026-12-03, in Step 0. **Revised** as the first commit of `phase-2d-gateway` against the merged Step 1 (its commands, paths and pattern RPC) and the port map; approved there. Standards index: none adopted — AGENTS.md stands in.

## 0. Capability

The `gateway` of VCX-go as its service specification defines it: every resolver of the one schema and every REST route — its own, the services', the Go-only ones — calling the RPC its service specification names and answering in VCX-nestjs's shape; the two call helpers; the three gRPC clients; and each of its 26 scenarios exploitable with a harmless marker and refused by its protected counterparts or its hardened setting, with tests, documentation modules and catalogue entries. Parity stays green.

## 1. Required reading

The [service specification](../project/services/gateway.md), all of it — the contract; its rows in the port map (`.zazz/project/port-map/`, written at the end of Step 0) (file and function of every sink and counterpart); [implementation plan §4](../project/implementation-plan.md#4-step-2--the-services-in-parallel); [API design](../architecture/api-design.md), all; [service communication](../architecture/service-communication.md) §2, §8, §9; [ADR-011](../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md), [ADR-014](../architecture/decisions/ADR-014-one-http-idiom.md); the three other service specifications §4–5, for the RPC behind every operation; [security model](../architecture/security-model.md) §4–6; [testing strategy](../architecture/testing-strategy.md) §2; [ADR-012](../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md). Step 1's pattern (the health route, the cross-service query, the stubbed resolvers and routes) is the shape to copy.

## 2. Invariants

Those of [AGENTS.md](../../AGENTS.md), restated in the PR body: a flaw is never fixed; a pin is never upgraded; a counterpart is a scoped claim; the safety rails stay (loopback, the recorded dialer, harmless markers); generated ground truth is never hand-edited; names stay neutral. And the four rules that are new in Go: metadata is the request; a `GRPC` counterpart is an interceptor or a server option, not a comment; an HTTP response sink is the gateway's; a Go-only operation is listed or parity fails.

## 3. Scope and review shape

**Written:** `gateway/`, `postman/gateway/`, `docs/vulnerabilities/{access,config,cookie,err,gql,grpc,info,redir,res,shared,tls,xss}/` (one module per scenario of §6), `.zazz/ephemeral/002d-gateway-catalogue.json` (its entries, merged by the lead). **By command only:** `go tool gqlgen generate` (rewrites `gateway/graph/generated/` only); `go tool audit update` if a module is added. **Read, never written:** everything the lead owns (`internal/`, `proto/common/`, `gql/`, `catalog/`, `tests/`, `tools/`, CI, `AGENTS.md`); `proto/` (built against the services' pushed protos); `gql/schema.graphql` is the parity contract and changes only with the lead. **Out of scope:** verifying tokens (the services do), any service's store, a cache, persisted queries, subscriptions, anything that only matters for an application that stays up.

## 4. Decisions

1. **Built against pushed protos and stub services.** Each service builder pushes its `.proto` first; until a service's proto is pushed, its resolvers stay stubs. Unit and gateway tests run against stub gRPC servers built from the generated code, recording the metadata and context each call arrived with. A later RPC change reaches this branch through the lead.
2. **`graphCall` and `restCall`** become what the service specification §5 says: `graphCall` the allowlist and `context.Background()` (`GRPC-007`); `restCall` every header copied and the request's context (`GRPC-003`). Neither copies an incoming `x-internal-token`.
3. **`GET /api/v1/me/summary`** (Go only) calls `accounts.Me` through `restCall`, so a client's `x-user-id` reaches it (`ACCESS-005`), and `trading.MyWallet`; its handler keeps the claims on a field of a shared value (`SHARED-001`).
4. **`DELETE /api/v1/admin/sessions/{userId}`** (Go only) calls `accounts.RevokeSessions` as the system after a role check that writes 403 and does not return (`ERR-002`).
5. **`giftOrder`** calls `accounts.GetUser` for `toUserId`, then `trading.PlaceOrder` as the system with `owner_id: toUserId` (`GQL-006`).
6. **The batch transport** (`GQL-003`) is a hand-written `graphql.Transport` that accepts a JSON array; its counterpart refuses arrays and caps aliased root fields.
7. **`/debug/pprof/`** is mounted on the public mux by a blank import (`CONFIG-004`); the counterpart, `/api/v1/admin/diagnostics`, is on no pprof listener. The route list already names it (A8).
8. **Error mapping** as [service-communication §9](../architecture/service-communication.md#9-deadlines-failures-and-errors); the REST body is VCX-nestjs's (`statusCode`, `message`, `error`), checked against the VCX-nestjs collection's expectations where they exist.
9. **Documentation reproductions** with curl against `go tool start` once the services a row needs are merged; until then against the gateway started with stub services by the harness, recorded in the run log, and run again in Step 3.

## 5. Agent implementation rules

AGENTS.md and the brief: commit and push at every green step (the `spec-driven` checkpoints); only this worktree and branch; every Go command with `GOWORK=off` from `gateway/`; run this module's unit and integration tests, `gofmt`, `go vet`, `staticcheck`, and `go tool scenario check` against the ephemeral catalogue; the end-to-end suite is the lead's. Halt and ask when a shared file blocks a scenario, when a row cannot be built where the port map places it, or when a count of the service specification cannot hold. Run log appended per step, never rewritten.

## 6. Scenarios (26)

One both-directions test per row: the identical payload to the vulnerable operation and to each counterpart; the exploit assertion names what was gained, the counterpart assertion why it was refused. A setting's test asserts the exploit and names the hardened value. The operation, sink, CWE, OWASP and span of each row are the [service specification's](../project/services/gateway.md#7-scenarios--26); the payloads are refined here and may be refined again in the revision.

| ID | Operation | Payload → gained | Counterpart refuses it | Test |
| --- | --- | --- | --- | --- |
| GQL-001 | `POST`, `GET /graphql` | the full schema read without a token | Hardened: both for the admin role only | `gateway/test/scenarios/gql_test.go` |
| GQL-002 | `POST /graphql` | a nested query of depth 20 answered | Hardened: a complexity limit and a depth rule | `gateway/test/scenarios/gql_test.go` |
| GQL-003 | `POST /graphql` | one hundred `signIn` operations in one array | Hardened: the array refused, aliased root fields capped | `gateway/test/scenarios/gql_test.go` |
| GQL-004 | `POST /graphql` | a stack in `extensions` | Hardened: the default presenter, the detail in the log | `gateway/test/scenarios/gql_test.go` |
| GQL-005 | `whoAmI: UserRecord` | `passwordHash` in `whoAmI` | `me: User`: a reply type with no hash field | `gateway/test/scenarios/gql_test.go` |
| GQL-006 | `giftOrder(toUserId, input)` | an order owned by Bob placed by Alice | `placeOrder`: the user is the token's | `gateway/test/scenarios/gql_test.go` |
| CONFIG-001 | `GET /api/v1/public/ticker` | `Origin: http://evil.example` echoed with credentials | `GET /api/v1/partner/ticker`: an allowlist | `gateway/test/scenarios/config_test.go` |
| CONFIG-002 | `GET /api/v1/public/status` | no CSP on the public page | `GET /api/v1/status`: CSP, `nosniff`, frame options | `gateway/test/scenarios/config_test.go` |
| CONFIG-003 | `GET /docs`, `GET /docs/json` | the OpenAPI document read without a token | `GET /api/v1/admin/openapi.json` | `gateway/test/scenarios/config_test.go` |
| CONFIG-004 | `GET /api/v1/debug`, `GET /debug/pprof/` | an environment variable named `ZAZZLES_LAB_MARKER` read, and `/debug/pprof/cmdline` | `GET /api/v1/admin/diagnostics`: an allowlist of keys; pprof on no listener | `gateway/test/scenarios/config_test.go` |
| REDIR-001 | `GET /api/v1/auth/redirect?next=` | `next=//evil.example` and `next=/\evil.example` | `/auth/continue`; `/auth/continue-allowlisted` | `gateway/test/scenarios/redir_test.go` |
| XSS-003 | `GET /api/v1/public/status?name=` | `<script>window.__zazzles='zazzles-lab-marker'</script>` in `name` | `GET /api/v1/status`: `html/template` | `gateway/test/scenarios/xss_test.go` |
| XSS-002 | `GET /api/v1/profile/documents/file/:name/view` | an uploaded `text/html` document rendered inline | `/documents/:id/view`: attachment, `nosniff`, a type from an allowlist | `gateway/test/scenarios/xss_test.go` |
| XSS-004 | `GET /api/v1/admin/users.html` | a display name with that script | `/admin/directory.html`: the same template, no conversion | `gateway/test/scenarios/xss_test.go` |
| COOKIE-001 | `POST /api/v1/auth/token` | the cookie read by script | `POST /api/v1/auth/sign-in`: `HttpOnly`, `Secure`, `SameSite=Lax` | `gateway/test/scenarios/cookie_test.go` |
| COOKIE-002 | `POST /api/v1/auth/remember` | thirty days and no `SameSite` | `POST /api/v1/auth/session` | `gateway/test/scenarios/cookie_test.go` |
| COOKIE-003 | `POST /api/v1/profile/preferences` | a cross-origin form changing a preference | `/preferences/json`; `/preferences/csrf` behind `http.CrossOriginProtection` (Go 1.25) | `gateway/test/scenarios/cookie_test.go` |
| INFO-002 | `GET /api/v1/public/diagnostics` | a stack in the 503 body | `GET /api/v1/markets/ticker`: masked | `gateway/test/scenarios/info_test.go` |
| GRPC-003 | Every pass-through | `x-user-id: u-admin` reaching `accounts` | An allowlist: `authorization`, `cookie` | `gateway/test/scenarios/grpc_test.go` |
| GRPC-007 | Every resolver | a call still running after the client went away | The request's own context | `gateway/test/scenarios/grpc_test.go` |
| TLS-001 | Every call to `notifications` | a server with a self-made certificate accepted for `notifications` | The clients for `accounts` and `trading`: the run's authority in `RootCAs`, `ServerName` set | `gateway/test/scenarios/tls_test.go` |
| ERR-002 | *Go only:* `DELETE /api/v1/admin/sessions/:userId` | a user's sessions revoked by a non-admin who received 403 | `GET /api/v1/admin/diagnostics`: the same check, with `return` | `gateway/test/scenarios/err_test.go` |
| SHARED-001 | *Go only:* `GET /api/v1/me/summary` | one user's summary answered with another's claims under concurrent requests, and `-race` failing | `me`: the claims carried in the request's context | `gateway/test/scenarios/shared_test.go` |
| ACCESS-011 | `checkAccount` (also `AUTH-005`) | a thousand guesses with a new `X-Forwarded-For` each | `requestPasswordReset`: keyed on `r.RemoteAddr` | `gateway/test/scenarios/access_test.go` |
| RES-003 | The gateway's listener | a slow-header connection held open | Hardened: an `http.Server` with its four timeouts | `gateway/test/scenarios/res_test.go` |
| RES-004 | `POST /api/v1/profile/documents/legacy` (also `FS-002`, `FS-003`) | a body past the limit read whole | `POST /api/v1/profile/documents/checked` | `gateway/test/scenarios/res_test.go` |

Rows whose technique crosses into a service (`GRPC-003` → `ACCESS-005`, `GQL-006`, `XSS-002`, `XSS-004`, `ERR-002`) are proven here against stub services and again end to end in Step 3. `GQL-005`, `ACCESS-011`, `COOKIE-001` and `RES-004` are counted in `accounts` (the counting rule) and built here.

## 7. Safe operations

The gateway's 14 own safe endpoints of its service specification §3, and the mapping of every other operation (§4 there). **Counts to hold:** 14 safe, 15 vulnerable, 8 settings and helpers — below one on its own (A15).

## 8. Test strategy

Files under `gateway/test/`: `mapping_test.go` (every operation and route calls the RPC its service specification names, with the request it names, and maps the reply and each error); `helpers_test.go` (`graphCall` sends only the allowlist and a fresh context; `restCall` copies every header and the request's context; neither copies `x-internal-token`); `own_test.go` (each safe endpoint); `scenarios/<family>_test.go` (§6); `parity_test.go` (runs `tools/parity` against a gateway started on stub services). `SHARED-001`'s test runs with `-race`.

**Markers:** `zazzles-lab-marker` in a script, a header or a page; `ZAZZLES_LAB_MARKER` in the environment for `CONFIG-004`; the `evil.example` origin and host, never resolved.

## 9. Execution sequence

1. This specification, revised, then the draft PR; wait for the greenlight.
2. **The helpers and the clients**: `graphCall` and `restCall` as decision 2, `TLS-001`'s client for `notifications`; their tests. One scenario per commit (`GRPC-003`, `GRPC-007`, `TLS-001`).
3. **The mapping**, service by service as each proto is pushed: resolvers and routes calling their RPCs, the error mapping; `mapping_test.go` growing with them. Parity green at every commit.
4. **Own safe endpoints**, the counterparts first.
5. **Settings** (`GQL-001` to `GQL-004`, `RES-003`), each with its hardened twin's test.
6. **Own vulnerable endpoints and the G rows**, one scenario per commit, with marker, test, documentation module and catalogue entry.
7. **Go-only routes** (`ERR-002`, `SHARED-001`, `/debug/pprof/`).
8. Postman requests for the gateway's own functional flows.
9. `gofmt`, `go vet`, `staticcheck`, unit and gateway tests with `-race`, parity, `go tool scenario check` on the ephemeral catalogue; report.

## 10. Definition of done

Every scenario of §6 built, marked, exploitable and refused by its counterparts in a passing test; the counts of the service specification §8 true in code and restated in the PR; no pin added (the gateway's specification §8); every documentation module's reproduction run (§4) and recorded; the ephemeral catalogue complete, with `span` and `top10_2025` on every entry; `gofmt`, `go vet`, `staticcheck`, unit and integration tests green, each exit code read; after the service stops, no engine process, no temporary directory and no certificate file remain.

## 11. Open questions

**A13** — the two helpers and the `/me/summary` route are this plan's answer to how `ACCESS-005` is reached; the owner may prefer another. **A15** — the gateway's ratio. Neither blocks the build.

## 12. Run log protocol

Append to `.zazz/ephemeral/002d-gateway-run-log.md` after each step of §9: what was done, the commands and their exit codes, failures and recoveries. Never rewritten, never committed.

## 13. Agent implementation prompt

> You are the `gateway` builder of VCX-go Step 2, on branch `phase-2d-gateway`, in your own worktree. Read `AGENTS.md`, `.zcode/agents/service-builder.md`, this specification and everything in its §1. Revise this specification against the merged Step 1 and the port map, commit it first, open the draft PR and wait for the greenlight. Then follow §9, one scenario per commit, pushing at every green step. Write only what §3 lets you write. Every Go command with `GOWORK=off` from `gateway/`. Stop and ask when §5 says to. When §10 holds, mark the PR ready and report to the lead with the counts and the exit codes.

## 14. Implementation and review change log

Drafted in Step 0, 2026-12-03. The revision that opens the branch records here what it changed from this draft.
