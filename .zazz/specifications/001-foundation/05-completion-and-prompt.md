# 001-foundation, part 5 — completion and prompt

*Sections 9 to 12 of the specification's [index](README.md).*

## 9. Definition of Done

- AC1 to AC21 true, each with its command's exit code read and recorded in the run log.
- The PR body groups the diff by area (modules, shared libraries, protos, services, gateway, launcher, ground truth, CI, documentation), states the invariants of §2, links the companion PR on VCX-nestjs and lists every deviation of the change log.
- The versions, the generator pair and the engines' sizes and start times are in repository-layout §3 with the date.
- Nothing left running; no temporary directory left; the run log complete.

## 10. Open Questions

| Question | Blocks | Default until answered |
| --- | --- | --- |
| A1 — modules, `GOWORK=off`, `main` per service module | Step 2 of §8 | ADR-001 as written |
| A3 — the `tool` certificate's key written for a person | AC15, AC18 | Written to the run's temporary directory, removed at stop |
| A6 — parity against a snapshot | Step 11 | The snapshot |
| A7 — the companion PR on VCX-nestjs | Step 15 | Opened by the lead; VCX-go's schema is the superset until it merges |

Every other item of the [ambiguities note](../../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md) concerns a later step.

## 11. Run Log Protocol

Append to `.zazz/ephemeral/001-foundation-run-log.md` after each step of §8: what was done, every command with its exit code, every failure and its recovery, every deviation. Never rewritten, never committed. The documentation of step 18 is written from it.

## 12. Agent Implementation Prompt

> You are the lead agent for VCX-go Step 1, on branch `phase-1-foundation`. Read `AGENTS.md`, then this specification (`.zazz/specifications/001-foundation/`), then every document of its §1. Revise the specification against the merged Step 0 and the owner's answers in the ambiguities note, commit it as the first commit, open the draft PR, and wait for the greenlight. Then follow §8 in order, test first, committing and pushing at every green step. Run every Go command with `GOWORK=off` from the module it names. Add no scenario and no pin. Record every command and its exit code in the run log. Stop and ask when §5 says to. When §9 holds, mark the PR ready and report.
