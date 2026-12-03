# 003-integration, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

## 4. Decisions

1. **Every scenario through the gateway**, with the request a person would send: the operation of its row, the payload of its Step 2 specification. A `direct` row (`GRPC-002`, `GRPC-006`, `TLS-004`) is attacked by the harness's `tool` client, as a person's `grpcurl` would; a setting with no operation (`GRPC-001`, `TLS-002`, `TLS-003`, `TLS-005`) by the client its row needs. The counterpart is sent the identical payload by the same route.
2. **The cross-service rows are the reason this step exists**: `GRPC-003` → `ACCESS-005` (`x-user-id` sent to `/api/v1/me/summary`); `GQL-006`; `XSS-002` and `XSS-004` (an upload or a display name made through one route, rendered through another); `ERR-002`; `GQL-007` (the gateway-only RPCs called with the `gateway` certificate and no token). Each has a file of its own.
3. **The VCX-nestjs gateway collection** is copied from VCX-nestjs `main` with its commit recorded; it runs under VCX-go's Newman runner against `go tool start` with VCX-nestjs's environment values for ports and fake data. A request that fails is a parity defect in VCX-go, fixed where it lies (the gateway's mapping, usually), with the owner told — or, if VCX-go cannot match without breaking a scenario, reported to the owner and recorded.
4. **Scenario requests in Postman** go to the gateway, one per scenario with a test script; the `GRPC` and `TLS` rows that no HTTP request can show say they are proven by the end-to-end suite, as the catalogue rule allows.
5. **Expected scanner findings** are generated from the catalogue by `go tool scenario update`, with `span` on every row and the counterparts as `expectedFinding: false`.
6. **The run order of the end-to-end suite**: files that end a service (`SHARED-003`, `GRPC-008`) run with the harness's restart hook and never in parallel with another file; everything else may run in parallel within the limits the run log measures.

## 5. Agent implementation rules

AGENTS.md; commit and push at every green step; only this branch. Run the whole of the end-to-end suite and the collections before each push of a step that touches them. A counterpart that is not inert through the gateway, or a scenario that is not exploitable through it, **stops the step**: the lead reports it to the owner with the request and the response, and does not change the service without the owner's word.
