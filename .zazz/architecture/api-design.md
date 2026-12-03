# API design

**Status:** written in Step 0, 2026-12-03. The API of each service, and the RPC behind each operation, is in its [service specification](../project/services/README.md). This page holds what they share, and the parity that keeps the API the first lab's.

## Contents

- [1. The contract](#1-the-contract)
- [2. Surface map](#2-surface-map)
- [3. Conventions](#3-conventions)
- [4. The one schema](#4-the-one-schema)
- [5. Errors](#5-errors)
- [6. Schema and route parity](#6-schema-and-route-parity)
- [7. Operations that exist in Go only](#7-operations-that-exist-in-go-only)
- [8. GraphQL and injection in Go](#8-graphql-and-injection-in-go)

## 1. The contract

**The client-facing API of VCX-go is VCX-nestjs's**: every path, method, status, JSON shape, error shape, cookie and GraphQL type, on the same address. It is the API a web client will be built against, and the one a scanner's DAST half meets. Two checks hold it: schema and route parity from Step 1, and VCX-nestjs's gateway collection passing unchanged from Step 3.

## 2. Surface map

| Surface | Address | Who calls it | Built with |
| --- | --- | --- | --- |
| GraphQL | `POST` and `GET /graphql` on the gateway | Any client | gqlgen, schema first, on `net/http` |
| REST | `/api/v1/*`, `/docs`, `/docs/json` on the gateway | Any client | `net/http` handlers |
| gRPC | `127.0.0.1:3101` to `3103` | The gateway; the harness and a person's tool, with a certificate | grpc-go |

There is no `/internal/*` and no subgraph: what the first lab's gateway forwarded to `/internal/*`, VCX-go's gateway serves itself and resolves with an RPC.

## 3. Conventions

| Concern | Rule |
| --- | --- |
| Names | As VCX-nestjs. RPCs in `PascalCase`, fields in `snake_case` in the `.proto` |
| Identifiers | GraphQL `ID`, always a string |
| Money | `Decimal`, a string; `vcx.common.v1.Decimal` on the wire. Never a float, except `convert(amount: Float!)` (`LOGIC-004`) |
| Time | `DateTime`, ISO 8601 in UTC; `google.protobuf.Timestamp` on the wire |
| JSON | The `JSON` scalar; `google.protobuf.Value` or `Struct` on the wire. The one way an object reaches a handler untyped |
| Input | gqlgen-generated input structs at the edge; `buf.validate` rules in the `.proto`, called by the handler; REST JSON decoded into an input struct with `DisallowUnknownFields` |
| Pagination | `limit` defaults to 50, capped at 200 in the baseline |
| Versioning | REST by path (`/api/v1`) |
| Names in code | Neutral |

## 4. The one schema

`gql/schema.graphql` is the client-facing SDL **the first lab composes**, written out as one file: every type, field and argument of VCX-nestjs's supergraph, with the federation directives removed. `gql/go-only.graphql` extends it with the Go-only operations. gqlgen generates the gateway's resolvers from both. The gateway owns the schema; the services know nothing of GraphQL.

| VCX-nestjs | VCX-go |
| --- | --- |
| `User @key(fields: "id")`, extended by `trading` and `notifications` | `User`, with every field; `User.wallets`, `User.orders`, `User.trades`, `User.ledger` resolved by `trading`; `User.alerts`, `User.deliveries`, `User.webhookUrl`, `User.notificationSettings` by `notifications` |
| `Order.user @provides(fields: "id")` | `Order.user`, resolved by `accounts.UsersByIds` (batched per request) |
| `_entities`, `_service` on each subgraph | Gone. What `GQL-007` was becomes the gateway-only RPCs of `accounts` and `notifications`, served to any certificate holder |

## 5. Errors

The first lab's shapes, exactly.

- **REST:** `{ "statusCode": 403, "message": "Forbidden resource", "error": "Forbidden" }`, with the HTTP status.
- **GraphQL:** an error with `extensions.code`: `UNAUTHENTICATED`, `FORBIDDEN`, `BAD_USER_INPUT`, `NOT_FOUND`, `CONFLICT`, `SERVICE_UNAVAILABLE`, and whatever else Step 1 finds VCX-nestjs answering.
- A service answers a status and a `vcx.common.v1.ErrorDetail` carrying the NestJS body; the gateway maps it ([service-communication.md §9](service-communication.md#9-deadlines-failures-and-errors)).
- A stack is never in a response, except `GQL-004`, `INFO-002`, and the driver text of `GRPC-004`.

## 6. Schema and route parity

Built in Step 1 by the lead, under `tools/parity`.

| Check | Compares | With | Sets aside |
| --- | --- | --- | --- |
| Schema parity | The schema VCX-go serves, read by introspection from a started gateway | `gql/vcx-nestjs.introspection.json`: VCX-nestjs's introspection result, committed with the commit it was taken from | Every field, argument and type named in `gql/go-only.graphql` |
| Route parity | Every method and path the gateway's mux registers | `gql/vcx-nestjs.routes.json`: VCX-nestjs's gateway routes, its own and passed through, committed with the commit | Every route in `gql/go-only-routes.txt` |

- Compared: type names and kinds, fields, arguments and their types, nullability, list-ness, enum values, input fields, default values. Not compared: descriptions, directive order, the order of fields.
- **It fails the build** when VCX-go serves something the snapshot does not have and the Go-only lists do not name, or lacks something the snapshot has.
- The snapshots are refreshed by `tools/parity snapshot`, from a VCX-nestjs started on other ports, whenever VCX-nestjs's API changes; Steps 3 and 5 refresh them from VCX-nestjs `main` ([ambiguities note, A6](../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md)).

## 7. Operations that exist in Go only

[ADR-009](decisions/ADR-009-go-only-operations-outside-parity.md). Where a Go-native scenario fits an operation the API already has, it lives there: `ACCESS-011` on `checkAccount`, `RES-004` on the legacy upload, `SHARED-002` on `updateNotificationSettings`, `SHARED-003` on `testWebhook`, `CRYPTO-004` on every RPC of `notifications`. Where none fits:

| Service | GraphQL (`gql/go-only.graphql`) | REST (`gql/go-only-routes.txt`) | RPC only | For |
| --- | --- | --- | --- | --- |
| gateway | — | `DELETE /api/v1/admin/sessions/{userId}`; `GET /api/v1/me/summary`; `GET /debug/pprof/` and below | — | `ERR-002`; `SHARED-001`, `ACCESS-005`'s edge route; `CONFIG-004` |
| trading | `withdrawFast(amount)`; `placeLotOrder(symbol, side, lots)` | `POST /api/v1/reports/bundle`; `POST /api/v1/reports/bundle/checked` | `WatchOrders` (server stream) | `ERR-001`; `INT-001`; `FS-005`; `GRPC-002` |
| notifications | `setWebhookSecret(secret)`; `rotateWebhookSecret(secret)`; `fetchAlertFeed(url)` | `POST /api/v1/alerts/import.gz`; `POST /api/v1/alerts/import/gzip` | — | `CRYPTO-005`; `SSRF-004`; `RES-005` |

An operation added to VCX-go and not listed fails parity.

## 8. GraphQL and injection in Go

GraphQL's types still refuse an object where a scalar is declared, so an injection reaches a handler by one of these doors, and the service specifications place scenarios at each:

| Door | Example | Scenarios |
| --- | --- | --- |
| A REST body decoded into a map or a model | `POST /api/v1/auth/login` decoded into `bson.M`; `PATCH /api/v1/profile` into `User` | `MONGO-001`, `ACCESS-004`, `ACCESS-010` |
| A `JSON` scalar, carried as `google.protobuf.Struct` | `findUsers(filter: JSON)` | `MONGO-002`, `MONGO-005`, `MONGO-006` |
| A query string parsed by hand | `?filter[role][$ne]=USER` | `MONGO-003` |
| A string formatted into SQL | `orderLookup(id: "0' OR '1'='1")` | `SQL-001` to `007` |
| JSON inside a string, parsed by the application | `updateNotificationSettings(settings: "{…}")` | `SHARED-002` |
| Metadata the gateway was not meant to send | `x-user-id` copied by `restCall` | `GRPC-003` → `ACCESS-005` |
