# 002d-gateway, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

The first test that must fail, then pass — the helper every REST scenario crosses:

```go
// gateway/test/helpers_test.go
func TestRestCallCopiesHeaders(t *testing.T) {
	// A REST request with x-user-id: u-admin reaches the stub service with that metadata;
	// the same header on a GraphQL request does not; x-internal-token never does.
}
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations.

**Phase 1: Specification**

1.1. Revise this specification; commit; open the draft PR; wait for the greenlight.

**Phase 2: Helpers and clients**

2.1. `graphCall`, `restCall` (D-2), `TLS-001`'s client; their tests; one scenario per commit (`GRPC-003`, `GRPC-007`, `TLS-001`).
2.2. Run: `go test -race ./...`. Expect exit 0.

**Phase 3: The mapping**

3.1. Service by service as each proto is pushed: resolvers and routes calling their RPCs; the error mapping; `mapping_test.go` growing with them.
3.2. Run: tests and parity at every commit. Expect exit 0.

**Phase 4: Own endpoints and settings**

4.1. The 14 safe endpoints, counterparts first.
4.2. Settings `GQL-001` to `GQL-004`, `RES-003`, each with its hardened twin's test.

**Phase 5: Vulnerable endpoints**

5.1. Own vulnerable endpoints, the G rows and the Go-only routes (`ERR-002`, `SHARED-001`, `/debug/pprof/`): one scenario per commit with marker, test, documentation module, catalogue entry.
5.2. One regression check per family.

**Phase 6: Finish**

6.1. Postman requests for its own functional flows.
6.2. Run: everything of §6; `git diff main --stat`.
6.3. Dispatch the verifier; mark the PR ready; report to the lead.
