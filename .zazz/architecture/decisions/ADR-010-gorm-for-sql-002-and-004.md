# ADR-010 — GORM in `trading`, for `SQL-002` and `SQL-004`

**Status:** Accepted as the default of Q13, 2026-12-03
**Date:** 2026-12-03

## Context

The `SQL` family of the first lab is seven beliefs about why a query is safe. Two of them are about an ORM's query builder: "the query builder parameterizes" (`SQL-002`) and "a column name cannot be a parameter, so any name will do" (`SQL-004`). Go's `database/sql` has no query builder; without an ORM the two rows lose the belief that defined them.

## Decision

`trading` uses **GORM** (`gorm.io/gorm` with `gorm.io/driver/mysql`) for `SQL-002`, `SQL-004` and their counterparts, beside `database/sql` with `go-sql-driver/mysql` for the other five rows and the rest of the service.

| Row | Sink | Counterpart |
| --- | --- | --- |
| `SQL-002` | `db.Where(fmt.Sprintf("symbol = '%s' AND side = '%s'", …))`: GORM passes a string it is given as SQL | `trades`: `Where("symbol = ?", s)`; `tradesNamed`: `sql.Named` |
| `SQL-004` | `db.Order(sortBy + " " + sortDir)` | `trades(orderBy)`: an enum mapped to a `clause.OrderByColumn` |

## Options considered

| Option | Why not |
| --- | --- |
| `database/sql` alone (Q13's alternative) | One dependency fewer; the two rows become "`Sprintf` formats" again, which `SQL-001` already is |
| `sqlx` or `squirrel` | Less used than GORM; GORM is what a Go team reaching for an ORM picks |
| GORM everywhere in `trading` | The `Prepare`, `Sprintf` and `IN (…)` rows are about `database/sql` itself |

## Consequences

- `trading` holds two access layers over one MySQL; both open their pools from the same configuration.
- GORM's own version is a candidate for the dependency snapshot like any module.
- The write-ups of `SQL-002` and `SQL-004` name the belief as the first lab's do.
