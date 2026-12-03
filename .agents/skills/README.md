# Agent skills

| Skill | Use it for |
| --- | --- |
| [`spec-builder/`](spec-builder/SKILL.md) | Writing a deliverable specification, with its templates for a regular branch and for a stacked lane |
| [`spec-driven/`](spec-driven/SKILL.md) | The lifecycle after a specification is approved: who coordinates, the run log, how a change to the contract is recorded, and what must hold before a person signs off |
| [`pr-builder/`](pr-builder/SKILL.md) | A draft pull request's title and body, from the changes and the evidence that they were verified |
| [`pr-review/`](pr-review/SKILL.md) | Reviewing a pull request along two axes: documented standards, and the specification it was built from |
| [`doc-check/`](doc-check/SKILL.md) | The repository's own checks on documentation, before it is committed |
| [`handoff/`](handoff/SKILL.md) | Writing a handoff document under `.zazz/ephemeral/` when work moves to another session or agent |

**Provenance.** Copied on 2026-12-03 from VCX-nestjs's `.agents/skills/` (`main` at `fbf436a`), byte for byte except this file. There, `spec-builder` and `handoff` came from [zazzcode/zazz-skills](https://github.com/zazzcode/zazz-skills) at commit `b97bfc7165f5d45e35bd93176f8df2299e58cd33` (2026-08-01), and the other four on 2026-11-27 from the authors' staging copy of the same skills, ahead of their publication in `zazz-skills`. MIT licensed; the license is in [LICENSE](LICENSE).

They are vendored unchanged, with the one exception VCX-nestjs made: `spec-driven` has a section its source does not have, "Checkpoints: committed work is not lost work". **None needed a change for Go**: the six name no toolchain — they read `AGENTS.md` for the docs root, the operating model and the commands, and that file is where the Go toolchain is (`go test`, `GOWORK=off`, `go tool …`). `doc-check`'s list of example commands names `npm run lint:docs` among others; it is an example of the kind of command to look for, and this repository's own is the size check in `AGENTS.md`. None was skipped.

A change to how a skill works belongs upstream first; a rule that applies only to this repository belongs in [AGENTS.md](../../AGENTS.md).
