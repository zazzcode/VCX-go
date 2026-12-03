# 005-release, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

No new code; the first record is SC1 from the cold clone:

```text
SC1: clone, build, start, stop on a cold cache → exit 0; nothing left behind (listing before and after)
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations.

**Phase 1: Revision**

1.1. Revise this specification; commit; open the draft PR; wait for the greenlight.

**Phase 2: Verification**

2.1. The cold clone (D-1); SC1 to SC13 in order, each recorded.
2.2. The warm run for NFR-7; D-7's scratch run.

**Phase 3: Documentation**

3.1. Documentation from the record; durable documents.

**Phase 4: Review**

4.1. The two verifiers; ready for the owner; the tag proposed.
