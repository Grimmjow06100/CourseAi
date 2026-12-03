# Backend architecture

This document is the entry point for developers discovering the Course AI backend. It explains package ownership, dependency rules, runtime flows and where new code belongs.

## Dependency rule

Dependencies point toward stable application concepts:

```text
cmd/api (HTTP) / cmd/worker (background jobs)
  |-- infrastructure/http ----> contract <---- service
  |-- infrastructure/jobs ----> contract         |
  |-- infrastructure/openai --> contract         v
  |-- infrastructure/postgres -> contract ----> domain
  `-- infrastructure/prompts --> contract
```

`domain` imports neither services nor infrastructure. `contract` exposes ports using domain types. `service` implements use cases against those ports. Infrastructure packages implement the ports for specific technologies. `cmd/api` composes HTTP, authentication and persistence. `cmd/worker` composes the worker pool, OpenAI, prompts and persistence. Each executable owns its configuration and lifecycle. The operational `cmd/reconcile-generations` entry point only wires database/clock adapters to the same reconciliation service; it does not implement business transitions.

## Package map

| Package | Responsibility | Must not contain |
| --- | --- | --- |
| `internal/domain` | Entities, invariants, lifecycle transitions, pedagogical policies | SQL, HTTP, OpenAI DTOs, environment access |
| `internal/contract` | Repository ports, use-case interfaces, pagination, principals, application errors | Concrete adapters or business workflows |
| `internal/service` | Use cases, authorization, generation orchestration, transaction boundaries | Gin, pgx/sqlc rows, OpenAI SDK types |
| `internal/infrastructure/http` | Router, middleware, request/response DTOs, OpenAPI | Persistence and AI orchestration |
| `internal/infrastructure/postgres` | Repository implementations, sqlc mapping, unit of work | HTTP and generation workflow decisions |
| `internal/infrastructure/openai` | Prompt payloads, strict schemas, provider error mapping | Database operations and HTTP DTOs |
| `internal/infrastructure/jobs` | Worker concurrency, claims, leases, heartbeat, retry and maintenance | Course-generation business decisions |
| `internal/infrastructure/prompts` | Loading `.prompt.md` files | Prompt interpretation |
| `internal/db/sqlc` | Generated typed SQL methods | Manual changes |
| `internal/shared` | Small technology-neutral helpers reused by several packages | Domain policies or adapter-specific helpers |
| `internal/config` | Typed environment configuration for API, worker and database profiles | Business rules, service construction or direct vendor clients |
| `cmd/api` | HTTP configuration, Clerk, request/query services, HTTP lifecycle | AI adapters, worker execution, business rules |
| `cmd/worker` | Worker configuration, AI adapters, queue execution, private health server | Clerk, public API routes, business rules |

## HTTP request flow

```text
Gin router
  -> Clerk middleware validates the bearer token
  -> handler validates path/query/body DTOs
  -> service authorizes ownership and executes a use case
  -> UnitOfWork opens a transaction
  -> repository calls generated sqlc methods
  -> handler maps domain output to a public DTO
  -> error middleware logs the full trace and returns a sanitized response
```

Handlers do not load repositories directly. Repositories do not decide whether a Clerk user may access a resource. Ownership checks and transaction scope stay in application services.

The generation handler receives command, query and tracking ports explicitly. A query implementation is never cast at runtime to discover a tracking capability. The composition root wires all three ports to the existing service implementation.

## Generation service organization

The existing service and its ports remain the application boundary. Its methods are grouped by responsibility rather than wrapped in additional forwarding services:

| Files | Responsibility |
| --- | --- |
| `course_generator_service.go` | Construction, shared configuration and dependency checks |
| `generation_commands.go`, `generation_retry.go`, `generation_operation_retry.go` | Public commands, admission to workflows and explicit retries |
| `generation_queries.go`, `generation_job_queries.go`, `generation_history.go`, `generation_tracking.go` | Authorized reads and public projections |
| `course_generator_jobs.go`, `generation_job_executor.go` | Pipeline stage execution and dispatch |
| `generation_context.go` | Loading the context required by a generation stage |
| `generation_persistence.go`, `generation_transaction.go` | Transactional writes and claim fencing |
| `generation_scheduling.go`, `generation_admission.go` | Job creation, deterministic keys, capacity and quota checks |
| `generation_course_state.go`, `generation_completion.go` | Course phase coordination, finalization and failure reconciliation |
| `requirements_helpers.go`, `generation_normalization.go` | Requirements command normalization, brief comparison and validation of generated structures |

`NewGenerationRequestService` constructs the API command/query service without an AI dependency. `NewCourseGeneratorService` supplies AI for worker execution; execution methods and the executor constructor reject a request-only instance. Both reuse the same application policies and repository contracts.

State transitions still belong to domain entities. AI calls stay outside transactions; extracted methods preserve their existing transaction boundaries. Structure retry has a single production path, exercised through `EnqueueStructureRetry`. Initial-command idempotency compares the same normalized prompt that the domain persists, after enforcing the original input length limit.

## Durable generation flow

`POST /api/generations` does not execute OpenAI synchronously. It persists a generation request and an analysis job in one transaction, then returns `202 Accepted`.

```text
analysis
  |-- out of scope -> completed request without course
  |-- missing context -> bounded questionnaire round
  |                       -> answers
  |                       -> next immutable analysis turn
  |-- complete draft -> explicit user confirmation
  `-- confirmed brief -> architecture
                            -> one lesson_plan job per module
                            -> lesson_content jobs
                            -> finalize_course
```

### Requirements collection model

Requirements collection uses three distinct domain responsibilities:

- `GenerationAnalysis` is an immutable record for one AI analysis turn. It stores the decision, proposed field deltas, fields requiring clarification and the raw validated output, but it does not own the mutable brief or questionnaire history.
- `RequirementsSession` is the single mutable owner of the draft brief, questionnaire rounds, answers, limits, assumptions, conflicts and collection status. Every analysis is fenced by the session version, and every persisted questionnaire round references the analysis that requested it.
- `GenerationRequest` is the aggregate root for the durable pipeline lifecycle. Once the session is ready, explicit user confirmation creates an immutable `ConfirmedBrief` snapshot; architecture generation consumes only that snapshot.

The AI contract returns a provider-neutral analysis draft. The application service assigns IDs, versions and timestamps before applying the domain transition. `GenerationRequestRepository` persists the aggregate root together with its current requirements session and append-only analyses; these children do not expose independent repository ports. This keeps aggregate invariants and transaction ownership in one place while retaining the complete analysis history.

Collection quotas and the overall collection deadline are optional. New requests default to `UnlimitedCollection=true`, configured by the API with `REQUIREMENTS_LIMITS_ENABLED=false`. In this mode there is no cap on forms, questions per form, total/required/optional questions, analysis turns or elapsed collection time. The API snapshots the policy in the session; workers use that snapshot. Existing JSON policies without the new flag remain bounded. No migration or automatic reopening of older failed requests is performed.

Setting `REQUIREMENTS_LIMITS_ENABLED=true` re-enables configurable limits (defaults: three forms, four questions per form, ten total/eight required/two optional questions, four analysis turns, thirty minutes). Genuine exhaustion stops collection. An unlimited session sends `remainingQuestionnaireBudget: null` to the model and omits the question-array size cap from its output schema. Structural validation, question/answer lengths, option/dependency constraints, explicit confirmation, admission controls and worker retries/timeouts remain independent of collection quotas.

Every newly generated question targets exactly one field. The domain rejects free-text proposals for closed choices, durations, booleans and other deterministically typed fields; the schema also restricts `targetFields` to one item. Prompts prohibit compound questions and give atomic examples. These checks apply at proposal/round registration, preserving readability and answerability of historical questionnaires. Semantic phrasing is guided by the prompt: a single declared field alone cannot prove that a natural-language sentence contains only one intention.

An oversized proposed questionnaire is distinct from an already exhausted session: it returns `ErrInvalidQuestionnaire` without consuming the remaining budget or changing saved answers, and follows bounded worker retries. The domain exposes the remaining total, required and optional question budgets to the analysis prompt; the structured response schema also caps the next question array. Only genuinely depleted budgets, form/analysis limits or deadlines stop collection. The frontend uses the persisted collection stop reason before any generic technical failure message.

API and worker communicate exclusively through the existing durable PostgreSQL queue and persisted projections. No HTTP call from API to worker and no new broker is required. API readiness checks PostgreSQL, independently of worker availability. Worker readiness checks its process context and PostgreSQL; queue metrics and heartbeats are needed to detect stalled processing. Stopping or redeploying the API does not cancel a separate worker. See [deployment and rollout](api-worker-deployment.md).

The worker pool claims jobs atomically in PostgreSQL. A claim contains a worker ID, an attempt number and a lease deadline. The heartbeat renews the lease during long OpenAI calls. Completion, retry or terminal failure uses the claim as a fencing token so an obsolete worker cannot overwrite a newer attempt.

Application job behavior belongs to `service.GenerationJobExecutor` and `CourseGeneratorService`. Generic execution mechanics belong to `infrastructure/jobs`.

Each request and job also carries `generation_attempt`, a business retry epoch distinct from the job claim's `attempt_count` and the requirements-session version. The unit of work exposes a `TransactionalGenerationJobQueue` whose contract requires `LockClaim`. Worker transactions lock the request first, check the epoch, lock the live claim, and revalidate it before commit. AI calls remain outside transactions. Old attempts cannot persist content or propagate failure into a newer retry.

Finalization validates persisted completeness and updates the request/course pair in one transaction. Maintenance reconciles interrupted completions only after current-attempt work is terminal. The read-only-by-default reconciliation command uses the same service and requires `-apply` to write. See [generation status fixes and rollout](generation-status-fixes-2026-09-18.md) before applying migration 00010 or repairing historical records.

## Persistence model

Services use `contract.UnitOfWork` to obtain transaction-scoped repositories. Repository writes return scalar entities without automatically hydrating the full graph. Generated collections use sqlc bulk operations where the expected cardinality justifies them.

Requirements persistence is split deliberately:

- `generation_requests` owns pipeline lifecycle, ownership and the immutable confirmed-brief snapshot;
- `requirements_sessions` owns the mutable draft, round history, answers, policy counters, assumptions and conflicts;
- `generation_analyses` is append-only and retains every validated model decision plus its raw output.

The OpenAI adapter reconciles redundant analysis field lists before domain validation: for `ask_questions`, every explicitly declared `fieldsToClarify` entry is included in `missingRequiredFields`. It preserves raw provider output, other missing fields and all questionnaire validation; it never supplies an answer or confirms a brief. Invalid generated analysis, target brief or questionnaire values receive bounded durable retries instead of an immediate permanent failure. Lifecycle conflicts, collection expiry and policy exhaustion remain distinct from malformed model output.

Every answered questionnaire creates a new analysis operation in the same generation attempt. Under the request lock, the service retires the previous analysis and increments `operation_version` before admitting its successor. The request update, retirement and enqueue share one transaction: queue saturation leaves the questionnaire answerable. Retiring a job also fences its old worker, including when the analysis output was persisted but the acknowledgement was lost or failed. A late analysis callback must not restart or fail a request waiting for user input.

Confirmation is idempotent against the version submitted by the user, before confirmation increments the session version. Requirements deadlines apply both to workers and user actions. An expired answer or confirmation commits the exhausted state before returning HTTP 409 (`requirements_expired`); a stale version returns HTTP 409 (`requirements_version_conflict`). Neither action starts course generation.

The three tables are nevertheless written through `GenerationRequestRepository`, because they form one consistency boundary. Services must not save a session or an analysis independently from the request lifecycle transition that produced it. Retained raw model outputs are purged by the existing retention operation without deleting the normalized analysis history.

Rows created before migration `00015_progressive_requirements.sql` may not have a requirements session. The PostgreSQL mapper keeps a read fallback for those historical requests; new collection work always creates the request, session and first analysis job atomically. In-flight requests from the former clarification workflow should be recreated or explicitly retried after rollout rather than silently inferred into the new questionnaire state machine.

Migration `00017_generation_request_timestamps.sql` stores request lifecycle dates as `timestamptz` at PostgreSQL's native microsecond precision. This preserves instants across API/worker time zones and prevents millisecond rounding from placing creation after a subsequent update. Tracking JSON serializes these dates directly, retaining their offset. Existing dates without a time zone are interpreted as UTC; historical databases written in local time need their original time zone established before conversion. Apply migrations before starting the matching API and worker binaries.

Completion reconciliation may repair historical courses without a confirmed-brief snapshot only after verifying all persisted course content. It does not create content or invent user confirmation; ordinary generation still requires an explicitly confirmed brief.

`generation_requests` has no progress percentage. Requirements collection has variable depth, so clients follow statuses, steps, durable jobs and required actions. `Course.progressPercent` is a separate learner-progress metric derived from completed lessons.

Complete course reads use a fixed number of batched queries:

1. course;
2. modules for all course IDs;
3. lessons for all module IDs;
4. exercises for all lesson IDs;
5. quizzes for all lesson IDs.

The graph is reconstructed in Go. This avoids N+1 query growth while keeping SQL rows easy to map and validate.

## Database change workflow

1. Create a new Goose migration in `migrations`.
2. Add or update named SQL in `internal/db/queries`.
3. Run `sqlc vet`.
4. Run `sqlc generate`.
5. Adapt only the PostgreSQL repositories and mappers.
6. Add repository or integration coverage.
7. Apply migrations from an empty database before deployment.

Never modify `internal/db/sqlc` manually. Generated diffs are reviewed as a consequence of migration/query changes, not as source code design.

## Where to add code

| Need | Location |
| --- | --- |
| New entity rule or transition | `internal/domain` |
| New repository capability | interface in `internal/contract`, implementation in `internal/infrastructure/postgres` |
| New generation use case | `internal/service` |
| New OpenAI response shape | `internal/infrastructure/openai/dto` and strict schema in `openai` |
| New endpoint | handler/DTO/router in `internal/infrastructure/http`, plus OpenAPI and route-coverage tests |
| New background job kind | domain enum/invariants, executor dispatch, service runner, SQL persistence if needed |
| Generic reusable helper | `internal/shared` only after at least two real package-level uses |
| Environment variable | owning infrastructure config or the owning `cmd/api/config.go` or `cmd/worker/config.go`, plus `.env.example` and tests |

Do not create a shared abstraction merely because two blocks look similar. Extract it when it owns one concept, removes meaningful duplication and gives the operation a clearer name.

## Testing strategy

- Unit tests remain beside production files and can exercise unexported package behavior.
- HTTP tests verify validation, status codes, sanitization and route/OpenAPI parity.
- Domain tests cover invariants and state transitions without mocks.
- Service tests use in-memory ports to cover complete job chains and idempotency.
- PostgreSQL integration tests live in `tests/integration/postgres` and run against real migrations.
- Race tests cover worker concurrency and shared state.
- `tests/architecture` parses production imports and enforces the documented layer direction. Domain, contract, service and shared packages allow only standard-library dependencies and UUID values outside the module.

The minimum pre-merge checks are `go vet ./...`, `staticcheck ./...`, `go test -count=1 ./...`, `go test -race ./...`, `sqlc vet` and the PostgreSQL integration suite.

## Recommended reading order

1. `internal/domain/generation_request_aggregate.go`
2. `internal/domain/generation_request_requirements.go`
3. `internal/domain/generation_analysis.go` and `internal/domain/requirements_state.go`
4. `internal/domain/generation_jobs.go`
5. `internal/contract/generation_pipeline.go` and `internal/contract/ai_generator.go`
6. `internal/service/generation_commands.go`
7. `internal/service/course_generator_jobs.go`
8. `internal/service/generation_job_executor.go`
9. `internal/infrastructure/jobs/worker_pool.go`
10. `internal/infrastructure/postgres/repositories.go`
11. `internal/infrastructure/http/router.go`
12. `cmd/api/app.go` and `cmd/worker/app.go`
