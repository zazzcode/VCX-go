# 003-integration, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

## 8. Execution Sequence

Commit and push at every green step.

| # | Step | Done when |
| --- | --- | --- |
| 1 | This specification revised against the merged services; the draft PR | The owner's greenlight |
| 2 | The four ephemeral catalogues merged into `catalog/catalog.json`; `go tool scenario update`; `scenario check` | AC8, except `e2e` |
| 3 | `TLS-003`'s probe in the launcher (B5) | AC3, its part |
| 4 | The cross-service files of decision 2 | AC2 |
| 5 | One end-to-end file per family, family by family, filling `e2e` in the catalogue | AC1 |
| 6 | Graph, transport, lab, determinism | AC3, AC4, AC5 |
| 7 | Postman scenario requests, service by service | AC6 |
| 8 | VCX-nestjs's gateway collection copied, recorded, run; every failure resolved or reported | AC7 |
| 9 | Snapshots refreshed if VCX-nestjs moved; parity | AC10 |
| 10 | Documentation: the index; every reproduction run | AC9 |
| 11 | Durable documents updated; the whole of §6 run once more; PR body with the evidence | §9 |
