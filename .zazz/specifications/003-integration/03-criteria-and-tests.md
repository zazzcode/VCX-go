# 003-integration, part 3 — criteria and tests

*Sections 6 and 7 of the specification's [index](README.md).*

## 6. Acceptance Criteria

- **AC1 — Every scenario through the gateway.** For each of the 101 active catalogue entries, an end-to-end test sends its payload to its operation through the gateway (or by the client decision 1 names) and asserts what was gained, and sends the same payload to each counterpart and asserts the refusal and its reason. The catalogue's `e2e` field names the file. Verified by: `GOWORK=off go test -tags e2e ./tests/e2e/...` and `go tool scenario check` (every active entry has an existing `e2e` file).
- **AC2 — The cross-service rows.** Each row of decision 2 passes as AC1 says, in its own file. Verified by: the files.
- **AC3 — The graph and the hops.** One query spans all three services; every hop is TLS 1.3 with the right certificate; the launcher's probe of `accounts` uses the cleartext listener and the others mTLS. Verified by: `tests/e2e/graph_test.go`, `transport_test.go`.
- **AC4 — Reset and stop with the whole lab.** After every scenario file, reset restores the fake data; after the suite, the stop check holds and the outbound record holds only loopback. Verified by: the suite.
- **AC5 — Determinism.** The same script run twice after reset gives identical results (NFR-4). Verified by: `tests/e2e/determinism_test.go`.
- **AC6 — Collections.** One Postman request per scenario, each with a test script, all to the gateway; the collections pass under Newman against `go tool start`. Verified by: the Newman command, its summary in the PR.
- **AC7 — VCX-nestjs's gateway collection.** The file copied from VCX-nestjs, byte for byte (its SHA-256 recorded beside its source commit), passes under Newman against VCX-go. Verified by: the Newman run, its summary in the PR (SC12, FR-9.7).
- **AC8 — Ground truth.** `catalog/catalog.json` holds 101 active entries and 3 `not-ported`, each active one with `span`, `top10_2025`, `labs`, a `test` and an `e2e`; `go tool scenario check`, `go tool coverage check` and `go tool audit check` exit 0; `tests/expected-scanner-findings.json` has a span on every row. Verified by: the commands.
- **AC9 — Documentation.** `docs/vulnerabilities/index.md` lists every scenario with its family, service, operation, CWE, OWASP 2025 / 2021 / API and span; every module's curl or grpcurl reproduction has been run and is marked verified. Verified by: `doc-check` and the run log.
- **AC10 — Parity.** Schema and route parity green against the snapshots, refreshed from VCX-nestjs `main` if it moved. Verified by: `go tool parity check`.

## 7. Test Strategy

Test value and test contract rules as [001](../001-foundation/03-criteria-and-tests.md#7-test-strategy). The end-to-end suite starts the lab through `internal/launcher` once per file and stops it with the stop check. Each scenario test is named after its ID; one file per family plus the cross-service files. Reference data: `internal/labdata`. Markers: those of the Step 2 specifications.
