# What the proposal left open — 2026-12-03

Written in Step 0, while turning the owner's proposal of 2026-12-03 into this plan. Each item says where the proposal is ambiguous or silent, the default the plan follows, and whether the default waits on the owner. **Owner** marks a call only the owner can make; **Step** marks one a step settles by running something. The plan follows every default until it is overruled.

## Contents

- [A. Waiting on the owner](#a-waiting-on-the-owner)
- [B. Settled by a step](#b-settled-by-a-step)
- [C. Wording in the proposal this plan does not follow](#c-wording-in-the-proposal-this-plan-does-not-follow)

## A. Waiting on the owner

| # | Where | The question | Default in this plan |
| --- | --- | --- | --- |
| A1 | §4 "a library can be at two versions in two services"; §8 `cmd/` at the root; §4 "a Go workspace" | **A Go workspace computes one build list for all its modules**, so a pin in one service is raised to its siblings' version; a root `cmd/` holding the four `main` packages does the same through the root `go.mod`. The pins of section 6 would not be what runs, and the reachability column would be wrong | [ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md): each service builds, tests and is scanned from its own module with `GOWORK=off`; shared modules are reached by `replace`; each service's `main` lives in its own module (`<service>/cmd/<service>/`); no `go.work` is committed; the root module holds `tools/` and the `tool` directives and requires no service. Shared modules require the *oldest* version any service pins, so they never raise a pin |
| A2 | §8 "each service is its own module: go.mod, proto/"; §9 "a builder owns `proto/<service>/`; `proto/common/` is the lead's" | Two places for the protos | `proto/` at the root is **one module** holding `common/v1/` and `<service>/v1/` with their generated code. The gateway requires `proto/` and no service module, so it never inherits a service's pins |
| A3 | §7 "the launcher writes [the run's authority] … and the keys never leave memory"; §5.8 mutual TLS on every listener | A person's `grpcurl` or Postman needs a **client certificate and its key** to call a service that asks for one. With the keys in memory only, a person can call nothing but `TLS-003`'s cleartext listener | The launcher writes the authority's certificate **and one client certificate and key named `tool`**, fake and made for the run, to its temporary directory, and removes them at stop. `TLS-004`'s documented exploit is that `tool` certificate taken by `trading` for the gateway's. The overruling alternative: keys in memory only, `TLS-004` shown by the harness alone, and no person's gRPC client |
| A4 | §5.4 `GQL-007` "on `accounts` and on `notifications`" | One ID, two sinks in two services; a catalogue entry has one `service` | Catalogued in `accounts`, whose row it is. The unguarded gateway-only RPCs of `notifications` are the same flaw at a second site: named in the entry's `flow`, documented on the same page, and covered by the same end-to-end test. Counted once |
| A5 | §5.3 `ERR-002` "A01 (A10) / A01" | The schema's `owasp.top10_2025` holds one value | `A01`, the category of what is gained (an action an administrator should have refused); the write-up names A10 as the category of the mistake. The alternative is `A10` |
| A6 | §9 "Schema parity … the schema VCX-go serves equals the one VCX-nestjs serves … It fails the build when either lab changes the API alone" | Comparing against a *running* VCX-nestjs puts Node, MongoDB and MySQL of the other repository in this CI, and the two labs share ports (Q4) | A committed snapshot of VCX-nestjs's introspection result and route list, `gql/vcx-nestjs.introspection.json` and `gql/vcx-nestjs.routes.json`, made by a tool from a VCX-nestjs started on other ports, with the source commit recorded in the file. Parity fails on any VCX-go drift; a VCX-nestjs change is caught when the snapshot is refreshed, which Steps 3 and 5 do from VCX-nestjs `main` |
| A7 | §3 and §7 "the first lab's schema [gains the five fields] in the same change"; Q11 "the first lab's catalogue gains the 2025 value in the same change" | A change in another repository; the proposal names no step and no owner for it | Step 1's lead opens a companion pull request on VCX-nestjs that adds the five fields to its schema and `top10_2025` to its 77 entries; VCX-go's schema is a copy of the merged one. Until it merges, VCX-go's schema is the superset |
| A8 | §5.3 `CONFIG-004` "`import _ "net/http/pprof"` on the mux the public scope uses" | `/debug/pprof/` is a route VCX-nestjs does not have, and route parity fails on it; §5.11's Go-only list does not name it | `/debug/pprof/` and its sub-routes are added to the Go-only route list as part of `CONFIG-004` |
| A9 | §6 "the six candidates"; the table has seven rows | `expr-lang/expr` is the seventh, "to confirm" | Six counted; `expr-lang/expr` added if Step 4's `govulncheck` names an advisory for the chosen version (open item O1 of the project plan) |
| A10 | §6 `jwt/v5` "in `accounts`, with the current version in the other three" | The gateway, `trading` and `notifications` verify tokens through `internal/rpcauth`, a shared module | `internal/rpcauth` requires the old `jwt/v5` version (a minimum); `accounts` keeps it; the other three require the current one in their own `go.mod`. The same rule for every pin with a control (ADR-001) |
| A11 | §5.11 "the names here are working names. The specification gives each a neutral one" | Whether `withdrawFast`, `placeLotOrder`, `setWebhookSecret`, `rotateWebhookSecret`, `fetchAlertFeed`, `/me/summary`, `/admin/sessions/:userId`, `/reports/bundle` must change | They describe features, not flaws, so the service specifications keep them. Two twins had no name: `POST /api/v1/reports/bundle/checked` (kept from the proposal) and `POST /api/v1/alerts/import/gzip` for `RES-005`'s twin |
| A12 | Q4, the same ports | The two labs cannot run at once, and parity (A6) and Step 3's collection run need VCX-nestjs's artefacts, not its process | Kept: the same ports. Every tool that needs VCX-nestjs running starts it on other ports through its own variables |

## B. Settled by a step

| # | Where | The question | Who settles it, and how |
| --- | --- | --- | --- |
| B1 | §5.1, the proposal's own open item | CWE-209 under A02 or A10 of OWASP 2025 (`GQL-004`, `INFO-002`, `GRPC-004`) | Step 0's port map, against OWASP's published CWE list for 2025. Until then A02, as the tables have it |
| B2 | §5.1 "Step 0 checks each row against the CWE lists OWASP publishes" | Every carried row's 2025 value is mechanical (the proposal's mapping); a row may sit elsewhere in 2025 | Step 0's port map; a change is recorded in the catalogue and in the row's service specification |
| B3 | §6, the proposal's own open item | The `expr-lang/expr` advisory number | Step 4, with `govulncheck` on the chosen version |
| B4 | §5.13 "Step 0 counts the safe operations again" | The ratio | Step 0's port map counts; each service specification's **Counts** line is provisional until then |
| B5 | §5.8 `TLS-003` "a cleartext listener … for the launcher's health check" | The launcher is the lead's and Step 1 adds no scenario | Step 1's launcher probes every service over mTLS. Step 2a opens the cleartext listener, serving the same services as the TLS one. Step 3 points the launcher's probe of `accounts` at it, by the lead |
| B6 | §10 "the pin that needs the newest generator is not taken" | Which grpc-go version `protoc-gen-go-grpc` asks for, and which old grpc-go a pin can be | Step 1 records the generator pair; Step 4 picks the grpc-go pin that the generated code compiles with |
| B7 | §6 and minimum version selection | A pin is the version selected, not the one written: grpc-go needs a recent `golang.org/x/net`, so `x/net` below 0.33 may not hold in a service that also runs a recent grpc-go | Step 4 confirms every pin with `GOWORK=off go list -m <module>` in its service; one that does not hold moves service or is dropped, with the owner |
| B8 | §5.6 `GRPC-008`, `SHARED-003` | The harness must restart a service its own test ended | `internal/labtest` restarts a service that exited during a test that declared it expects the stop (Step 1 builds the hook; Step 2c uses it) |

## C. Wording in the proposal this plan does not follow

| # | Where | Wording | Why, and what the plan says instead |
| --- | --- | --- | --- |
| C1 | §10, risk "The substitutes are approximations" | "`DESER-001` runs a hook where the NestJS lab runs a shell" | §5.4 and §5.10 say gob runs no code and what is gained is a forged identity. The plan follows §5.4: `DESER-001` gains an administrator's role from an unsigned cookie, and its write-up says it is not the same weakness as the first lab's |
| C2 | §8, the tree | `cmd/` at the root | A1 |
| C3 | §8, the tree | "each service is its own module: go.mod, proto/" | A2 |
| C4 | §2 and §3, `AGENTS.md` "the ten invariants" | VCX-nestjs's invariants refer to `pnpm` and `tests/expected-audit.json` | Kept in substance, worded for Go, with the four rules of §8 added ([AGENTS.md](../../../AGENTS.md)) |
