# 003-integration, part 3 — criteria and tests

*Sections 6 and 7 of the specification's [index](README.md).*

## 6. Acceptance Criteria

- **AC1** — **Every scenario through the gateway.** For each of the 101 active entries, an end-to-end test sends its payload to its operation through the gateway (or by the client D-1 names), asserts what was gained, sends the same payload to each counterpart and asserts the refusal and its reason; the entry's `e2e` names the file. Verified by: `GOWORK=off go test -tags e2e ./tests/e2e/...`; `go tool scenario check`.
- **AC2** — **The cross-service rows.** Each row of D-2 passes as AC1 says, in its own file. Verified by: the files.
- **AC3** — **The graph and the hops.** One query spans all three services; every hop is TLS 1.3 with the right certificate; the launcher's probe of `accounts` uses the cleartext listener. Verified by: `tests/e2e/{graph,transport}_test.go`.
- **AC4** — **Reset and stop with the whole lab.** After every file, reset restores the fake data; after the suite, the stop check holds and the outbound record holds only loopback. Verified by: the suite.
- **AC5** — **Determinism.** The same script twice after reset gives identical results (NFR-4). Verified by: `tests/e2e/determinism_test.go`.
- **AC6** — **Collections.** One request per scenario, each with a test script, all to the gateway; they pass under Newman against `go tool start`. Verified by: the Newman summary in the PR.
- **AC7** — **VCX-nestjs's gateway collection.** The copied file, SHA-256 recorded with its source commit, passes under Newman against VCX-go. Verified by: the Newman summary in the PR (SC12, FR-9.7).
- **AC8** — **Ground truth.** 101 active entries and 3 `not-ported`, each active one with `span`, `top10_2025`, `labs`, `test`, `e2e`; `scenario check`, `coverage check` and `audit check` exit 0; every row of `expected-scanner-findings.json` has a span. Verified by: the commands.
- **AC9** — **Documentation.** `docs/vulnerabilities/index.md` lists every scenario with family, service, operation, CWE, OWASP 2025 / 2021 / API and span; every module's curl or grpcurl reproduction has run and is marked verified. Verified by: `doc-check`; the run log.
- **AC10** — **Parity and scope.** Schema and route parity green against the snapshots (refreshed if VCX-nestjs moved); `git diff main --stat` lists only §3. Verified by: the commands.

---

## 7. Test Strategy

Test value rule: every automated test below must prove an AC, invariant, public contract, realistic edge case, regression, or named risk. Prefer compact matrices that cover multiple realistic edge cases at the same behavior boundary. Do not add duplicate, mock-only, unrealistic permutation, or coverage-padding tests. If nearby coverage already proves an AC or edge case, cite it here instead of adding a new test.

Test contract rule: this section defines the required test intent, reference data, realistic edge cases, and verification layer before implementation starts. Implementers may adapt local mechanics, but they must not weaken or rewrite this coverage to make the implementation pass. Material changes require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

Reference data sources:

- `internal/labdata`.
- The Step 2 specifications' §6.1 — the payloads.
- VCX-nestjs `main` — the collection and, if refreshed, the snapshots.

Automated tests:

- `tests/e2e/<family>_test.go` — AC1, one test per ID.
- `tests/e2e/cross_<row>_test.go` — AC2.
- `tests/e2e/{graph,transport,lab,determinism}_test.go` — AC3–AC5.
- Newman runs — AC6, AC7.

Existing coverage intentionally reused:

- Each service's scenario tests — prove the service alone; the end-to-end tests do not repeat their unit-level assertions.

Manual verification:

- Every documentation module's reproduction, run against `go tool start`.
