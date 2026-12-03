# ADR-009 — Operations that exist in Go only, listed and set aside by parity

**Status:** Accepted as the default of Q12, 2026-12-03
**Date:** 2026-12-03

## Context

The client-facing API is the contract, and schema and route parity hold it. Some Go-native scenarios need an operation the first lab does not have: an error ignored on a withdrawal limit, an integer conversion on lots, an archive upload, a secret sealed with a nonce, a feed fetched after a guard, a gzip import, a handler that keeps a request's claims, an `http.Error` with no `return`, and a streaming RPC.

## Decision

- A Go-native scenario lives on an operation the API already has **wherever one fits** (`ACCESS-011`, `RES-004`, `SHARED-002`, `SHARED-003`, `CRYPTO-004`).
- Where none fits, the operation is **Go only**: its GraphQL fields in `gql/go-only.graphql`, its REST routes in `gql/go-only-routes.txt`. Parity reads both and sets aside exactly what they name.
- An operation added to VCX-go and not listed fails parity; so does a listed operation that VCX-nestjs also serves.

| Service | Go-only operations | For |
| --- | --- | --- |
| gateway | `DELETE /api/v1/admin/sessions/{userId}`; `GET /api/v1/me/summary`; `GET /debug/pprof/` and below | `ERR-002`; `SHARED-001` and `ACCESS-005`'s edge route; `CONFIG-004` |
| trading | `withdrawFast`; `placeLotOrder`; `POST /api/v1/reports/bundle` and `/bundle/checked`; the `WatchOrders` RPC, not exposed | `ERR-001`; `INT-001`; `FS-005`; `GRPC-002` |
| notifications | `setWebhookSecret`, `rotateWebhookSecret`; `fetchAlertFeed`; `POST /api/v1/alerts/import.gz` and `/alerts/import/gzip` | `CRYPTO-005`; `SSRF-004`; `RES-005` |

## Options considered

| Option | Why not |
| --- | --- |
| Add each to both labs, built safely in VCX-nestjs (Q12's alternative) | Identical APIs, at the price of work in the first repository for every Go row |
| No parity check | The API would drift, and the first lab's gateway collection would stop being a test of this one |

## Consequences

- The names are working names that describe features; the specifications keep them (ambiguities A11).
- A Go-only operation is counted with its service's safe or vulnerable operations like any other.
- The VCX-nestjs gateway collection never calls a Go-only operation, by construction.
