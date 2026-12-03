# ADR-005 — Ephemeral stores, started by the lab's own launcher in Go

**Status:** Accepted 2026-12-03 (proposal §3 and §4)
**Date:** 2026-12-03

## Context

The application is started, seeded, exercised and stopped. VCX-nestjs runs MongoDB 8.2.6 and MySQL 8.4.9 from binaries that two npm packages download, and SQLite from WebAssembly in process. Go has no equivalent of those two packages.

## Decision

The same three engines. `internal/launcher` fetches the two binaries from the same download services, checks each against a pinned digest, prepares a fresh data directory in the run's temporary directory, starts each bound to loopback, and stops and removes them on every exit it can intercept. SQLite runs in the `notifications` process through `modernc.org/sqlite`, in memory. Every start loads the same fake data; `POST /api/v1/lab/reset` reloads it.

## Options considered

| Option | Why not |
| --- | --- |
| Containers | Something to install; the first lab needs nothing installed |
| Other engines (an embedded document store, SQLite for trading) | The injection, race and transaction scenarios would lose their grammar and their meaning |
| `github.com/mattn/go-sqlite3` | cgo; `modernc.org/sqlite` is pure Go |

## Consequences

- The launcher needs the network once per machine; downloads finish before any listener opens, and the outbound record starts after.
- A killed launcher can leave a directory behind; the documentation says to stop the lab as a whole.
- The engines' versions and digests are pinned in code and moved deliberately.
