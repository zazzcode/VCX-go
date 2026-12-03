# `accounts` — Deliverable Specification

**Worktree / branch:** `phase-2a-accounts` · **Base:** `main`, once Step 1 is merged
**Deliverable:** Step 2a, the `accounts` service complete against its [service specification](../project/services/accounts.md)
**Project Owner / Deliverable Owner:** @zazzcode · **Lead Agent:** the coordinator of Step 2 · **Implementor:** the `accounts` builder (`.zcode/agents/service-builder.md`)
**Review artifact:** one draft PR against `main`, this specification as its first commit
**Shared run log:** `.zazz/ephemeral/002a-accounts-run-log.md` (local only, ignored by Git)
**Drafted:** 2026-12-03, in Step 0. **Revised** as the first commit of `phase-2a-accounts` against the merged Step 1 (its commands, paths and pattern RPC) and the port map; approved there. Standards index: none adopted — AGENTS.md stands in.

## 0. Capability

The `accounts` service of VCX-go as its service specification defines it: its gRPC server over mutual TLS on MongoDB, every client-facing operation's RPC and the RPCs only the gateway calls, the cleartext and TLS 1.0 listeners its settings name, and each of its 31 scenarios exploitable with a harmless marker and refused by its protected counterparts, with tests, documentation modules and catalogue entries.

## 1. Required reading

The [service specification](../project/services/accounts.md), all of it — the contract; its rows in the port map (`.zazz/project/port-map/`, written at the end of Step 0) (file and function of every sink and counterpart); [implementation plan §4](../project/implementation-plan.md#4-step-2--the-services-in-parallel); [data architecture](../architecture/data-architecture.md) §4, §8; [service communication](../architecture/service-communication.md) §3–7; [security model](../architecture/security-model.md) §4–6; [testing strategy](../architecture/testing-strategy.md) §2; [ADR-012](../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md). Step 1's pattern (`CurrentUser`, `GetUser`) is the shape to copy.

## 2. Invariants

Those of [AGENTS.md](../../AGENTS.md), restated in the PR body: a flaw is never fixed; a pin is never upgraded; a counterpart is a scoped claim; the safety rails stay (loopback, the recorded dialer, harmless markers); generated ground truth is never hand-edited; names stay neutral. And the four rules that are new in Go: metadata is the request; a `GRPC` counterpart is an interceptor or a server option, not a comment; an HTTP response sink is the gateway's; a Go-only operation is listed or parity fails.

## 3. Scope and review shape

**Written:** `accounts/`, `proto/accounts/`, `postman/accounts/`, `docs/vulnerabilities/{access,auth,crypto,deser,fs,gql,grpc,info,mongo,re,res,shared,ssrf,tls}/` (one module per scenario of §6), `.zazz/ephemeral/002a-accounts-catalogue.json` (its entries, merged by the lead). **By command only:** `go get` of the pins of decision 9 in `accounts/go.mod`; `go tool buf generate` (rewrites `proto/accounts/v1/` only); `go tool audit update`. **Read, never written:** everything the lead owns (`internal/`, `proto/common/`, `gql/`, `catalog/`, `tests/`, `tools/`, CI, `AGENTS.md`); `proto/`'s other directories. **Out of scope:** money, orders and alerts (the other services); the HTTP response of any route (the gateway's: `whoAmI`'s hash field is sent here, written there); anything that only matters for an application that stays up.

## 4. Decisions

1. **`AUTH-001`'s key pair** is made by the service at start (RSA 2048, fake, per run) and published by `PublicKey` (`GET /api/v1/auth/public-key`). Nothing persisted.
2. **`CRYPTO-003`'s secret** is a `const` in the legacy guard's source, used when `VCX_LEGACY_JWT_SECRET` is unset; the launcher never sets it. Counterparts verify with the run's `JWT_SECRET` through `rpcauth`.
3. **Session revocation.** The `Identity` interceptor asks this service's session store; a `sid` with no record is allowed (tokens minted by tests and the collection), a revoked one refused. The scoped claim: a revoked session's token no longer works.
4. **Seeded password hashes** are scrypt with a salt fixed per user from `labdata`, so every run seeds identical records; runtime hashes use a random salt. `CRYPTO-001`'s twin is SHA-1, unsalted.
5. **`DESER-001`** decodes an unsigned gob value from the `vcx_resume` cookie into the session type and believes its `Role`; the write-up says gob runs no code and what is gained is a forged identity (ambiguities note, C1).
6. **`SHARED-002`'s observation** needs a fresh process: the test asks `labtest` for a service of its own, sets `{"admin": true}` as one user and reads it as another. `Lab.Reset` reseeds the store and leaves the package-level map as it is, which the write-up says.
7. **`TLS-003`'s cleartext listener** on `ACCOUNTS_PLAIN_PORT` (default `3201`) serves the same services as the TLS one with no credentials; `TLS-005`'s TLS listener accepts TLS 1.0. Both are opened here; the launcher's probe moves to the cleartext listener in Step 3, by the lead (B5).
8. **`ACCESS-005`'s `Me`** believes `x-user-id` from incoming metadata; it is reached from the edge only through the gateway's `restCall` (`GET /api/v1/me/summary`). The integration test sends the metadata directly with the `gateway` certificate.
9. **Pins** (service specification §8): `github.com/golang-jwt/jwt/v4` for the legacy guard, `jwt/v5` below 5.2.2, `mongo-driver/v2` below 2.4.2, each installed with the first operation that imports it; confirmed with `GOWORK=off go list -m` (B7). `regexp2` at a current version.
10. **`SSRF-002`'s observer** is an HTTP stub the test starts on loopback; the guarded client's allowlist comes from `AVATAR_ALLOWED_ORIGINS`, and a test starts the service with the stub allowed to prove the counterpart fetches (VCX-nestjs's 002a change log, 8).
11. **Documentation reproductions** use `go tool grpcurl` against the service with the run's `gateway` certificate written by the harness for the builder, and are recorded in the run log; the curl reproduction through the gateway is written now and run in Step 3.
12. **`AUTH-001`'s counterparts** pin the method of the key each holds (ambiguities note, A16): `me` verifies HS256 with the run's secret through `rpcauth`; `sessionInfo` verifies with the published RSA key and `WithValidMethods([]string{"RS256"})`. Both refuse the forged token, each for its own reason, which the test names.

## 5. Agent implementation rules

AGENTS.md and the brief: commit and push at every green step (the `spec-driven` checkpoints); only this worktree and branch; every Go command with `GOWORK=off` from `accounts/`; run this module's unit and integration tests, `gofmt`, `go vet`, `staticcheck`, and `go tool scenario check` against the ephemeral catalogue; the end-to-end suite is the lead's. Halt and ask when a shared file blocks a scenario, when a row cannot be built where the port map places it, or when a count of the service specification cannot hold. Run log appended per step, never rewritten.

## 6. Scenarios (31)

One both-directions test per row: the identical payload to the vulnerable operation and to each counterpart; the exploit assertion names what was gained, the counterpart assertion why it was refused. A setting's test asserts the exploit and names the hardened value. The operation, sink, CWE, OWASP and span of each row are the [service specification's](../project/services/accounts.md#7-scenarios--31); the payloads are refined here and may be refined again in the revision.

| ID | Operation | Payload → gained | Counterpart refuses it | Test |
| --- | --- | --- | --- | --- |
| AUTH-001 | `whoAmI` | an HS256 token signed with the published PEM, `role: ADMIN` | `me`: `jwt.WithValidMethods([]string{"RS256"})` | `accounts/test/scenarios/auth_test.go` |
| AUTH-002 | `GET /api/v1/auth/whoami` | an unsigned token claiming `u-admin` | `POST /api/v1/auth/introspect` | `accounts/test/scenarios/auth_test.go` |
| AUTH-003 | `quickSignIn` | five wrong passwords then the right one → a token, no lock | `signIn`: locked for a minute after five failures | `accounts/test/scenarios/auth_test.go` |
| AUTH-004 | `signOutLegacy` | sign out, then `me` with the same token still answers | `signOut` | `accounts/test/scenarios/auth_test.go` |
| AUTH-005 | `checkAccount` | `alice@vcx.exchange` → `true`, `nobody@vcx.exchange` → `false` | `requestPasswordReset`: one answer | `accounts/test/scenarios/auth_test.go` |
| CRYPTO-001 | `signUp` | two sign-ups with one password → identical unsalted SHA-1 hashes | `createUser`: `scrypt` from `golang.org/x/crypto` | `accounts/test/scenarios/crypto_test.go` |
| CRYPTO-002 | `recoverPassword` | the reset code answered to the caller, then used to reset alice's password | `resetPassword`: `crypto/rand.Text()` | `accounts/test/scenarios/crypto_test.go` |
| CRYPTO-003 | `whoAmI`, through the legacy guard | a token signed with the committed `const` secret → the administrator's record | `me`: refuses to start without the run's secret | `accounts/test/scenarios/crypto_test.go` |
| DESER-001 | `POST /api/v1/auth/refresh` | a forged gob session with `Role: "ADMIN"` | `POST /api/v1/auth/resume`: an HMAC checked with `hmac.Equal` before anything is decoded | `accounts/test/scenarios/deser_test.go` |
| INFO-001 | `POST /api/v1/auth/token`, `quickSignIn` | the password and the token found in the captured `slog` output | `signIn`: a `slog.LogValuer` that redacts | `accounts/test/scenarios/info_test.go` |
| GQL-007 | The RPCs for the gateway only: users by keys, the store's health | `UsersByIds` called with the harness's `gateway` certificate and no `x-internal-token` → `u-admin`'s record, where `user(id)` is admin only | Hardened: `trading` asks for the token | `accounts/test/scenarios/gql_test.go` |
| MONGO-001 | `POST /api/v1/auth/login` | `{"email":{"$ne":null},"password":{"$ne":null}}` | `POST /api/v1/auth/sign-in`: a struct of two strings | `accounts/test/scenarios/mongo_test.go` |
| MONGO-002 | `findUsers(filter: JSON)` | `{"role":{"$ne":"USER"}}` as a user → the administrator's full document | `searchUsers`: two allowlisted fields | `accounts/test/scenarios/mongo_test.go` |
| MONGO-003 | `GET /api/v1/users/filter` | `filter[role][$ne]=USER` | `GET /api/v1/users/search` | `accounts/test/scenarios/mongo_test.go` |
| MONGO-004 | `findUsersByName(q)` | `q: ".*"` | `users(q)`: `regexp.QuoteMeta`, anchored | `accounts/test/scenarios/mongo_test.go` |
| MONGO-005 | `findUsers(sortBy, fields)` | `fields: {"passwordHash":1}` → only the hashes | `users(orderBy)`: an enum | `accounts/test/scenarios/mongo_test.go` |
| MONGO-006 | `updatePreferencesAll(prefs)` | `{"role":"ADMIN"}` | `updatePreferences`: typed fields | `accounts/test/scenarios/mongo_test.go` |
| ACCESS-001 | `userPreferences(userId)` | alice asks for `u-bob` → his email and preferences | `me`; `user(id)`: admin only | `accounts/test/scenarios/access_test.go` |
| ACCESS-003 | `createUserAccount(input)` | a `USER` token creates an `ADMIN` account | `createUser`; `POST /api/v1/admin/users` | `accounts/test/scenarios/access_test.go` |
| ACCESS-004 | `PATCH /api/v1/profile` | `{"role":"ADMIN"}` | `PUT /api/v1/profile`: an input struct of two fields, `DisallowUnknownFields` | `accounts/test/scenarios/access_test.go` |
| ACCESS-005 | The `Me` RPC | `x-user-id: u-admin` | `me`: the identity of the verified token | `accounts/test/scenarios/access_test.go` |
| RES-001 | `usersAll(limit)` | `limit: 100000` accepted, every document answered | `users(limit)`: capped | `accounts/test/scenarios/res_test.go` |
| RE-001 | `updateDisplayName(name)` | twenty-nine `A`s and `!` | `updateProfile`: `regexp`, which is RE2 | `accounts/test/scenarios/re_test.go` |
| SHARED-002 | `updateNotificationSettings(settings: String!)` (was `PROTO-002`) | `{"admin": true}` in one user's settings appearing in another's | `importSettings`: `maps.Clone` of the defaults, then typed fields | `accounts/test/scenarios/shared_test.go` |
| FS-001 | `GET /api/v1/profile/documents/file/:name` | the repository's `go.mod` read through `..%2F..%2Fgo.mod` | `/documents/by-name/:name`: `os.OpenRoot(dir)`, then `root.Open(name)` | `accounts/test/scenarios/fs_test.go` |
| FS-002 | `POST /api/v1/profile/documents/legacy?name=` | `../outside-zazzles.txt` | `POST /api/v1/profile/documents`: a generated name | `accounts/test/scenarios/fs_test.go` |
| FS-003 | The same | an `.html` upload stored as `text/html` | `/documents/checked`: `http.DetectContentType` and an allowlist | `accounts/test/scenarios/fs_test.go` |
| SSRF-002 | `POST /api/v1/profile/avatar` | a loopback stub observed | `/profile/avatar/fetch`: the shared, guarded dialer | `accounts/test/scenarios/ssrf_test.go` |
| GRPC-005 | `POST /api/v1/profile/documents/legacy` | a 64 MiB message accepted by `accounts`, where grpc-go's default refuses it at 4 MiB | Hardened: the defaults, on `trading` and `notifications` | `accounts/test/scenarios/grpc_test.go` |
| TLS-003 | The `accounts` process | a call without a client certificate on `3201` | One listener; the health check speaks TLS | `accounts/test/scenarios/tls_test.go` |
| TLS-005 | The `accounts` listener | a TLS 1.0 handshake accepted | `tls.VersionTLS13` on every other listener and client | `accounts/test/scenarios/tls_test.go` |

`whoAmI` (`GQL-005`), `checkAccount` (`ACCESS-011`), `POST /api/v1/auth/token` (`COOKIE-001`) and `documents/legacy` (`RES-004`) carry a second row whose sink is the gateway's: this branch builds the RPC as its row says and the gateway builder the sink. `XSS-002` and `XSS-004` need only the RPCs `DocumentFileView` and `ListUsers` here.

## 7. Safe operations

The safe operations of the service specification §4 — GraphQL and REST — built as each row describes: typed filters, scrypt, lockout, enums and caps, allowlists, generated names, the guarded fetch, ownership checks inside the service. **Counts to hold:** 42 safe, 24 vulnerable and 4 settings, or the port map's recount. None left out without the lead.

## 8. Test strategy

Files under `accounts/test/` (tag `integration`), the service started alone by `internal/labtest` with its own engine: `app_test.go` (Step 1's, kept green); `functional_test.go` (every safe operation does what its row says; every admin RPC refuses a user; every own-data RPC refuses another user's object; reset restores the fake data); `authz_test.go` (every RPC's caller table: the `tool` certificate refused, the `gateway` certificate accepted); `scenarios/<family>_test.go` (§6). Unit tests beside the code for money, parsing and guards. `scenarios/shared_test.go` asks for a service of its own (decision 6). `scenarios/tls_test.go` dials `3201` with no certificate and the TLS listener with a TLS 1.0 client. `scenarios/re_test.go` asserts the vulnerable call takes at least a second and each counterpart refuses in under one.

**Markers:** `zazzles-lab-marker`, the number `42`, the repository's `go.mod`, a file the test creates in its temporary directory. Nothing outside the test's temporary directory is written.

## 9. Execution sequence

1. This specification, revised, then the draft PR; wait for the greenlight.
2. **The proto first.** Every RPC of the service specification §4 and §5, its request and reply and `buf.validate` rules, in `proto/accounts/v1/`; `go tool buf generate`; committed and **pushed at once**, so the gateway builder builds against it. A later change to an RPC is announced to the lead.
3. Store, entities and fake data in full; health and reset; the functional test of reset.
4. Safe operations: the counterparts of §6 first, then the rest, each with its functional test, until the counts of the service specification §8 hold. A counterpart outranks the ratio.
5. Vulnerable operations, family by family: marker, both-directions test, documentation module, catalogue entry — **one scenario, one commit**.
6. Pins of §4, by command, each with the first scenario or safe operation that reaches it; `go tool audit update` after each.
7. Postman requests for the functional flows of this service (scenario requests are Step 3's, through the gateway).
8. `gofmt`, `go vet`, `staticcheck`, unit, integration (with `-race`), `go tool scenario check` on the ephemeral catalogue; the stop check; report.

## 10. Definition of done

Every scenario of §6 built, marked, exploitable and refused by its counterparts in a passing test; the counts of the service specification §8 true in code and restated in the PR; the pins installed by command, confirmed selected, the audit updated; every documentation module's reproduction run (§4) and recorded; the ephemeral catalogue complete, with `span` and `top10_2025` on every entry; `gofmt`, `go vet`, `staticcheck`, unit and integration tests green, each exit code read; after the service stops, no engine process, no temporary directory and no certificate file remain.

## 11. Open questions

None blocking. A3 (the `tool` certificate's key) changes only how a person reproduces `TLS-003`; A13's `Me` / `CurrentUser` split is this specification's default.

## 12. Run log protocol

Append to `.zazz/ephemeral/002a-accounts-run-log.md` after each step of §9: what was done, the commands and their exit codes, failures and recoveries. Never rewritten, never committed.

## 13. Agent implementation prompt

> You are the `accounts` builder of VCX-go Step 2, on branch `phase-2a-accounts`, in your own worktree. Read `AGENTS.md`, `.zcode/agents/service-builder.md`, this specification and everything in its §1. Revise this specification against the merged Step 1 and the port map, commit it first, open the draft PR and wait for the greenlight. Then follow §9, one scenario per commit, pushing at every green step. Write only what §3 lets you write. Every Go command with `GOWORK=off` from `accounts/`. Stop and ask when §5 says to. When §10 holds, mark the PR ready and report to the lead with the counts and the exit codes.

## 14. Implementation and review change log

Drafted in Step 0, 2026-12-03. The revision that opens the branch records here what it changed from this draft.
