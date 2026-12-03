# ADR-006 — The scanners measured are Semgrep CE and zazzles; every row has a span

**Status:** Decided by the owner on 2026-12-03 (the scanners); the span key is the proposal's §5.1
**Date:** 2026-12-03

## Context

A lab is the answer key for some tool. This one is run against **Semgrep CE**, with its registry rules for Go, and **zazzles** Code Scan and Dependency Audit, which read JavaScript, TypeScript, Python and PHP today and not Go. zazzles' Go support is built against this lab; Semgrep CE is the baseline it is compared with. The two tools see differently: Semgrep CE analyses one file at a time; zazzles follows flows across functions and files, and its gRPC entry points are unary only.

## Decision

Every scenario carries a **span** — what a scanner has to follow to find it:

| Span | Meaning |
| --- | --- |
| `fn` | Source and sink in one function. A single-file pattern finds it |
| `svc` | Across functions or files of one process |
| `store` | Written by one request, read back by another, through a database |
| `rpc` | What makes it exploitable crosses the gRPC boundary between the gateway and a service |
| `set` | A setting or an option. No data flow |
| `logic` | A missing check, ordering or lock. No line a pattern can match |
| `direct` | Added to another span: exploited by a gRPC client that dials the service with a certificate |

The span is a field of every catalogue entry and every row of `tests/expected-scanner-findings.json`. **Every family of three or more whose weakness is a data flow** (`SQL`, `MONGO`, `XSS`, `FS`, `SSRF`, `DESER`, `RES`) **has at least one `fn` row and at least one `svc`, `store` or `rpc` row.** Some rows are placed for what zazzles lacks: `GRPC-002` is a streaming method on purpose; `CRYPTO-003` and `TLS-002` are where a committed-secret analyzer would be measured.

## Options considered

| Option | Why not |
| --- | --- |
| No named tool | The rows would be placed by convenience, and a tool's score could be settled by where the lab put a sink |
| Rows for Semgrep CE alone | zazzles' Go support would have no key for flows across files and processes |

## Consequences

- A row where Semgrep CE scores nothing is not a defect of the row.
- Neither tool runs in CI, and nothing of theirs is committed: the lab is the key, not the scoreboard.
- A data race is proven by `go test -race`, not by a scanner.
- Section 6's snapshot, with its reachability column, is the key for a Go ecosystem in zazzles Dependency Audit.
