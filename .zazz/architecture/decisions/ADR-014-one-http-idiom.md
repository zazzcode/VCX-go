# ADR-014 — One HTTP idiom: `net/http`

**Status:** Accepted as the default of Q9, 2026-12-03
**Date:** 2026-12-03

## Context

VCX-nestjs shows the same job written two ways: three services on Fastify, one on Express. In VCX-go there is one HTTP server, the gateway.

## Decision

The gateway is written with `net/http` alone: one `http.ServeMux` with Go 1.22's method and wildcard patterns, middleware as `func(http.Handler) http.Handler`, `html/template` and `text/template` from the standard library, `http.SetCookie`, `http.CrossOriginProtection`.

## Options considered

| Option | Why not |
| --- | --- |
| The pass-through routes on `gin`, the most used Go router (Q9's alternative) | Keeps the first lab's "two idioms", at the price of a second router in one process, and a framework's defaults a scanner would be measured on instead of the standard library's |
| `chi` | Close to `net/http`, and adds nothing `ServeMux` lacks since Go 1.22 |

## Consequences

- Every HTTP sink is a standard-library call, which is what a scanner's Go rules know best.
- `CONFIG-002`'s "public scope" is a sub-mux mounted without the header middleware; `CONFIG-004`'s pprof is `import _ "net/http/pprof"` on `http.DefaultServeMux`, which that scope serves.
