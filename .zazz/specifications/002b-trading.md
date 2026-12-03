# `trading` — Deliverable Specification

**Worktree / branch:** `phase-2b-trading` · **Base:** `main`, once Step 1 is merged
**Deliverable:** Step 2b, the `trading` service complete against its [service specification](../project/services/trading.md)
**Project Owner / Deliverable Owner:** @zazzcode · **Lead Agent:** the coordinator of Step 2 · **Implementor:** the `trading` builder (`.zcode/agents/service-builder.md`)
**Review artifact:** one draft PR against `main`, this specification as its first commit
**Shared run log:** `.zazz/ephemeral/002b-trading-run-log.md` (local only, ignored by Git)
**Drafted:** 2026-12-03, in Step 0. **Revised** as the first commit of `phase-2b-trading` against the merged Step 1 (its commands, paths and pattern RPC) and the port map; approved there. Standards index: none adopted — AGENTS.md stands in.

## 0. Capability

The `trading` service of VCX-go as its service specification defines it: its gRPC server over mutual TLS on MySQL (`database/sql` and GORM, a main and a legacy pool), wallets, orders, trades and reports, `WatchOrders`, and each of its 27 scenarios exploitable with a harmless marker and refused by its protected counterparts, with tests, documentation modules and catalogue entries.

## 1. Required reading

The [service specification](../project/services/trading.md), all of it — the contract; its rows in the port map (`.zazz/project/port-map/`, written at the end of Step 0) (file and function of every sink and counterpart); [implementation plan §4](../project/implementation-plan.md#4-step-2--the-services-in-parallel); [data architecture](../architecture/data-architecture.md) §4–9; [service communication](../architecture/service-communication.md) §3–7; [ADR-010](../architecture/decisions/ADR-010-gorm-for-sql-002-and-004.md); [security model](../architecture/security-model.md) §4–6; [testing strategy](../architecture/testing-strategy.md) §2; [ADR-012](../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md). Step 1's pattern (`ListMarkets`) is the shape to copy.

## 2. Invariants

Those of [AGENTS.md](../../AGENTS.md), restated in the PR body: a flaw is never fixed; a pin is never upgraded; a counterpart is a scoped claim; the safety rails stay (loopback, the recorded dialer, harmless markers); generated ground truth is never hand-edited; names stay neutral. And the four rules that are new in Go: metadata is the request; a `GRPC` counterpart is an interceptor or a server option, not a comment; an HTTP response sink is the gateway's; a Go-only operation is listed or parity fails.

## 3. Scope and review shape

**Written:** `trading/`, `proto/trading/`, `postman/trading/`, `docs/vulnerabilities/{access,err,fs,grpc,inject,int,logic,res,sql,tls}/` (one module per scenario of §6), `.zazz/ephemeral/002b-trading-catalogue.json` (its entries, merged by the lead). **By command only:** `go get` of any pin Step 4 places here; `go tool buf generate` (rewrites `proto/trading/v1/` only); `go tool audit update`. **Read, never written:** everything the lead owns (`internal/`, `proto/common/`, `gql/`, `catalog/`, `tests/`, `tools/`, CI, `AGENTS.md`); `proto/`'s other directories. **Out of scope:** users and sessions (`accounts`), alerts (`notifications`), matching orders against each other, partial fills, anything that only matters for an application that stays up.

## 4. Decisions

1. **Two pools.** The main pool for every safe operation; the legacy pool, DSN with `multiStatements=true`, for the seven `SQL` twins only. Each `SQL` write-up says what stacked statements add.
2. **GORM** for `SQL-002` and `SQL-004` and their counterparts, `database/sql` elsewhere ([ADR-010](../architecture/decisions/ADR-010-gorm-for-sql-002-and-004.md)).
3. **Money** in integer minor units (`Decimal` on the wire); `LOGIC-004` is the one `float64` path, and its counterpart parses the decimal string.
4. **Daily limits** are a `trading` table; alice, bob and carol have a row, dave and erin none (A14), which is `ERR-001`'s precondition.
5. **`giftOrder`** is the gateway's flaw: `PlaceOrder` honours `owner_id` only on a call carrying `x-internal-token`, and ignores it otherwise. The functional test proves both.
6. **`WatchOrders`** is registered on a server whose stream interceptor chain is empty (`GRPC-002`); every unary call keeps the full chain. The harness's `tool` client proves it.
7. **`TLS-004`**: this service's caller check accepts any certificate the run's authority signed as the gateway's; the counterpart is `rpcauth.CallerName` on the other two services.
8. **Concurrency tests** (`LOGIC-002`, `LOGIC-005`) run ten goroutines against the vulnerable RPC and the counterpart, and assert on the balances afterwards, not on timing.
9. **Reports and bundles.** Files live in the service's temporary directory; `FS-004`'s marker is the repository's `go.mod`; `FS-005`'s zip entry writes `outside-zazzles.txt` beside the reports directory, never outside the test's temporary directory.
10. **Documentation reproductions** as `accounts`' decision 11: `grpcurl` now, curl through the gateway in Step 3.

## 5. Agent implementation rules

AGENTS.md and the brief: commit and push at every green step (the `spec-driven` checkpoints); only this worktree and branch; every Go command with `GOWORK=off` from `trading/`; run this module's unit and integration tests, `gofmt`, `go vet`, `staticcheck`, and `go tool scenario check` against the ephemeral catalogue; the end-to-end suite is the lead's. Halt and ask when a shared file blocks a scenario, when a row cannot be built where the port map places it, or when a count of the service specification cannot hold. Run log appended per step, never rewritten.

## 6. Scenarios (27)

One both-directions test per row: the identical payload to the vulnerable operation and to each counterpart; the exploit assertion names what was gained, the counterpart assertion why it was refused. A setting's test asserts the exploit and names the hardened value. The operation, sink, CWE, OWASP and span of each row are the [service specification's](../project/services/trading.md#7-scenarios--27); the payloads are refined here and may be refined again in the revision.

| ID | Operation | Payload → gained | Counterpart refuses it | Test |
| --- | --- | --- | --- | --- |
| SQL-001 | `orderLookup(id)` | `0' OR '1'='1` reads another user's order | `order(id)`; `orderByReference`: `?` placeholders | `trading/test/scenarios/sql_test.go` |
| SQL-002 | `tradeHistory(input)` | `symbol: "BTC-USD' OR '1'='1"`, `side: BUY` → trades of other symbols | `trades`: `Where("symbol = ?", s)`; `tradesNamed`: `sql.Named` | `trading/test/scenarios/sql_test.go` |
| SQL-003 | `searchMarkets(q)` | `q: "zzz' OR 1=1 -- "` → all five markets | `markets(q)`: bound, wildcards escaped | `trading/test/scenarios/sql_test.go` |
| SQL-004 | `tradesSorted(symbol, sortBy, sortDir)` | `sortBy` a `CASE` on erin's balance → the answer's order says it is above 400.00 | `trades(orderBy)`: an enum mapped to a column | `trading/test/scenarios/sql_test.go` |
| SQL-005 | `volumeFor(symbol)` | `\' OR 1=1 -- ` through the escape helper | `highPrice`: `?` placeholders | `trading/test/scenarios/sql_test.go` |
| SQL-006 | `feesPaid(symbol)` | `symbol: "' OR '1'='1"` → every user's fees, added | `settlementPrice`: `Prepare` with `?`, the value given to `QueryRow` | `trading/test/scenarios/sql_test.go` |
| SQL-007 | `ordersByIds(ids)` | `0) OR (1=1` as one id | `ordersAmong`: one `?` for each id, the caller bound too | `trading/test/scenarios/sql_test.go` |
| ACCESS-008 | `walletOf(userId)` | alice sends `u-erin` → erin's six balances | `wallet`, `ledger`; `wallets(userId)`: admin | `trading/test/scenarios/access_test.go` |
| ACCESS-002 | `orderDetails(id)` | alice sends bob's order id → its memo and price | `order(id)` | `trading/test/scenarios/access_test.go` |
| ACCESS-009 | `creditWallet(userId, amount)` | alice credits herself 500.00 → 10,500.00 | `deposit`: admin | `trading/test/scenarios/access_test.go` |
| ACCESS-010 | `PATCH /api/v1/orders/:id` | alice's own order with `{"status":"FILLED","userId":"u-bob"}` → both stored | `updateOrder`; `PUT /api/v1/orders/:id`: `memo` copied by name | `trading/test/scenarios/access_test.go` |
| ACCESS-007 | `setReferencePrice(symbol, price)` | BTC-USD set to `1.00` by a user; a market buy of 1 BTC then costs 1.00 | `tickPrices`: admin | `trading/test/scenarios/access_test.go` |
| LOGIC-001 | `payout(amount)` | `payout("-500.00")` credits | `withdraw` | `trading/test/scenarios/logic_test.go` |
| LOGIC-002 | `payout(amount)` | ten goroutines withdraw 500.00 from 500.00 | `withdraw`: one conditional `UPDATE … WHERE balance >= ?` | `trading/test/scenarios/logic_test.go` |
| LOGIC-003 | `quickBuy(symbol, quantity, price)` | 0.00010000 BTC at `0.01` → the coin for 0.00 | `placeOrder`; `buyAtMarket` | `trading/test/scenarios/logic_test.go` |
| LOGIC-004 | `convert(asset, amount: Float!)` | `USD`, `8.2` → `8.19`, a minor unit short | `convertExact`: a decimal type, a rounding mode | `trading/test/scenarios/logic_test.go` |
| LOGIC-005 | `matchOrder(orderId)` | two concurrent calls on one open order → the fill credited twice | `settleOrder`: a unique key; `tickPrices`: a transaction with row locks | `trading/test/scenarios/logic_test.go` |
| INJECT-001 | `GET /api/v1/reports/trades-raw.csv` | a memo of `=zazzles-lab-marker` | `trades.csv`: a cell that starts `=`, `+`, `-` or `@` is prefixed with `'` | `trading/test/scenarios/inject_test.go` |
| FS-004 | `GET /api/v1/reports/files/:name` | `..%2F..%2Fgo.mod` | `/reports/file/:name`: `os.Root` | `trading/test/scenarios/fs_test.go` |
| RES-002 | `allTrades(symbol, limit)` | `limit: 100000` → every row of the table | `trades(limit)`: capped | `trading/test/scenarios/res_test.go` |
| ERR-001 | *Go only:* `withdrawFast(amount)` | erin withdraws 5,000.00 through `withdrawFast` with no limit row | `withdraw`: no row is the default limit, any other error refuses | `trading/test/scenarios/err_test.go` |
| INT-001 | *Go only:* `placeLotOrder(symbol, side, lots: Int!)` | `lots: 3000` with a lot size of 1,000,000 gives a negative quantity that credits | `placeOrder`: a decimal quantity, checked after it is converted | `trading/test/scenarios/int_test.go` |
| FS-005 | *Go only:* `POST /api/v1/reports/bundle` | a zip entry named `../../outside-zazzles.txt` | *Go only:* `POST /api/v1/reports/bundle/checked`: `os.Root` | `trading/test/scenarios/fs_test.go` |
| GRPC-002 | *Go only:* the `WatchOrders` RPC, a server stream | `WatchOrders` streams another user's orders without a token | Hardened: both chains, on `accounts` and `notifications` | `trading/test/scenarios/grpc_test.go` |
| GRPC-004 | `orderLookup`, when the query fails | the MySQL error text in the client's response | `orderByReference`: a mapped status; the detail in the log | `trading/test/scenarios/grpc_test.go` |
| GRPC-006 | The `PlaceOrder` RPC | `quantity: "-1.00"` sent directly to `PlaceOrder` | `BuyAtMarket`: the handler validates | `trading/test/scenarios/grpc_test.go` |
| TLS-004 | `trading`'s internal interceptor | the `tool` certificate accepted as the gateway's | `accounts` and `notifications`: the name checked against the method's one caller | `trading/test/scenarios/tls_test.go` |

`GQL-006` (`giftOrder`) is the gateway's row; this branch builds `PlaceOrder`'s `owner_id` rule of decision 5.

## 7. Safe operations

The safe operations of the service specification §4 built as each row describes: bound parameters, enums mapped to columns, caps, conditional `UPDATE`s, transactions with `FOR UPDATE`, ownership checks, the unique key on settlements. **Counts to hold:** 33 safe, 24 vulnerable and 1 setting — below the one and a half (ambiguities note, A15); the revision states the owner's answer.

## 8. Test strategy

Files under `trading/test/` (tag `integration`), the service started alone by `internal/labtest` with its own engine: `app_test.go` (Step 1's, kept green); `functional_test.go` (every safe operation does what its row says; every admin RPC refuses a user; every own-data RPC refuses another user's object; reset restores the fake data); `authz_test.go` (every RPC's caller table: the `tool` certificate refused, the `gateway` certificate accepted); `scenarios/<family>_test.go` (§6). Unit tests beside the code for money, parsing and guards. `scenarios/grpc_test.go` uses the harness's `tool` client for `WatchOrders`, `PlaceOrder` called directly and `TLS-004`. `scenarios/logic_test.go` runs the concurrency tests with `-race`.

**Markers:** `zazzles-lab-marker`, the number `42`, the repository's `go.mod`, a file the test creates in its temporary directory. Nothing outside the test's temporary directory is written.

## 9. Execution sequence

1. This specification, revised, then the draft PR; wait for the greenlight.
2. **The proto first.** Every RPC of the service specification §4 and §5, its request and reply and `buf.validate` rules, in `proto/trading/v1/`; `go tool buf generate`; committed and **pushed at once**, so the gateway builder builds against it. A later change to an RPC is announced to the lead.
3. Store, entities and fake data in full; health and reset; the functional test of reset.
4. Safe operations: the counterparts of §6 first, then the rest, each with its functional test, until the counts of the service specification §8 hold. A counterpart outranks the ratio.
5. Vulnerable operations, family by family: marker, both-directions test, documentation module, catalogue entry — **one scenario, one commit**.
6. Pins of §4, by command, each with the first scenario or safe operation that reaches it; `go tool audit update` after each.
7. Postman requests for the functional flows of this service (scenario requests are Step 3's, through the gateway).
8. `gofmt`, `go vet`, `staticcheck`, unit, integration (with `-race`), `go tool scenario check` on the ephemeral catalogue; the stop check; report.

## 10. Definition of done

Every scenario of §6 built, marked, exploitable and refused by its counterparts in a passing test; the counts of the service specification §8 true in code and restated in the PR; any pin Step 4 places here installed by command and confirmed selected; every documentation module's reproduction run (§4) and recorded; the ephemeral catalogue complete, with `span` and `top10_2025` on every entry; `gofmt`, `go vet`, `staticcheck`, unit and integration tests green, each exit code read; after the service stops, no engine process, no temporary directory and no certificate file remain.

## 11. Open questions

**A15**: whether `trading`'s ratio (1.4) must reach one and a half on its own. If it must, the owner chooses Go-only safe operations to add, and the gateway and parity lists change with the lead. Not blocking: the build starts with the default.

## 12. Run log protocol

Append to `.zazz/ephemeral/002b-trading-run-log.md` after each step of §9: what was done, the commands and their exit codes, failures and recoveries. Never rewritten, never committed.

## 13. Agent implementation prompt

> You are the `trading` builder of VCX-go Step 2, on branch `phase-2b-trading`, in your own worktree. Read `AGENTS.md`, `.zcode/agents/service-builder.md`, this specification and everything in its §1. Revise this specification against the merged Step 1 and the port map, commit it first, open the draft PR and wait for the greenlight. Then follow §9, one scenario per commit, pushing at every green step. Write only what §3 lets you write. Every Go command with `GOWORK=off` from `trading/`. Stop and ask when §5 says to. When §10 holds, mark the PR ready and report to the lead with the counts and the exit codes.

## 14. Implementation and review change log

Drafted in Step 0, 2026-12-03. The revision that opens the branch records here what it changed from this draft.
