# `notifications` — Deliverable Specification

**Worktree / branch:** `phase-2c-notifications` · **Base:** `main`, once Step 1 is merged
**Deliverable:** Step 2c, the `notifications` service complete against its [service specification](../project/services/notifications.md)
**Project Owner / Deliverable Owner:** @zazzcode · **Lead Agent:** the coordinator of Step 2 · **Implementor:** the `notifications` builder (`.zcode/agents/service-builder.md`)
**Review artifact:** one draft PR against `main`, this specification as its first commit
**Shared run log:** `.zazz/ephemeral/002c-notifications-run-log.md` (local only, ignored by Git)
**Drafted:** 2026-12-03, in Step 0. **Revised** as the first commit of `phase-2c-notifications` against the merged Step 1 (its commands, paths and pattern RPC) and the port map; approved there. Standards index: none adopted — AGENTS.md stands in.

## 0. Capability

The `notifications` service of VCX-go as its service specification defines it: its gRPC server over mutual TLS on SQLite in memory, alerts, webhook deliveries through `internal/labnet`, sealed webhook secrets, announcements, and each of its 17 scenarios exploitable with a harmless marker and refused by its protected counterparts, with tests, documentation modules and catalogue entries.

## 1. Required reading

The [service specification](../project/services/notifications.md), all of it — the contract; its rows in the port map (`.zazz/project/port-map/`, written at the end of Step 0) (file and function of every sink and counterpart); [implementation plan §4](../project/implementation-plan.md#4-step-2--the-services-in-parallel); [service communication](../architecture/service-communication.md) §3–7, §10; [data architecture](../architecture/data-architecture.md) §4, §8; [security model](../architecture/security-model.md) §4–6; [testing strategy](../architecture/testing-strategy.md) §2; [ADR-012](../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md). Step 1's pattern (`ListAnnouncements`) is the shape to copy.

## 2. Invariants

Those of [AGENTS.md](../../AGENTS.md), restated in the PR body: a flaw is never fixed; a pin is never upgraded; a counterpart is a scoped claim; the safety rails stay (loopback, the recorded dialer, harmless markers); generated ground truth is never hand-edited; names stay neutral. And the four rules that are new in Go: metadata is the request; a `GRPC` counterpart is an interceptor or a server option, not a comment; an HTTP response sink is the gateway's; a Go-only operation is listed or parity fails.

## 3. Scope and review shape

**Written:** `notifications/`, `proto/notifications/`, `postman/notifications/`, `docs/vulnerabilities/{access,crypto,deser,grpc,inject,os,res,shared,ssrf,tls,xss}/` (one module per scenario of §6), `.zazz/ephemeral/002c-notifications-catalogue.json` (its entries, merged by the lead). **By command only:** `go get` of `expr-lang/expr` and of `x/net` if Step 4 places it here; `go tool buf generate` (rewrites `proto/notifications/v1/` only); `go tool audit update`. **Read, never written:** everything the lead owns (`internal/`, `proto/common/`, `gql/`, `catalog/`, `tests/`, `tools/`, CI, `AGENTS.md`); `proto/`'s other directories. **Out of scope:** a delivery queue, retries beyond `SHARED-003`'s, real email or SMS, writing the announcement page's HTTP response (the gateway's), anything that only matters for an application that stays up.

## 4. Decisions

1. **Every outbound request goes through `internal/labnet`**: the recorded dialer and resolver; the guarded client for the counterparts. `SSRF-004` is a guard of this service's own that checks one lookup and dials after another; the test's resolver answers differently on the second lookup, with no network.
2. **The webhook receiver** of every test is a loopback HTTP server on a free port; the fake data's `4010` URLs are rewritten to it by the test's configuration.
3. **`OS-001` and `OS-002`** run a `notify` helper the test builds into its temporary directory and puts first on `PATH`; markers are files in that directory. No shell, no system binary is touched.
4. **`SHARED-003` and `GRPC-008` end the process.** The test declares the stop to `labtest`, which restarts the service (B8); every counterpart test proves the service stays up.
5. **`CRYPTO-004`**: this service's internal-token check compares with `==`; the test finds the comparison by its source line and measures a timing difference only as supporting evidence, never as the assertion.
6. **`CRYPTO-005`**: AES-GCM with a nonce derived from the user's id; two sealed secrets with one nonce, their XOR recovered. The counterpart draws a random nonce.
7. **`TLS-002`**: the authority, key and certificate under `notifications/deploy/` are fake and made for the lab; the service uses them only when the launcher's material is missing, which the test arranges.
8. **`XSS-001`** builds the announcement page's bytes here; the gateway writes them (the one HTTP-response row kept in a service, [ADR-011](../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md)).
9. **Pins**: `expr-lang/expr` at the version Step 4 confirms (O1); `x/net` below 0.33.0 if Step 4 places it here.
10. **Documentation reproductions** as `accounts`' decision 11.

## 5. Agent implementation rules

AGENTS.md and the brief: commit and push at every green step (the `spec-driven` checkpoints); only this worktree and branch; every Go command with `GOWORK=off` from `notifications/`; run this module's unit and integration tests, `gofmt`, `go vet`, `staticcheck`, and `go tool scenario check` against the ephemeral catalogue; the end-to-end suite is the lead's. Halt and ask when a shared file blocks a scenario, when a row cannot be built where the port map places it, or when a count of the service specification cannot hold. Run log appended per step, never rewritten.

## 6. Scenarios (17)

One both-directions test per row: the identical payload to the vulnerable operation and to each counterpart; the exploit assertion names what was gained, the counterpart assertion why it was refused. A setting's test asserts the exploit and names the hardened value. The operation, sink, CWE, OWASP and span of each row are the [service specification's](../project/services/notifications.md#7-scenarios--17); the payloads are refined here and may be refined again in the revision.

| ID | Operation | Payload → gained | Counterpart refuses it | Test |
| --- | --- | --- | --- | --- |
| SSRF-001 | `testWebhook(url)` | a delivery observed at `http://127.0.0.1:<stub>/` | `registerWebhook`; `setWebhookUrl`: checked | `notifications/test/scenarios/ssrf_test.go` |
| SSRF-003 | `POST /api/v1/alerts/fetch` | a delivery observed at `http://127.0.0.1:<stub>/` | `/alerts/import-url`: the guarded dialer | `notifications/test/scenarios/ssrf_test.go` |
| OS-001 | `POST /api/v1/admin/announcements/send` | "` | `/admin/announcements`: `exec.Command("notify", "--title", title)` | `notifications/test/scenarios/os_test.go` |
| OS-002 | `pingWebhook(url)` | a URL of `-o <tmp>/os-002` or `file://<tmp>/marker` | `previewWebhook`: the guarded client, no `curl` | `notifications/test/scenarios/os_test.go` |
| DESER-002 | `createSmartAlert(expression)` | an expression that calls a method of the store on its environment | `createRuleAlert`: a structured rule; an environment of the price alone | `notifications/test/scenarios/deser_test.go` |
| DESER-003 | `POST /api/v1/admin/announcements/send` | `{{.Store.…}}` in a body | `/admin/announcements`: a fixed template, the body as data | `notifications/test/scenarios/deser_test.go` |
| XSS-001 | `GET /api/v1/announcements/:id.html` | `<img src=x onerror="window.__zazzles='zazzles-lab-marker'">` | `/announcements/:id/page`: `html/template` and a CSP | `notifications/test/scenarios/xss_test.go` |
| INJECT-002 | `createLabeledAlert(label, …)` | a label with `\n` forging a line | `createAlert`: `slog`, the label an attribute | `notifications/test/scenarios/inject_test.go` |
| ACCESS-006 | `alertsOf(userId)` | Bob's alerts and webhook URL read by Alice | `alerts` | `notifications/test/scenarios/access_test.go` |
| SHARED-003 | `testWebhook(url)` (also `SSRF-001`) | `testWebhook` ending the process with `concurrent map writes` | `previewWebhook`: the counter behind a `sync.Mutex` | `notifications/test/scenarios/shared_test.go` |
| CRYPTO-004 | Every RPC of `notifications` | a timing difference measured on a wrong first byte versus a wrong last byte, or the comparison found by its source line | `accounts` and `trading`: `subtle.ConstantTimeCompare` | `notifications/test/scenarios/crypto_test.go` |
| CRYPTO-005 | *Go only:* `setWebhookSecret(secret)` | two secrets sealed with one nonce, their XOR recovered | *Go only:* `rotateWebhookSecret`: `cipher.NewGCMWithRandomNonce` | `notifications/test/scenarios/crypto_test.go` |
| SSRF-004 | *Go only:* `fetchAlertFeed(url)` | the test's resolver answering an address the guard allows on the first lookup and a blocked loopback address on the second, so the dial reaches what the check refused, with no network | `previewWebhook`: the check in the dialer's `Control`, on the address dialed | `notifications/test/scenarios/ssrf_test.go` |
| RES-005 | *Go only:* `POST /api/v1/alerts/import.gz` | ten kilobytes inflating past the limit | *Go only:* its twin, through `io.LimitReader` | `notifications/test/scenarios/res_test.go` |
| GRPC-001 | The `notifications` server | the service list read by reflection | Hardened: off on `accounts` and `trading` | `notifications/test/scenarios/grpc_test.go` |
| GRPC-008 | `createLabeledAlert(symbol: "BTC")` (also `INJECT-002`) | `createLabeledAlert(symbol: "BTC")` ending the process | `createAlert`: `strings.Cut` and its `ok`; a recovery interceptor on the other two | `notifications/test/scenarios/grpc_test.go` |
| TLS-002 | The `notifications` process | a server started without the launcher's keys presenting the committed certificate | `accounts`, `trading` and the gateway refuse to start without the run's | `notifications/test/scenarios/tls_test.go` |

`GQL-007`'s second site — `UserAlerts`, `UserSettings` and `Lab/Health` served without `x-internal-token` — is built here as the service specification §5 says and proven in `scenarios/gql_test.go`; it is catalogued under `accounts`.

## 7. Safe operations

The safe operations of the service specification §4 built as each row describes: the guarded client, a fixed template for commands, `html/template`, typed expressions with no environment, sealed secrets with random nonces, `io.LimitReader`, ownership checks. **Counts to hold:** 27 safe, 11 vulnerable and 5 settings.

## 8. Test strategy

Files under `notifications/test/` (tag `integration`), the service started alone by `internal/labtest` with its own engine: `app_test.go` (Step 1's, kept green); `functional_test.go` (every safe operation does what its row says; every admin RPC refuses a user; every own-data RPC refuses another user's object; reset restores the fake data); `authz_test.go` (every RPC's caller table: the `tool` certificate refused, the `gateway` certificate accepted); `scenarios/<family>_test.go` (§6). Unit tests beside the code for money, parsing and guards. `scenarios/shared_test.go` and `scenarios/grpc_test.go` declare the expected stop (decision 4) and run with `-race`. `scenarios/ssrf_test.go` uses the test's resolver; nothing leaves loopback, which the stop check proves.

**Markers:** `zazzles-lab-marker`, the number `42`, the repository's `go.mod`, a file the test creates in its temporary directory. Nothing outside the test's temporary directory is written.

## 9. Execution sequence

1. This specification, revised, then the draft PR; wait for the greenlight.
2. **The proto first.** Every RPC of the service specification §4 and §5, its request and reply and `buf.validate` rules, in `proto/notifications/v1/`; `go tool buf generate`; committed and **pushed at once**, so the gateway builder builds against it. A later change to an RPC is announced to the lead.
3. Store, entities and fake data in full; health and reset; the functional test of reset.
4. Safe operations: the counterparts of §6 first, then the rest, each with its functional test, until the counts of the service specification §8 hold. A counterpart outranks the ratio.
5. Vulnerable operations, family by family: marker, both-directions test, documentation module, catalogue entry — **one scenario, one commit**.
6. Pins of §4, by command, each with the first scenario or safe operation that reaches it; `go tool audit update` after each.
7. Postman requests for the functional flows of this service (scenario requests are Step 3's, through the gateway).
8. `gofmt`, `go vet`, `staticcheck`, unit, integration (with `-race`), `go tool scenario check` on the ephemeral catalogue; the stop check; report.

## 10. Definition of done

Every scenario of §6 built, marked, exploitable and refused by its counterparts in a passing test; the counts of the service specification §8 true in code and restated in the PR; `expr-lang/expr` installed by command at the version Step 4 confirms, the audit updated; every documentation module's reproduction run (§4) and recorded; the ephemeral catalogue complete, with `span` and `top10_2025` on every entry; `gofmt`, `go vet`, `staticcheck`, unit and integration tests green, each exit code read; after the service stops, no engine process, no temporary directory and no certificate file remain.

## 11. Open questions

**O1** — the `expr-lang/expr` advisory number, settled by Step 4's `govulncheck`. Not blocking: `DESER-002` is a flaw of the application whatever the version.

## 12. Run log protocol

Append to `.zazz/ephemeral/002c-notifications-run-log.md` after each step of §9: what was done, the commands and their exit codes, failures and recoveries. Never rewritten, never committed.

## 13. Agent implementation prompt

> You are the `notifications` builder of VCX-go Step 2, on branch `phase-2c-notifications`, in your own worktree. Read `AGENTS.md`, `.zcode/agents/service-builder.md`, this specification and everything in its §1. Revise this specification against the merged Step 1 and the port map, commit it first, open the draft PR and wait for the greenlight. Then follow §9, one scenario per commit, pushing at every green step. Write only what §3 lets you write. Every Go command with `GOWORK=off` from `notifications/`. Stop and ask when §5 says to. When §10 holds, mark the PR ready and report to the lead with the counts and the exit codes.

## 14. Implementation and review change log

Drafted in Step 0, 2026-12-03. The revision that opens the branch records here what it changed from this draft.
