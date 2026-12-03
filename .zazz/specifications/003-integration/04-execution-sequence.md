# 003-integration, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

The first end-to-end test that must fail, then pass — the row that only the whole lab can show:

```go
// tests/e2e/cross_access005_test.go
func TestGRPC003ReachesACCESS005(t *testing.T) {
	// GET /api/v1/me/summary with alice's token and x-user-id: u-admin answers the administrator's profile;
	// the GraphQL `me` with the same header answers alice.
}
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations.

**Phase 1: Specification and catalogue**

1.1. Revise this specification; commit; open the draft PR; wait for the greenlight.
1.2. Merge the four ephemeral catalogues; `go tool scenario update`; `scenario check`.

**Phase 2: Cross-service and families**

2.1. `TLS-003`'s probe in the launcher (D-6).
2.2. The cross-service files (D-2).
2.3. One file per family, filling `e2e` in the catalogue.
2.4. Graph, transport, lab, determinism.
2.5. Run: the end-to-end suite. Expect exit 0.

**Phase 3: Collections**

3.1. Scenario requests, service by service.
3.2. The VCX-nestjs collection copied, recorded, run; every failure resolved or reported.
3.3. Run: Newman. Expect both summaries green.

**Phase 4: Finish**

4.1. Snapshots refreshed if VCX-nestjs moved; parity.
4.2. The documentation index; every reproduction run.
4.3. Durable documents updated; the whole of §6 once more; the PR body with the evidence.
