# ADR-004 — One GraphQL schema, owned by the gateway, with gqlgen

**Status:** Accepted as the default of Q3, 2026-12-03
**Date:** 2026-12-03

## Context

VCX-nestjs composes three Apollo subgraphs in its gateway. Federation in Go would need a subgraph on each service, which is HTTP inside again, against ADR-003.

## Decision

The gateway owns one schema, `gql/schema.graphql`: the SDL VCX-nestjs's gateway composes, written out as one file, without federation directives. `gql/go-only.graphql` extends it ([ADR-009](ADR-009-go-only-operations-outside-parity.md)). gqlgen generates the resolvers; each resolver calls an RPC. There is no GraphQL inside a service.

## Options considered

| Option | Why not |
| --- | --- |
| Federation, a Go subgraph per service (gqlgen's federation plugin) | HTTP on every service; a second API paradigm inside |
| `graphql-go/graphql`, code first | gqlgen is the most used Go GraphQL server and generates from SDL, which is what parity compares |
| A schema per service, stitched in the gateway | The same composition problem, without federation's tooling |

## Consequences

- `GQL-005`, `GQL-006` move to the gateway, where the graph is; `GQL-007` becomes the gateway-only RPCs of `accounts` and `notifications` served to any certificate holder.
- gqlgen has no batching transport: `GQL-003`'s transport is written by the lab, as teams do, so that the first lab's array request works unchanged.
- The schema file is the parity contract and the lead's; the gateway builder writes resolvers against it and asks the lead to change it.
- Field resolvers that cross services (`User.wallets`, `Order.user`) are batched per request inside the gateway, never across requests.
