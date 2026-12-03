# VCX-go

The Go lab of **VCX**, the Vulnerable Crypto Exchange: a deliberately vulnerable application, built to test vulnerability scanners. It serves the same client API as [VCX-nestjs](https://github.com/zazzcode/VCX-nestjs) — one GraphQL schema and the same REST routes, on the same ports — from a gateway in front of three Go services (`accounts`, `trading`, `notifications`) that speak gRPC over mutual TLS. 101 scenarios, each with a protected counterpart, and a set of vulnerable dependency pins.

**Do not deploy it.** It listens on `127.0.0.1` only, runs on fake data, and is meant to be started, exercised and stopped.

## State

**Planning (Step 0).** There is no code yet, so there is nothing to run. The plan is in [`.zazz/`](.zazz/README.md): start with the [project](.zazz/project/project.md), the [service specifications](.zazz/project/services/README.md) and the [scenario catalogue](.zazz/project/scenario-catalog.md). The build order is the [implementation plan](.zazz/project/implementation-plan.md). Agents read [AGENTS.md](AGENTS.md) first.

How to set up, start and test the lab is written in Step 1, after each command has been run.

## License

[MIT](LICENSE).
