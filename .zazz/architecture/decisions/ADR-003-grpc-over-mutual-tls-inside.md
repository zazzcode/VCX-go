# ADR-003 — gRPC over mutual TLS inside; HTTP/1.1 cleartext at the edge

**Status:** Decided by the owner on 2026-12-03 (TLS inside, with the `TLS` family); gRPC and no HTTP on a service follow Q2 and Q3's defaults
**Date:** 2026-12-03

## Context

VCX-nestjs is cleartext everywhere: its tools cannot speak HTTP/2 without TLS, and its services had to be reached over HTTP by them, which needed two HTTP/1.1 relays. In VCX-go nothing has to reach a service but the gateway and a test, so the inside can be encrypted, and a gRPC surface is what no HTTP lab can show.

## Decision

- **Inside:** gRPC over HTTP/2 with TLS 1.3, **mutual**. The launcher makes a certificate authority and one certificate per process at every start, in memory, and hands them to each child as it hands the two secrets. Every service asks every caller for a certificate the authority signed, and reads its name where a method has one caller.
- **The edge:** HTTP/1.1 cleartext on `127.0.0.1:3000`, as in the first lab.
- **No HTTP on a service** (Q2): the gateway is the one HTTP server, and the per-service collections are re-pointed at it.
- **The TLS family:** five scenarios, one per service and two on `accounts`, where a listener or a client departs from the baseline (`TLS-001` to `TLS-005`).

## Options considered

| Option | Why not |
| --- | --- |
| gRPC in cleartext (`insecure.NewCredentials()`) | Free of cost here, but the lab would lose the `TLS` family and the caller's name |
| `grpc-gateway` on each service, keeping an HTTP listener (Q2's alternative) | Keeps the 152 requests as they are and adds flaws worth studying, at the price of a hybrid inside |
| TLS without client certificates | A caller could not be named; `TLS-004` would have no baseline to depart from |

## Consequences

- Nothing between the gateway and a service can read the traffic. Every scenario is driven from the gateway, or by a gRPC client the harness holds a certificate for.
- A person's gRPC client needs the run's authority and a client certificate (ambiguities A3).
- `internal/labtls` is shared and the lead's; each departure from it is a scenario in a service.
- The edge stays reachable by curl, Postman, Newman and Burp without a TLS setup.
