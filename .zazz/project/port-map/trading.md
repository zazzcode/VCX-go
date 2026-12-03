# Port map — `trading`

The 27 rows of [the `trading` specification](../services/trading.md#7-scenarios--27), each placed in a Go file and function. How to read it: [the port map's README](README.md#2-how-to-read-a-row).

## Contents

- [1. Packages](#1-packages)
- [2. Rows](#2-rows)
- [3. Counts](#3-counts)
- [4. For the owner](#4-for-the-owner)

## 1. Packages

Module `trading/`. Every handler is a method of `*api.Server`, named as its RPC.

| Package | Files | What they hold |
| --- | --- | --- |
| `cmd/trading` | `main.go` | `main`: configuration, the two pools, `server.New`, the listener |
| `internal/server` | `server.go`, `caller.go`, `listen.go` | The gRPC server: options, interceptor chains, gateway-only methods; this service's own caller-name interceptor; the one TLS listener |
| `internal/api` | `markets.go`, `trades.go`, `orders.go`, `wallets.go`, `convert.go`, `reports.go`, `errors.go`, `lab.go` | One handler per RPC, by domain; the two ways an error becomes a status |
| `internal/store` | `markets.go`, `trades.go`, `orders.go`, `wallets.go`, `quote.go`, `pools.go` | Queries through `database/sql` and GORM; the quoting helper; the main and the legacy pool |
| `internal/reports` | `files.go`, `csv.go` | The report files under `REPORTS_DIR`; CSV cells |
| `internal/seed` | `seed.go` | The fake data of the specification's §3 |

## 2. Rows

| ID | Sink: file · function | Counterparts: file · function | Span | 2025 | Note |
| --- | --- | --- | --- | --- | --- |
| SQL-001 | `trading/internal/api/orders.go` · `(*Server).OrderLookup` | `trading/internal/api/orders.go` · `(*Server).GetOrder`, `(*Server).OrderByReference` | fn ✓ | A05 ✓ | The query is built and run in the handler |
| SQL-002 | `trading/internal/api/trades.go` · `(*Server).TradeHistory` | `trading/internal/api/trades.go` · `(*Server).ListTrades`, `(*Server).TradesNamed` | fn ✓ | A05 ✓ | GORM, legacy pool |
| SQL-003 | `trading/internal/store/markets.go` · `(*Store).SearchBySymbol`, called by `trading/internal/api/markets.go` · `(*Server).SearchMarkets` | `trading/internal/api/markets.go` · `(*Server).ListMarkets` → `trading/internal/store/markets.go` · `(*Store).List` | svc ✓ | A05 ✓ | Source in the handler, sink in the store's file |
| SQL-004 | `trading/internal/api/trades.go` · `(*Server).TradesSorted` | `trading/internal/api/trades.go` · `(*Server).ListTrades` | fn ✓ | A05 ✓ | `ListTrades` maps the enum with `clause.OrderByColumn` |
| SQL-005 | `trading/internal/store/trades.go` · `(*Store).Volume`, with `trading/internal/store/quote.go` · `quote`; called by `trading/internal/api/markets.go` · `(*Server).VolumeFor` | `trading/internal/api/markets.go` · `(*Server).HighPrice` | svc ✓ | A05 ✓ | The marker is on the query in `Volume`; `quote` is the helper the row names |
| SQL-006 | `trading/internal/api/trades.go` · `(*Server).FeesPaid` | `trading/internal/api/markets.go` · `(*Server).SettlementPrice` | fn ✓ | A05 ✓ | |
| SQL-007 | `trading/internal/store/orders.go` · `(*Store).ByIDs`, called by `trading/internal/api/orders.go` · `(*Server).OrdersByIds` | `trading/internal/api/orders.go` · `(*Server).OrdersAmong` → `trading/internal/store/orders.go` · `(*Store).AmongForUser` | svc ✓ | A05 ✓ | |
| ACCESS-008 | `trading/internal/api/wallets.go` · `(*Server).WalletOf` | `trading/internal/api/wallets.go` · `(*Server).MyWallet`, `(*Server).MyLedger`, `(*Server).Wallets` | logic ✓ | A01 ✓ | |
| ACCESS-002 | `trading/internal/api/orders.go` · `(*Server).OrderDetails` | `trading/internal/api/orders.go` · `(*Server).GetOrder` | logic ✓ | A01 ✓ | |
| ACCESS-009 | `trading/internal/api/wallets.go` · `(*Server).CreditWallet` | `trading/internal/api/wallets.go` · `(*Server).Deposit` | logic ✓ | A01 ✓ | |
| ACCESS-010 | `trading/internal/api/orders.go` · `(*Server).PatchOrder` | `trading/internal/api/orders.go` · `(*Server).UpdateOrder`, `(*Server).ReplaceOrderMemo` | fn ✓ | A01 → **A08** | CWE-915 is A08's in 2025 |
| ACCESS-007 | `trading/internal/api/markets.go` · `(*Server).SetReferencePrice` | `trading/internal/api/markets.go` · `(*Server).TickPrices` | logic ✓ | A01 ✓ | |
| LOGIC-001 | `trading/internal/api/wallets.go` · `(*Server).Payout` | `trading/internal/api/wallets.go` · `(*Server).Withdraw` | logic ✓ | A06 → **A05** | CWE-20 is A05's in 2025 |
| LOGIC-002 | `trading/internal/api/wallets.go` · `(*Server).Payout`, through `trading/internal/store/wallets.go` · `(*Store).Balance` then `(*Store).SetBalance` | `trading/internal/api/wallets.go` · `(*Server).Withdraw` → `trading/internal/store/wallets.go` · `(*Store).Debit` | logic ✓ | A06 · kept | The marker is on `SetBalance`'s call in `Payout` |
| LOGIC-003 | `trading/internal/api/orders.go` · `(*Server).QuickBuy` | `trading/internal/api/orders.go` · `(*Server).PlaceOrder`, `(*Server).BuyAtMarket` | logic ✓ | A06 · kept | |
| LOGIC-004 | `trading/internal/api/convert.go` · `(*Server).Convert` | `trading/internal/api/convert.go` · `(*Server).ConvertExact` | fn ✓ | A06 · kept | |
| LOGIC-005 | `trading/internal/api/orders.go` · `(*Server).MatchOrder` | `trading/internal/api/orders.go` · `(*Server).SettleOrder`; `trading/internal/api/markets.go` · `(*Server).TickPrices` | logic ✓ | A06 ✓ | |
| INJECT-001 | `trading/internal/api/reports.go` · `(*Server).TradesRawCsv`; the memo stored by `trading/internal/api/orders.go` · `(*Server).UpdateOrder` | `trading/internal/api/reports.go` · `(*Server).TradesCsv` → `trading/internal/reports/csv.go` · `cell` | store ✓ | A05 · kept | Written by one request, read back by another |
| FS-004 | `trading/internal/reports/files.go` · `(*Files).Read`, called by `trading/internal/api/reports.go` · `(*Server).ReportFiles` | `trading/internal/api/reports.go` · `(*Server).ReportFile` → `trading/internal/reports/files.go` · `(*Files).Open` | svc ✓ | A01 ✓ | `Open` uses `os.Root` |
| RES-002 | `trading/internal/store/trades.go` · `(*Store).All`, called by `trading/internal/api/trades.go` · `(*Server).AllTrades` | `trading/internal/api/trades.go` · `(*Server).ListTrades` | svc ✓ | A02 · kept | |
| ERR-001 | `trading/internal/api/wallets.go` · `(*Server).WithdrawFast` | `trading/internal/api/wallets.go` · `(*Server).Withdraw` | logic ✓ | A10 ✓ | dave and erin have no limit row |
| INT-001 | `trading/internal/api/orders.go` · `(*Server).PlaceLotOrder` | `trading/internal/api/orders.go` · `(*Server).PlaceOrder` | fn ✓ | A06 · kept | |
| FS-005 | `trading/internal/api/reports.go` · `(*Server).ImportBundle` | `trading/internal/api/reports.go` · `(*Server).ImportBundleChecked` | fn ✓ | A01 ✓ | |
| GRPC-002 | `trading/internal/server/server.go` · `New` (the unary chain alone); the stream is `trading/internal/api/orders.go` · `(*Server).WatchOrders` | `accounts/internal/server/server.go` · `New`; `notifications/internal/server/server.go` · `New` (both chains) | set, direct ✓ | A01 ✓ | |
| GRPC-004 | `trading/internal/api/errors.go` · `internalError`, called by `trading/internal/api/orders.go` · `(*Server).OrderLookup` | `trading/internal/api/errors.go` · `mappedError`, called by `(*Server).OrderByReference` | svc ✓ | A02 → **A10** | CWE-209 is A10's in 2025 (B1) |
| GRPC-006 | `trading/internal/api/orders.go` · `(*Server).PlaceOrder` (no `protovalidate` call) | `trading/internal/api/orders.go` · `(*Server).BuyAtMarket` | logic, direct ✓ | A06 → **A05** | CWE-20 is A05's in 2025 |
| TLS-004 | `trading/internal/server/caller.go` · `callerName` | `internal/rpcauth/caller.go` · `CallerName`, on `accounts` and `notifications` | logic, direct ✓ | A01 ✓ | |

## 3. Counts

From the operations of the [specification's §4 and §5](../services/trading.md#4-client-facing-operations-and-their-rpcs), one handler each: **24 vulnerable** — 16 GraphQL, 2 Go-only GraphQL, 3 REST, 1 Go-only REST, `WatchOrders`, `PlaceOrder` called directly — and **33 safe** — 23 GraphQL, 9 REST, 1 Go-only REST. **1.38 safe for every vulnerable one.** `TLS-004` is an interceptor, not an operation.

## 4. For the owner

- **The ratio** stays below one and a half here (A15). No row is moved to fix it; the lab's ratio holds.
- **`LOGIC-001` and `GRPC-006` move to A05**, because OWASP 2025 lists CWE-20 under Injection. Their write-ups lead with the mistake in the design (a signed amount, an unvalidated quantity), so the owner may prefer A06 kept as the proposal's mapping.
