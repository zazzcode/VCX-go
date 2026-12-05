# 002a-accounts, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

## Contents

- [4. Decisions](#4-decisions)
  - [D-1 — `AUTH-001`'s key pair](#d-1--auth-001s-key-pair)
  - [D-2 — `CRYPTO-003`'s secret](#d-2--crypto-003s-secret)
  - [D-3 — Session revocation](#d-3--session-revocation)
  - [D-4 — Seeded password hashes](#d-4--seeded-password-hashes)
  - [D-5 — `DESER-001`](#d-5--deser-001)
  - [D-6 — `SHARED-002`'s observation](#d-6--shared-002s-observation)
  - [D-7 — `TLS-003`'s cleartext listener](#d-7--tls-003s-cleartext-listener)
  - [D-8 — `ACCESS-005`'s `Me`](#d-8--access-005s-me)
  - [D-9 — Pins](#d-9--pins)
  - [D-10 — `SSRF-002`'s observer](#d-10--ssrf-002s-observer)
  - [D-11 — Documentation reproductions](#d-11--documentation-reproductions)
  - [D-12 — `AUTH-001`'s counterparts](#d-12--auth-001s-counterparts)
- [5. Agent Implementation Rules](#5-agent-implementation-rules)
  - [Team Integration](#team-integration)
  - [Command Working Directory](#command-working-directory)
  - [Commit And Push](#commit-and-push)
  - [Scope Verification](#scope-verification)
  - [Autonomy Boundaries](#autonomy-boundaries)
  - [Run Log](#run-log)
  - [Execution Tracking](#execution-tracking)
  - [Lead Agent / Contributor Agent Coordination](#lead-agent--contributor-agent-coordination)
  - [Independent QA / Verification Agents](#independent-qa--verification-agents)
  - [Halt Conditions](#halt-conditions)

## 4. Decisions

Each decision answers "why this over the obvious alternative?"

### D-1 — `AUTH-001`'s key pair

**Decision.** is made by the service at start (RSA 2048, fake, per run) and published by `PublicKey` (`GET /api/v1/auth/public-key`). Nothing persisted.

**Why.** A key made per run keeps runs apart and persists nothing; publishing the public key is the precondition the exploit needs. Rejected: a committed key pair, which would be a second, unplanned flaw.

### D-2 — `CRYPTO-003`'s secret

**Decision.** is a `const` in the legacy guard's source, used when `VCX_LEGACY_JWT_SECRET` is unset; the launcher never sets it. Counterparts verify with the run's `JWT_SECRET` through `rpcauth`.

**Why.** The flaw is the fallback, so the run must exercise it; setting the variable would hide it. Rejected: a secret read from a file, which is a different weakness.

### D-3 — Session revocation

**Decision.** The `Identity` interceptor asks this service's session store; a `sid` with no record is allowed (tokens minted by tests and the collection), a revoked one refused. The scoped claim: a revoked session's token no longer works.

**Why.** Tests and the collection mint tokens without creating sessions; refusing them would break every request. The claim stays scoped to revoked sessions, as in VCX-nestjs.

### D-4 — Seeded password hashes

**Decision.** are scrypt with a salt fixed per user from `labdata`, so every run seeds identical records; runtime hashes use a random salt. `CRYPTO-001`'s twin is SHA-1, unsalted.

**Why.** Identical seeds make every run and every reset reproducible (NFR-4). Rejected: random salts at seed time, which change the hashes on every run.

### D-5 — `DESER-001`

**Decision.** decodes an unsigned gob value from the `vcx_resume` cookie into the session type and believes its `Role`; the write-up says gob runs no code and what is gained is a forged identity (ambiguities note, C1).

**Why.** Go's gob runs no code, so the honest Go form of the flaw is a forged identity (ambiguities note, C1). Rejected: a hook that runs a command, which gob does not have.

### D-6 — `SHARED-002`'s observation

**Decision.** needs a fresh process: the test asks `labtest` for a service of its own, sets `{"admin": true}` as one user and reads it as another. `Lab.Reset` reseeds the store and leaves the package-level map as it is, which the write-up says.

**Why.** The polluted map is process state that every later test would see; a fresh process keeps the other tests honest. Rejected: resetting the map in `Lab.Reset`, which would make reset fix the flaw.

### D-7 — `TLS-003`'s cleartext listener

**Decision.** on `ACCOUNTS_PLAIN_PORT` (default `3201`) serves the same services as the TLS one with no credentials; `TLS-005`'s TLS listener accepts TLS 1.0. Both are opened here; the launcher's probe moves to the cleartext listener in Step 3, by the lead (B5).

**Why.** The scenario needs a listener with no credentials; serving the same services makes it the same API. The launcher is the lead's, so its probe moves in Step 3 (B5).

### D-8 — `ACCESS-005`'s `Me`

**Decision.** believes `x-user-id` from incoming metadata; it is reached from the edge only through the gateway's `restCall` (`GET /api/v1/me/summary`). The integration test sends the metadata directly with the `gateway` certificate.

**Why.** Without a route to it, `ACCESS-005` would exist only for a gRPC client; the Go-only route through `restCall` makes it reachable from the edge (A13).

### D-9 — Pins

**Decision.** (service specification §8): `github.com/golang-jwt/jwt/v4` for the legacy guard, `jwt/v5` below 5.2.2, `mongo-driver/v2` below 2.4.2, each installed with the first operation that imports it; confirmed with `GOWORK=off go list -m` (B7). `regexp2` at a current version.

**Why.** Each pin is a target for the dependency scanner; installing it with the first importer gives the reachability column a real `called` or `imported`. `go list -m` proves minimum version selection kept it (B7).

### D-10 — `SSRF-002`'s observer

**Decision.** is an HTTP stub the test starts on loopback; the guarded client's allowlist comes from `AVATAR_ALLOWED_ORIGINS`, and a test starts the service with the stub allowed to prove the counterpart fetches (VCX-nestjs's 002a change log, 8).

**Why.** A loopback stub proves the request without a network; starting the service with the stub allowed proves the counterpart can fetch at all, which VCX-nestjs learned it had to (its 002a change log, 8).

### D-11 — Documentation reproductions

**Decision.** use `go tool grpcurl` against the service with the run's `gateway` certificate written by the harness for the builder, and are recorded in the run log; the curl reproduction through the gateway is written now and run in Step 3.

**Why.** In Step 2 the gateway is built in parallel, so a curl reproduction cannot run yet; `grpcurl` with a harness certificate can. Step 3 runs the curl form.

### D-12 — `AUTH-001`'s counterparts

**Decision.** pin the method of the key each holds (ambiguities note, A16): `me` verifies HS256 with the run's secret through `rpcauth`; `sessionInfo` verifies with the published RSA key and `WithValidMethods([]string{"RS256"})`. Both refuse the forged token, each for its own reason, which the test names.

**Why.** The proposal's RS256 pin on `me` would refuse every real (HS256) session token (A16); pinning the method of the key held keeps both counterparts honest.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-2a-accounts`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). For this deliverable, from `accounts/` (the forms `AGENTS.md` lists after Step 1):

```bash
cd accounts
GOWORK=off go test ./...
GOWORK=off go test -tags integration -race ./test/...
GOWORK=off go vet ./...
gofmt -l .
# staticcheck, buf, audit: through the root module's tools, as AGENTS.md lists them
```

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit and push at every green checkpoint** — the specification's revision, the proto (pushed at once, for the gateway builder), the store and fake data, each safe operation group, **each scenario (one scenario, one commit)**, each documentation module. A checkpoint commit builds, its tests pass, and its message (Conventional Commits, the module as scope) says what changed and why. Nothing red is pushed. The draft PR is open from the first checkpoint.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- Public contracts / user-visible behavior: the RPCs of the service specification §4–§5, which the gateway builder builds against; the fake data of `internal/labdata`.
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/002a-accounts-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/002a-accounts-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent (the `accounts` builder, `.zcode/agents/service-builder.md`) working alone; the Step 2 coordinator owns shared files.

All implementation happens in the single active worktree named above. The Lead Agent is a designated Contributor Agent and coordinates execution against the current specification. If it delegates work, it remains responsible for file-conflict serialization, integration, evidence quality, run-log updates, and PR-ready output. Contributor Agents may perform only the delegated phases or tasks below and must return concise evidence and changed-file summaries to the Lead Agent before integration.

Order work so overlapping file ownership is serialized. When two tasks may touch the same file, the Lead Agent sequences them and reconciles the diff before continuing.

| Phase / task | Responsible agent | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| All phases | Lead Agent (the builder) | §3 | AC1–ACn, each exit code |
| Shared files, catalogue merge | Step 2 coordinator (the lead) | everything shared | merged catalogue; answers to halts |
| Review | Verifier Agents | read only | PASS/FAIL per AC and per axis |

### Independent QA / Verification Agents

Use two fresh-context `service-reviewer` agents ([`.zcode/agents/service-reviewer.md`](../../../.zcode/agents/service-reviewer.md)), one per axis of the `pr-review` skill: **Standards** (AGENTS.md and the §1.d conventions) and **Spec** (this specification and the service specification). Each reads only the specification, the run log, the evidence and the focused code scope; neither modifies code; each returns PASS/FAIL findings with the file and line behind each. A fresh verifier sub-agent also runs §12's per-AC check.

### Halt Conditions

The Lead Agent or assigned Contributor Agent must stop and surface to the Deliverable Owner if any of these occur:

1. Any Open Question in §10 is unresolved before code change.
2. Same automated test fails 3 iterations in a row.
3. `gofmt`, `go vet` or `staticcheck` fails for a reason not addressable by the obvious fix in 2 iterations.
4. Scope verification shows a file outside §3.
5. Implementation surfaces a need to modify outside the strict scope.
6. A convention of §1.d conflicts with this specification.
7. Reference data or a required local engine is unavailable (an engine download fails its digest, VCX-nestjs cannot be read).
8. A needed deviation changes scope, public contract, ACs, approved review topology, or an invariant.
9. A shared file blocks a scenario (ask the lead; do not edit it).
10. A row cannot be built where the port map places it.
11. A count of the service specification §8 cannot hold.
