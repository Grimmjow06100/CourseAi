# Course AI contributor instructions

Course AI generates IT courses through an asynchronous pipeline.
`backend/api/` owns the Spring Boot REST API, business state, and Flyway migrations.
`backend/workers/` computes and returns generation results over SQS.
`frontend/` contains the React client.

## Start here

- Follow the [context bootstrap](docs/context-bootstrap.md) and use
  `./scripts/context-report.ps1` to inspect the current checkout. Review the
  working diff before editing.
- Read the applicable component instructions for [the backend](backend/AGENTS.md)
  or [the frontend](frontend/AGENTS.md).
- For infrastructure and deployment, start with the
  [current backend guide](backend/README.md) and use the
  [cloud baseline](docs/cloud-native-baseline.md) as historical context.
  Confirm decisions and target environment state before acting.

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
