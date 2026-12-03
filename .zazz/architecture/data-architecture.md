# Data architecture

**Status:** written in Step 0, 2026-12-03. Versions are read again, and pinned, in Step 1.

## Contents

- [1. One store per service](#1-one-store-per-service)
- [2. Why the stores are ephemeral](#2-why-the-stores-are-ephemeral)
- [3. The engines and the launcher](#3-the-engines-and-the-launcher)
- [4. Data access in Go](#4-data-access-in-go)
- [5. Money](#5-money)
- [6. Entities](#6-entities)
- [7. Transactions, and why none crosses a service](#7-transactions-and-why-none-crosses-a-service)
- [8. The fake data](#8-the-fake-data)
- [9. Prices](#9-prices)
- [10. Reset](#10-reset)

## 1. One store per service

| Service | Engine | How it runs | Go driver | What is left after shutdown |
| --- | --- | --- | --- | --- |
| `accounts` | MongoDB 8.2 (the first lab's 8.2.6 unless Step 1 records a reason) | A real `mongod` child of the launcher on a loopback port, against a temporary data directory | `go.mongodb.org/mongo-driver/v2` | Nothing |
| `trading` | MySQL 8.4 (the first lab's 8.4.9 unless Step 1 records a reason) | A real `mysqld` child of the launcher, initialised into a temporary directory | `database/sql` with `github.com/go-sql-driver/mysql`; GORM (`gorm.io/gorm`, `gorm.io/driver/mysql`) for `SQL-002`, `SQL-004` and their counterparts | Nothing |
| `notifications` | SQLite | Inside the service process, in memory | `database/sql` with `modernc.org/sqlite` (pure Go, no cgo) | Nothing: never on disk |

The same engines as VCX-nestjs, so that the injection, race and transaction scenarios keep their meaning and their grammar.

## 2. Why the stores are ephemeral

Unchanged from the first lab ([ADR-005](decisions/ADR-005-ephemeral-stores-and-the-go-launcher.md)): no data worth keeping, exploits are destructive and a reset undoes them, a scanner must see the same target every time, nothing should have to be installed, and the host should be as it was.

## 3. The engines and the launcher

There is no `mongodb-memory-server` or `mysql-memory-server` in Go. `internal/launcher` does their job, from the same two download services:

| Task | How |
| --- | --- |
| Fetch | The pinned version for the machine's platform, from MongoDB's download service and MySQL's CDN, into a cache directory (`VCX_ENGINE_CACHE`, default under `os.UserCacheDir()`) |
| Check | A SHA-256 digest pinned in `internal/launcher`, per version and platform |
| Prepare | MongoDB: a fresh `--dbpath` in the run's temporary directory. MySQL: `mysqld --initialize-insecure` into a fresh `--datadir` |
| Start | Bound to `127.0.0.1` on a free port; the address passed to the service |
| Stop | The process stopped, the directory removed, on every exit the launcher can intercept |

A test of one service starts only its own engine, through `internal/labtest`. The download happens before any listener opens; the outbound record starts after it.

## 4. Data access in Go

| Service | Baseline (the counterparts) | What the vulnerable twins do instead |
| --- | --- | --- |
| `accounts` | Typed filters: `bson.D{{Key: "email", Value: email}}` built field by field from typed fields; an `options.Find()` whose sort, projection and limit come from enums and caps | A request decoded into `bson.M` and used as a filter, sort, projection or `$set` (`MONGO-001` to `006`) |
| `trading` | `database/sql` with `?` placeholders; GORM with `Where("symbol = ?", s)` and `clause.OrderByColumn` from an enum; a conditional `UPDATE … WHERE balance >= ?`; transactions with `SELECT … FOR UPDATE` | `fmt.Sprintf` or `+` into SQL, through `database/sql` or GORM (`SQL-001` to `007`) |
| `notifications` | `database/sql` with `?` placeholders | — its scenarios are not in the store |

`trading` opens two pools: the main one, and a legacy pool whose DSN sets `multiStatements=true`, used by the seven `SQL` twins only. Each `SQL` write-up says what stacked statements add.

## 5. Money

| Concept | Rule |
| --- | --- |
| Unit | Integer minor units: cents for dollars, hundred-millionths for coins |
| Storage | `BIGINT` in MySQL; `int64` in Go |
| Arithmetic | `int64` only; a result that would need less than one minor unit is rounded half up, once, at the edge of the operation. Conversions use a decimal type with an explicit rounding mode (`convertExact`) |
| API | The `Decimal` scalar, a string such as `"65000.00"`; `vcx.common.v1.Decimal` on the wire |

`LOGIC-004` (`float64`) and `INT-001` (`int32` that wraps) are the two places the rule is broken.

## 6. Entities

The same entities as VCX-nestjs. Each service specification gives their fields; this is the shape the design depends on.

| Service | Entity | Holds |
| --- | --- | --- |
| `accounts` | `User` | `email`, `displayName`, `passwordHash`, `role`, `preferences`, `avatarUrl` |
| | `Session` | `userId`, `revokedAt`, `expiresAt` |
| | `Document` | `userId`, `storedName`, `originalName`, `mimeType`, `size` |
| `trading` | `Market`, `Wallet`, `LedgerEntry`, `Order`, `Trade`, `PriceTick`, `Report` | As VCX-nestjs; plus `DailyLimit` (`userId`, `amount`), for `ERR-001` and `withdraw` |
| `notifications` | `Alert`, `Delivery`, `Announcement`, `UserSettings` | As VCX-nestjs; `UserSettings` gains `webhookSecret` (sealed), for `CRYPTO-005` and its twin |

`userId` in `trading` and `notifications` refers to a user owned by `accounts`. There is no foreign key across stores.

## 7. Transactions, and why none crosses a service

| Operation | Guarantee | How |
| --- | --- | --- |
| Placing an order | Atomic | One MySQL transaction: balances, order, trade, ledger |
| Withdrawal | Atomic, conditional, within the daily limit | One `UPDATE … WHERE balance >= ?`, the affected rows checked; the limit read with its error handled |
| A price tick with fills | Atomic per tick | A transaction with row locks, a unique key on (`orderId`, `tickId`) |
| A profile update | Atomic | One document update |
| Reset | Per service | Each service clears and reloads its own store |

No operation touches two stores.

## 8. The fake data

Each service seeds its own store at start and on reset. **The fake users have fixed identifiers**, declared once in `internal/labdata`, with the markets' starting prices. The values are VCX-nestjs's, so a request written for one lab finds the same data in the other.

| Data | Values |
| --- | --- |
| Administrator | `u-admin`, `admin@vcx.exchange`, password `admin-lab-only`, role `ADMIN`, no wallet |
| Users | `u-alice`, `u-bob`, `u-carol`, `u-dave`, `u-erin`, at `<name>@vcx.exchange`, passwords `<name>-lab-only`, role `USER` |
| Starting dollars | alice 10,000.00, bob 5,000.00, carol 2,500.00, dave 1,000.00, erin 500.00. Every coin balance 0 |
| Daily limits | alice, bob, carol: 2,000.00; dave and erin: **no row**, so the default applies (`ERR-001`'s precondition) |
| Markets | BTC-USD 65,000.00, ETH-USD 3,200.00, SOL-USD 150.00, XRP-USD 0.50, DOGE-USD 0.12 |
| Open orders | Two resting limit orders per market, from different users |
| Trades | Three per market, one with a plain-text `memo` |
| Alerts | One per user, on different markets; webhook URLs `http://127.0.0.1:4010/webhook/<name>` |
| Announcements | One, plain text |
| Documents, reports | One PNG and one PDF for alice; one report per user |

Step 1 copies identifiers, emails and values from VCX-nestjs's `libs/lab-data` and seed modules, and a unit test compares them with a committed list taken from that repository.

## 9. Prices

A tick draws a small change per market from a seeded generator, so the same number of ticks gives the same prices. Open limit orders crossed by the tick are filled. Alerts are evaluated by a separate call to `notifications`.

## 10. Reset

`POST /api/v1/lab/reset` on the gateway calls `Lab.Reset` on every service with `x-internal-token`. Each clears its store and reseeds. Not atomic across services; a service that fails is reported by name.
