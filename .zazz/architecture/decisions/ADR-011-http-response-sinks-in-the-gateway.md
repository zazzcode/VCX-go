# ADR-011 — A sink that writes the HTTP response is in the gateway; `XSS-001` crosses the boundary on purpose

**Status:** Accepted 2026-12-03 (proposal §5.2)
**Date:** 2026-12-03

## Context

Only the gateway has an `http.ResponseWriter`. In VCX-nestjs a service wrote its own response, cookies and headers included, and the gateway passed them on. Here a service answers a gRPC message; a cookie, a content type, a header or a page written in a service would be a sink no scanner sees and no reader can find.

## Decision

- A weakness that lives in the HTTP response has its sink in the gateway, whichever service owns the data. Four rows move to the gateway for that reason — `COOKIE-001`, `COOKIE-002`, `XSS-002`, `XSS-004` — and two because the graph does: `GQL-005`, `GQL-006`.
- **One row is kept in its service on purpose: `XSS-001`.** `notifications` builds the announcement page with `text/template`; the gateway writes the bytes as `text/html`. It is the one row whose span is the gRPC boundary itself, and the one a scanner that stops at a process boundary cannot find. Its documentation says so.
- A weakness that ends inside a service — a query, a file read, a command, a fetch — stays where it is.
- `AGENTS.md` carries the rule: a sink that writes the HTTP response is in the gateway, and a scenario kept in a service across the boundary is named as such.

## Consequences

- The counts move: gateway 13 → 26, accounts 33 → 31, trading 21 → 27, notifications 10 → 17.
- A REST route's behaviour may be split: its handler in the gateway (the cookie, the content type) and its RPC in a service (the session, the stored type). A route carries a scenario of each where it has a sink of each (`POST /api/v1/auth/token`: `COOKIE-001` in the gateway, `INFO-001` in `accounts`).
- The gateway builder writes four sinks over data it does not own; the service specifications say which RPC reply field carries it (`Document.mime_type`, `UserRecord.password_hash`, the announcement page's bytes).
