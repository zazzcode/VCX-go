# Project

What the lab is for and what will be built. These documents are for the people building and maintaining the lab.

| Document | Holds |
| --- | --- |
| [project.md](project.md) | Product orientation: purpose, users, capabilities, operating assumptions, boundaries, glossary |
| [project-plan.md](project-plan.md) | Objective, goals, success criteria, constraints, the build order, risks, open questions |
| [requirements.md](requirements.md) | Numbered functional and non-functional requirements, traced to steps |
| [scenario-catalog.md](scenario-catalog.md) | The index of every designed scenario: its ID, its service, its operation, its CWE, both OWASP editions, its span; the three retired IDs; the pins |
| [services/](services/README.md) | One specification per service: its data, its API and the RPC behind each operation, every designed weakness with its protected counterparts, its tests |
| [implementation-plan.md](implementation-plan.md) | The build order: the port map, the foundation, the services in parallel, integration, the pins, release |
| [notes/](notes/README.md) | Dated working notes: decisions and their reasons, what the proposal left open |

## State

Updated 2026-12-03.

- **Step 0 (this change, branch `phase-0-plan-and-port-map`):** the plan, the architecture, the decision records, a specification for each service with its scenarios from the owner's proposal, a draft deliverable specification for every step, `AGENTS.md`, the skills. No Go code exists yet, so nothing in this repository can be run.
- **Still to do in Step 0, on the same branch:** the port map — each of the 101 rows of the [catalogue](scenario-catalog.md) given its file and its function, the safe operations counted again, and the OWASP 2025 values checked against the lists OWASP publishes. Its contract is [000-plan-and-port-map/README.md](../specifications/000-plan-and-port-map/README.md).
- **Next:** Step 1, the foundation, in a new session. Its contract is [001-foundation](../specifications/001-foundation/README.md).
