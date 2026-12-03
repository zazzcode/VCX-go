# 003-integration, part 5 — completion and prompt

*Sections 9 to 12 of the specification's [index](README.md).*

## 9. Definition of Done

AC1 to AC10 true, each command's exit code read and recorded; the PR body lists every scenario that needed a decision, every VCX-nestjs collection request that failed and how it was resolved, and the counts; the durable documents updated; nothing left running.

## 10. Open Questions

| Question | Default |
| --- | --- |
| A request of VCX-nestjs's collection that VCX-go cannot answer identically without changing a scenario | Reported to the owner, recorded in the change log; the collection is not edited |
| A6 — snapshots or a running VCX-nestjs | Snapshots, refreshed here |

## 11. Run Log Protocol

Append to `.zazz/ephemeral/003-integration-run-log.md` after each step: what was done, every command and its exit code, every failure and recovery. Never rewritten, never committed.

## 12. Agent Implementation Prompt

> You are the lead of VCX-go Step 3, on branch `phase-3-integration`. Read `AGENTS.md`, this specification and its §1, and the change logs of the four Step 2 specifications. Revise this specification against what was merged, commit it first, open the draft PR and wait for the greenlight. Follow §8, committing and pushing at every green step. Change no scenario; copy VCX-nestjs's collection unchanged. Stop and report when a counterpart is not inert or a scenario is not exploitable through the gateway. When §9 holds, mark the PR ready.
