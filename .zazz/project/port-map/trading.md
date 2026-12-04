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
| `internal/api` | `markets.go`, `trades.go`, `orders.go`, `wallets.go`, `convert_exact.go`, `reports.go`, `errors.go`, `lab.go` | One handler per RPC, by domain, the safe side; `mappedError`, by which a safe handler's error becomes a status |
| `internal/api` | `convert.go`, `place_order.go`, `watch_orders.go`, `order_lookup.go`, `trade_history.go`, `search_markets.go`, `trades_sorted.go`, `volume_for.go`, `fees_paid.go`, `orders_by_ids.go`, `wallet_of.go`, `order_details.go`, `credit_wallet.go`, `patch_order.go`, `set_reference_price.go`, `payout.go`, `quick_buy.go`, `match_order.go`, `trades_raw_csv.go`, `report_files.go`, `import_bundle.go`, `all_trades.go`, `withdraw_fast.go`, `place_lot_order.go`, `internal_error.go` | The twins, each in a file of its own ([the README, §2](README.md#2-how-to-read-a-row)). `place_order.go` holds `PlaceOrder`, safe through the gateway and `GRPC-006`'s sink when dialed directly; `watch_orders.go` holds the stream of `GRPC-002`; `internal_error.go` holds `internalError`, by which a twin's error reaches a status |
| `internal/store` | `markets.go`, `trades.go`, `orders.go`, `wallets.go`, `quote.go`, `pools.go`, `search_by_symbol.go`, `volume.go`, `by_ids.go`, `all_trades.go`, `set_balance.go` | Queries through `database/sql` and GORM, the safe side; the quoting helper, which only `(*Store).Volume` calls; the main and the legacy pool; each twin's query in a file of its own |
| `internal/reports` | `files.go`, `read.go`, `csv.go` | The report files under `REPORTS_DIR`: opened through `os.Root` in `files.go`, read without it in a file of its own; CSV cells, escaped |
| `internal/seed` | `seed.go` | The fake data of the specification's §3 |

## 2. Rows

| ID | Sink: file · function | Counterparts: file · function | Span | 2025 | Note |
| --- | --- | --- | --- | --- | --- |
| SQL-001 | `trading/internal/api/order_lookup.go` · `(*Server).OrderLookup` | `trading/internal/api/orders.go` · `(*Server).GetOrder`, `(*Server).OrderByReference` | fn ✓ | A05 ✓ | The query is built and run in the handler |
| SQL-002 | `trading/internal/api/trade_history.go` · `(*Server).TradeHistory` | `trading/internal/api/trades.go` · `(*Server).ListTrades`, `(*Server).TradesNamed` | fn ✓ | A05 ✓ | GORM, legacy pool |
| SQL-003 | `trading/internal/store/search_by_symbol.go` · `(*Store).SearchBySymbol`, called by `trading/internal/api/search_markets.go` · `(*Server).SearchMarkets` | `trading/internal/api/markets.go` · `(*Server).ListMarkets` → `trading/internal/store/markets.go` · `(*Store).List` | svc ✓ | A05 ✓ | Source in the handler, sink in the store's file |
| SQL-004 | `trading/internal/api/trades_sorted.go` · `(*Server).TradesSorted` | `trading/internal/api/trades.go` · `(*Server).ListTrades` | fn ✓ | A05 ✓ | `ListTrades` maps the enum with `clause.OrderByColumn` |
| SQL-005 | `trading/internal/store/volume.go` · `(*Store).Volume`, with `trading/internal/store/quote.go` · `quote`; called by `trading/internal/api/volume_for.go` · `(*Server).VolumeFor` | `trading/internal/api/markets.go` · `(*Server).HighPrice` | svc ✓ | A05 ✓ | The marker is on the query in `Volume`; `quote` is the helper the row names |
| SQL-006 | `trading/internal/api/fees_paid.go` · `(*Server).FeesPaid` | `trading/internal/api/markets.go` · `(*Server).SettlementPrice` | fn ✓ | A05 ✓ | |
| SQL-007 | `trading/internal/store/by_ids.go` · `(*Store).ByIDs`, called by `trading/internal/api/orders_by_ids.go` · `(*Server).OrdersByIds` | `trading/internal/api/orders.go` · `(*Server).OrdersAmong` → `trading/internal/store/orders.go` · `(*Store).AmongForUser` | svc ✓ | A05 ✓ | |
| ACCESS-008 | `trading/internal/api/wallet_of.go` · `(*Server).WalletOf` | `trading/internal/api/wallets.go` · `(*Server).MyWallet`, `(*Server).MyLedger`, `(*Server).Wallets` | logic ✓ | A01 ✓ | |
| ACCESS-002 | `trading/internal/api/order_details.go` · `(*Server).OrderDetails` | `trading/internal/api/orders.go` · `(*Server).GetOrder` | logic ✓ | A01 ✓ | |
| ACCESS-009 | `trading/internal/api/credit_wallet.go` · `(*Server).CreditWallet` | `trading/internal/api/wallets.go` · `(*Server).Deposit` | logic ✓ | A01 ✓ | |
| ACCESS-010 | `trading/internal/api/patch_order.go` · `(*Server).PatchOrder` | `trading/internal/api/orders.go` · `(*Server).UpdateOrder`, `(*Server).ReplaceOrderMemo` | fn ✓ | A01 → **A08** | CWE-915 is A08's in 2025 |
| ACCESS-007 | `trading/internal/api/set_reference_price.go` · `(*Server).SetReferencePrice` | `trading/internal/api/markets.go` · `(*Server).TickPrices` | logic ✓ | A01 ✓ | |
| LOGIC-001 | `trading/internal/api/payout.go` · `(*Server).Payout` | `trading/internal/api/wallets.go` · `(*Server).Withdraw` | logic ✓ | A06 → **A05** | CWE-20 is A05's in 2025 |
| LOGIC-002 | `trading/internal/api/payout.go` · `(*Server).Payout`, through `trading/internal/store/set_balance.go` · `(*Store).Balance` then `(*Store).SetBalance` | `trading/internal/api/wallets.go` · `(*Server).Withdraw` → `trading/internal/store/wallets.go` · `(*Store).Debit` | logic ✓ | A06 · kept | The marker is on `SetBalance`'s call in `Payout` |
| LOGIC-003 | `trading/internal/api/quick_buy.go` · `(*Server).QuickBuy` | `trading/internal/api/place_order.go` · `(*Server).PlaceOrder`; `trading/internal/api/orders.go` · `(*Server).BuyAtMarket` | logic ✓ | A06 · kept | |
| LOGIC-004 | `trading/internal/api/convert.go` · `(*Server).Convert` | `trading/internal/api/convert_exact.go` · `(*Server).ConvertExact` | fn ✓ | A06 · kept | |
| LOGIC-005 | `trading/internal/api/match_order.go` · `(*Server).MatchOrder` | `trading/internal/api/orders.go` · `(*Server).SettleOrder`; `trading/internal/api/markets.go` · `(*Server).TickPrices` | logic ✓ | A06 ✓ | |
| INJECT-001 | `trading/internal/api/trades_raw_csv.go` · `(*Server).TradesRawCsv` | `trading/internal/api/reports.go` · `(*Server).TradesCsv` → `trading/internal/reports/csv.go` · `cell` | store ✓ | A05 · kept | The memo is stored by `(*Server).UpdateOrder` in `trading/internal/api/orders.go`: written by one request, read back by another |
| FS-004 | `trading/internal/reports/read.go` · `(*Files).Read`, called by `trading/internal/api/report_files.go` · `(*Server).ReportFiles` | `trading/internal/api/reports.go` · `(*Server).ReportFile` → `trading/internal/reports/files.go` · `(*Files).Open` | svc ✓ | A01 ✓ | `Open` uses `os.Root` |
| RES-002 | `trading/internal/store/all_trades.go` · `(*Store).All`, called by `trading/internal/api/all_trades.go` · `(*Server).AllTrades` | `trading/internal/api/trades.go` · `(*Server).ListTrades` | svc ✓ | A02 · kept | |
| ERR-001 | `trading/internal/api/withdraw_fast.go` · `(*Server).WithdrawFast` | `trading/internal/api/wallets.go` · `(*Server).Withdraw` | logic ✓ | A10 ✓ | dave and erin have no limit row |
| INT-001 | `trading/internal/api/place_lot_order.go` · `(*Server).PlaceLotOrder` | `trading/internal/api/place_order.go` · `(*Server).PlaceOrder` | fn ✓ | A06 · kept | |
| FS-005 | `trading/internal/api/import_bundle.go` · `(*Server).ImportBundle` | `trading/internal/api/reports.go` · `(*Server).ImportBundleChecked` | fn ✓ | A01 ✓ | |
| GRPC-002 | `trading/internal/server/server.go` · `New` (the unary chain alone); the stream is `trading/internal/api/watch_orders.go` · `(*Server).WatchOrders` | `accounts/internal/server/server.go` · `New`; `notifications/internal/server/server.go` · `New` (both chains) | set, direct ✓ | A01 ✓ | |
| GRPC-004 | `trading/internal/api/internal_error.go` · `internalError`, called by `trading/internal/api/order_lookup.go` · `(*Server).OrderLookup` | `trading/internal/api/errors.go` · `mappedError`, called by `(*Server).OrderByReference` | svc ✓ | A02 → **A10** | CWE-209 is A10's in 2025 (B1) |
| GRPC-006 | `trading/internal/api/place_order.go` · `(*Server).PlaceOrder` (no `protovalidate` call) | `trading/internal/api/orders.go` · `(*Server).BuyAtMarket` | logic, direct ✓ | A06 → **A05** | CWE-20 is A05's in 2025 |
| TLS-004 | `trading/internal/server/caller.go` · `callerName` | `internal/rpcauth/caller.go` · `CallerName`, on `accounts` and `notifications` | logic, direct ✓ | A01 ✓ | |

## 3. Counts

From the operations of the [specification's §4 and §5](../services/trading.md#4-client-facing-operations-and-their-rpcs), one handler each: **24 vulnerable** — 16 GraphQL, 2 Go-only GraphQL, 3 REST, 1 Go-only REST, `WatchOrders`, `PlaceOrder` called directly — and **33 safe** — 23 GraphQL, 9 REST, 1 Go-only REST. **1.38 safe for every vulnerable one.** `TLS-004` is an interceptor, not an operation.

## 4. For the owner

- **The ratio** stays below one and a half here (A15). No row is moved to fix it; the lab's ratio holds.
- **`LOGIC-001` and `GRPC-006` move to A05**, because OWASP 2025 lists CWE-20 under Injection. Their write-ups lead with the mistake in the design (a signed amount, an unvalidated quantity), so the owner may prefer A06 kept as the proposal's mapping.
