# PVO — repository guidance

This file was added because no AGENTS.md existed on the inspected GitHub main branch. It supplements, not replaces, any approved guidance maintained in the local/backend repository. Verify and reconcile authoritative project documents before implementing changes.

## Development boundaries
- Preserve approved business rules, domain invariants, requirements, architecture, UI decisions and OpenAPI v1.1 contracts. Do not infer missing specifications or redefine approved behavior.
- Follow existing milestone and approval workflow; inspect current repository and implementation status before work. UI drafts require review before implementation/merge; preserve Quiet Intelligence and responsive behavior. Verify with relevant tests and disclose blockers.
- Keep documentation-only work separate from application changes. Do not merge unverified work or implement deferred proposals without explicit approval.
- Current GitHub main was inspected as a frontend mockup, not verified local backend source. Do not infer backend progress from it.

## Adaptive Learning
Adaptive Learning (PVO v2) is proposed and deferred. V1 architecture readiness is a proposed review milestone, not authorization to implement telemetry, SRS, analytics, recommendation engines, schema changes or new endpoints.
- [Roadmap](docs/ROADMAP.md)
- [ALR-01 readiness](docs/architecture/adaptive-learning-readiness.md)
- [Future Adaptive Learning index](docs/future/adaptive-learning/README.md)

Preserve stable backlog IDs, document open decisions and obtain approval before modifying requirements, API or persistence. Passive exposure is not successful recall; no fictional personal analytics. The project must remain usable without future modules.
