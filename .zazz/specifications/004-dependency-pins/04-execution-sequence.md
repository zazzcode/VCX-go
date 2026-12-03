# 004-dependency-pins, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

The first check that must fail, then pass, when the first pin is added:

```text
go tool audit check   # fails: the snapshot lacks the new advisory
go tool audit update && go tool audit check   # passes, with a reachability value on the row
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations.

**Phase 1: Revision**

1.1. The lead revises this specification: the generator pair, the three placements, the versions.

**Phase 2: Install**

2.1. Each builder installs its pins with the first operation that imports them; confirms selection; `audit update` in the same commit.

**Phase 3: Shared minimums**

3.1. The lead lowers `internal/rpcauth`'s minimums (A10); confirms no shared module raises a pin.

**Phase 4: Summary**

4.1. In Step 3: `audit check` and `coverage check` over the merged lab; the summary in the Step 3 PR.
