# ADR-012 — A counterpart for every vulnerable operation; about one and a half safe per vulnerable

**Status:** Carried from VCX-nestjs (its ADR-013, decided by the owner on 2026-11-26 and 2026-11-27), 2026-12-03
**Date:** 2026-12-03

## Context

A scanner is scored on false positives as much as on findings. A counterpart that receives the identical payload and stays inert is where a false positive is measured. The first lab settled on about one and a half safe operations for every vulnerable one, and a counterpart for every vulnerable operation, where two to one had been the first plan.

## Decision

- **Every vulnerable operation has a protected counterpart**: an operation that receives the identical payload and stays inert, by a named technique; a second where a second technique exists.
- **A setting has its hardened value** instead, recorded beside the weak one; where another service holds the hardened value (`GRPC-001`, `GRPC-002`, `GRPC-005`, `TLS-003`, `TLS-005`, `GQL-007`), the test asserts that service refuses.
- **About one and a half safe operations for every vulnerable one**, counted per service. Where the two rules disagree, the counterpart is built and the ratio gives way.
- Every new row of VCX-go names at least one counterpart, so the ratio stays near one and a half. Step 0's port map counts again.

## Consequences

- Each service specification has a **Counts** line, recounted by Step 0's [port map](../../project/port-map/README.md#3-counts).
- A `GRPC` counterpart is an interceptor or an option, never a comment.
- A counterpart is a scoped claim: "this pattern defeats this flaw for this payload", never "secure".
