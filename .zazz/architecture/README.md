# Architecture

The intended technical shape of the system. A specification links to the section it depends on instead of restating the design. If implementation shows a decision here is wrong, the document changes through review — one step does not silently fork the shape.

| Document | Holds |
| --- | --- |
| [project.md](project.md) | System context, the four processes, communication and data ownership at a glance, cross-cutting concerns, the important flows, risks, the index of decisions |
| [service-communication.md](service-communication.md) | The edge, gRPC over mutual TLS, the run's authority, the proto layout, metadata and identity, interceptors, deadlines and errors, outbound requests, startup order |
| [data-architecture.md](data-architecture.md) | The three stores and their Go drivers, entities, money, fake data, reset, transactions |
| [api-design.md](api-design.md) | The one schema, the gateway's REST routes, schema and route parity, the Go-only operations, errors, conventions |
| [security-model.md](security-model.md) | Trust boundaries with mTLS inside, the functional baseline in Go, the safety rails, how a deliberate flaw is added, the HTTP-sink rule |
| [testing-strategy.md](testing-strategy.md) | Test layers under `go test`, the harness and its certificates, races under `-race`, Newman, ground truth with spans, CI |
| [repository-layout.md](repository-layout.md) | Modules, the tree, tooling and versions, conventions |
| [decisions/](decisions/README.md) | Decision records |

## Levels

These are project-level documents. Design that belongs to one deliverable lives in the step's [specification](../specifications/README.md). The API of each service, its RPCs and its scenarios live in its [service specification](../project/services/README.md).
