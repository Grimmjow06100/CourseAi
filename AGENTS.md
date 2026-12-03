# Course AI contributor instructions

Course AI generates IT courses through an asynchronous pipeline. `backend/`
contains the Go API and worker. `frontend/` contains the React client.
PostgreSQL stores application data and durable generation jobs.

## Start here

- Follow the [context bootstrap](docs/context-bootstrap.md) and use
  `./scripts/context-report.ps1` to inspect the current checkout. Review the
  working diff before editing.
- Read [backend/AGENTS.md](backend/AGENTS.md) or
  [frontend/AGENTS.md](frontend/AGENTS.md) before working in that component,
  even when starting the session at the repository root.
- For deployment, identity, database migration or cloud work, use the
  [cloud baseline](docs/cloud-native-baseline.md). Confirm proposed decisions
  and the state of the target environment before acting.

## Shared engineering rules

- Keep business rules, orchestration, I/O and presentation in their owning
  layers. Choose the smallest maintainable design. Make dependencies explicit
  at construction and keep pure transformations separate from side effects.
- Preserve authorization, idempotency, cancellation, transaction guarantees
  and accessibility. Test observable behavior and invariants.
- Use OpenAPI as the HTTP contract and regenerate SQL and frontend types from
  their sources. Keep server lifecycle rules on the server.
- Run checks for the changed surface and report what was actually verified.
  Update the owning architecture documentation when responsibilities,
  dependencies, runtime topology or contracts change. Keep dated audits as
  historical records.

## Collaboration and change history

Use the [collaboration guide](.codex/agents/README.md) when delegating. The primary
agent assigns file ownership, coordinates contract handoffs and verifies the
integrated diff. Each subagent supplies its timestamped changes and decisions
for attribution.

Append each coherent AI change or project decision to the
[AI change log](docs/ai-change-log.md), including partial work before handoff.
Record the time with timezone, author, reason, decisions, file paths,
verification and remaining limits. Record later corrections as new entries.
