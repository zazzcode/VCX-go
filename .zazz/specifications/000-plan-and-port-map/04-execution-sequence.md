# 000-plan-and-port-map, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

No code, so no failing test. The first check that must pass before the port map starts is AC2 — the rows as the proposal wrote them:

```text
python3 <AC2 script>  →  gateway 26 / accounts 31 / trading 27 / notifications 17, not verbatim: none
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations.

**Phase 1: The plan (done)**

1.1. Project, requirements, implementation plan, ambiguities note.
1.2. Architecture and ADR-001 to ADR-014.
1.3. The four service specifications and the catalogue.
1.4. The specifications README and the deliverable specifications 001 to 005.
1.5. `AGENTS.md`, skills, agent definitions.
1.6. Run: the AC2 and link scripts. Expect no differences, no broken link.

**Phase 2: The port map**

2.1. For the gateway, then accounts, trading, notifications: list each operation's RPC and handler, assign files by feature, place each row's sink and counterparts.
2.2. Check every 2025 category, CWE-209 first; write changes into the specifications and the catalogue.
2.3. Recount; update the **Counts** lines and the catalogue totals.
2.4. Run: the AC2, AC3, size and link scripts. Expect clean output; paste it into the PR body.

### Skeleton: `.zazz/project/port-map/trading.md`

```markdown
| ID | Sink: file · function | Counterparts: file · function | Span | 2025 | Note |
| --- | --- | --- | --- | --- | --- |
| SQL-001 | `trading/internal/api/order_lookup.go` · `(*Server).OrderLookup` | `trading/internal/api/orders.go` · `(*Server).GetOrder`, `(*Server).OrderByReference` | fn ✓ | A05 ✓ | |

A twin's code is in files of its own ([D-3](02-decisions-and-rules.md#4-decisions)): the sink above is not in the file of its counterparts.

## For the owner

(rows that cannot be placed without moving them, with the reason)
```
