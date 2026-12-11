# Backend architecture

This document is the entry point for developers discovering the Course AI backend. It explains package ownership, dependency rules, runtime flows and where new code belongs.

## Dependency rule

Dependencies point toward stable application concepts:

```text
cmd/api -> delivery/http, application/services, infrastructure
cmd/worker -> application/services, infrastructure
delivery/http, infrastructure, application/services -> application/contract -> domain
application/services -> domain
```

`application/contract` exposes ports using domain types. `application/services` implements use cases against those ports. `delivery/http` invokes the application through those ports, and infrastructure provides the technology-specific implementations. `cmd/api` composes HTTP, authentication and persistence. `cmd/worker` composes the worker pool, course generator, LLM provider, prompts and persistence. Each executable owns its configuration and lifecycle. `cmd/reconcile-generations` connects the existing reconciliation service to the database and clock.

## Package map

| Package | Responsibility | Must not contain |
| --- | --- | --- |
| `internal/domain` | Entities, invariants, lifecycle transitions, pedagogical policies | SQL, HTTP, OpenAI DTOs, environment access |
| `internal/application/contract` | Ports shared across layers, use-case projections, pagination, principals, application errors | Concrete adapters, routes or domain invariants |
| `internal/application/services` | Use cases, authorization, generation orchestration, transaction boundaries | Gin, pgx/sqlc rows, OpenAI SDK types |
| `internal/delivery/http` | Router, middleware, request/response DTOs, OpenAPI | Persistence and AI orchestration |
| `internal/infrastructure/postgres` | Repository implementations, sqlc mapping, unit of work | HTTP and generation workflow decisions |
| `internal/infrastructure/cognito` | Access-token verification and application principal resolution | HTTP routing and application authorization |
| `internal/infrastructure/courseai` | Course generator, prompt payloads, schemas, model-output DTOs and the consumer-owned `LLMProvider` port | Vendor SDKs, database operations and HTTP DTOs |
| `internal/infrastructure/openai` | Responses API calls, JSON extraction, token usage logging and provider error mapping | Course generation rules and persistence |
| `internal/infrastructure/mockllm` | Deterministic JSON responses for a local Linux course | Network calls and mutable session state |
| `internal/infrastructure/jobs` | Worker concurrency, claims, leases, heartbeat, retry and maintenance | Course-generation business decisions |
| `internal/infrastructure/observability` | OpenTelemetry SDK lifecycle, OTLP, resource metadata and safe structured logging | Business state changes and provider-specific requests |
| `internal/infrastructure/inference` | Traces and request latency around the selected LLM provider | Course prompts, validation and vendor request formats |
| `internal/infrastructure/prompts` | Loading `.prompt.md` files | Prompt interpretation |
| `internal/db/sqlc` | Generated typed SQL methods | Manual changes |
| `internal/shared` | Small technology-neutral helpers reused by several packages | Domain policies or adapter-specific helpers |
| `internal/config` | Typed environment configuration for API, worker and database profiles | Business rules, service construction or direct vendor clients |
| `cmd/api` | HTTP configuration, Cognito adapter, request/query services, HTTP lifecycle | AI adapters, worker execution, business rules |
| `cmd/worker` | Worker configuration, AI adapters, queue execution, private health server | Identity-provider adapters, public API routes, business rules |

## HTTP request flow

```text
Gin router
  -> bearer middleware calls contract.Authenticator
  -> Cognito adapter verifies the access token and resolves a principal
  -> handler validates path/query/body DTOs
  -> service authorizes ownership and executes a use case
  -> UnitOfWork opens a transaction
  -> repository calls generated sqlc methods
  -> handler maps domain output to a public DTO
  -> error middleware records safe diagnostics and returns a sanitized response
```

Ownership checks and transaction scope stay in application services. The
authenticator returns an opaque owner ID. The Cognito adapter currently
derives it from the issuer and verified subject. Changing the provider that
authenticates a user requires a proven association to retain access to data
owned under a previous identity.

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

## LLM provider selection

The worker selects `LLM_PROVIDER=openai` by default. It injects the selected
provider into `courseai.Generator`, which implements the four operations of
`contract.CourseAIGenerator`. The generator loads the prompt, builds the
input and schema for each operation, and maps the returned JSON into course
data. The OpenAI adapter translates the request to Responses API, preserves
strict structured output and reports error classification to the job retry policy.

`LLM_PROVIDER=bedrock` invokes Bedrock Runtime Converse with a JSON Schema
output format and an explicit token cap. The SDK uses the AWS credentials
chain from the worker process. Bedrock receives an adapted analysis schema
whose nullable strings and dates use an empty string when absent. The
adapter restores those values to JSON null and enforces the original array
limits before the shared generator maps the response. The remaining three
schemas are sent directly. The durable worker manages retries for transient
AWS failures and malformed or incomplete output.

`LLM_PROVIDER=mock` exercises the same generator, brief confirmation and
durable jobs with a sample Linux course. Its analysis reads the persisted
answers from the serialized prompt input. Each invocation computes the same
response from the same input across worker restarts.

## Observability

The entry points own the SDK and export lifecycle. Gin, the database adapter,
the worker and the external adapters use the OpenTelemetry API at their
boundaries. The shared course generator uses only the telemetry API to
measure structured output validation. The domain and application services
remain independent of the SDK. The origin of a job is persisted with enqueue
and exposed on claims as execution metadata. See [the observability guide](observability.md).

## Durable generation flow

`POST /api/generations` persists a generation request and an analysis job in one transaction, then returns `202 Accepted`. The worker invokes the selected provider.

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

PostgreSQL owns the job and its execution lease in both transport modes. A claim contains a worker ID, an attempt number and a lease deadline. The heartbeat renews the lease during long OpenAI calls. Completion, retry or terminal failure uses the claim as a fencing token so an obsolete worker cannot overwrite a newer attempt.

### PostgreSQL outbox and SQS

Migration `00019_generation_job_outbox.sql` adds `dispatch_seq` and the durable outbox. The SQL writes one intent for each new job or rescheduling of an existing job in the same commit, with the job's availability as the first publication deadline. A client idempotency replay returns the existing job. Migration backfill and periodic repair cover eligible jobs created before activation. A repair can publish the same sequence again after a grace period.

In `sqs` mode, the worker leases due outbox entries in PostgreSQL, commits, then sends a versioned job ID and dispatch sequence to SQS. A fenced update confirms publication. Timeouts and lost confirmations can cause duplicate notification delivery. Every SQS claim therefore rechecks the request attempt, current operation, delivery sequence, availability and job status in PostgreSQL before acquiring a lease. An execution is acknowledged after a durable completion, retry or terminal failure. A confirmed obsolete delivery can also be acknowledged. An uncertain outcome is retried through redelivery and lease recovery.

SQS receipt visibility and the PostgreSQL execution lease renew independently. The reaper recovers expired execution leases, increments the delivery sequence for a retry, and writes its next intent. It also clears obsolete queued operations in bounded batches. The relay retries publication failures with backoff. Its periodic repair inserts missing intents and re-publishes notifications whose jobs are still eligible 15 minutes after the last confirmed publication. A single worker process can run both relay and consumption. The API accepts commands using PostgreSQL while SQS is unavailable, subject to the existing admission limit. [SQS Standard delivery semantics](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/standard-queues-at-least-once-delivery.html)

`GENERATION_QUEUE_TRANSPORT=postgres` keeps the PostgreSQL claim loop available for rollout and rollback. `GENERATION_QUEUE_TRANSPORT=sqs` switches the worker to targeted claims. Apply the migration first, then switch workers as a coordinated step. See [deployment and local emulator](api-worker-deployment.md).

Application job behavior belongs to `services.GenerationJobExecutor` and `CourseGeneratorService`. Generic execution mechanics belong to `infrastructure/jobs`.

Each request and job also carries `generation_attempt`, a business retry epoch distinct from the job claim's `attempt_count` and the requirements-session version. The unit of work exposes `GenerationJobStore`, which includes `LockClaim`. Worker transactions lock the request first, check the epoch, lock the live claim, and revalidate it before commit. AI calls remain outside transactions. Old attempts cannot persist content or propagate failure into a newer retry.

## Responsibility audit

| Area reviewed | Boundary after the refactor |
| --- | --- |
| Job persistence and delivery | `GenerationJobStore` owns atomic admission, lookups, replacement and the transactional claim guard. `GenerationJobExecutionStore` owns claiming, lease renewal, execution outcomes, recovery, retention and metrics. PostgreSQL implements both. Their callers only receive the port they use. |
| Worker and application execution | The pool requires execution, terminal failure synchronization and completion reconciliation at compile time. The application executor dispatches business stages. The pool coordinates concurrency, timing and persistence of execution outcomes. |
| Generation tracking | Status reads and public events use the tracking repository. Retiring a previous analysis and superseding an operation use the transactional job store. The existing queries and request-lock order govern those atomic transitions. |
| Operation identity, prompt and lesson completion | The domain defines job identity and current-attempt membership, normalizes new generation prompts, and raises the lesson content invariant. The PostgreSQL adapter checks JSON payload equivalence when resolving enqueue conflicts. HTTP maps the domain errors to public status codes. |
| HTTP and provider boundaries | Command and query ports expose application results. HTTP builds the public generation and questionnaire URLs. The course generator consumes prompt lookup and structured inference. The application uses the generation port. |
| Authentication and ownership | Cognito and the bearer middleware establish the principal. Services check ownership with the transaction-scoped repository before accessing the resource. The domain owns entity invariants such as a valid owner identifier. |
| Course catalog and SQL | The catalog service coordinates ownership and lesson completion. The PostgreSQL adapter loads and persists the graph using sqlc. Atomic updates still guard against concurrent content replacement. |
| Configuration and composition | Configuration supplies API and worker settings. The command packages select the external adapters. The API builds request use cases without AI credentials and the worker builds the generation executor. |

Course filters, pagination, tracking projections, authentication context and provider request/result models remain application contracts. They describe the inputs or outputs of a use case or an adapter boundary. Domain entities model the state that must remain valid across those use cases.

Tracking still shares a JSON projection with the SQL snapshot and public endpoints. A change to that projection or the retry receipt format needs compatibility coverage for API responses and existing idempotency receipts. The transactional repository bundle is shared by use cases that span aggregates. The API and worker also share the application service type through separate constructors. A future split should preserve common authorization and admission rules, along with the transaction covering each operation.

Generated entities still carry raw AI responses for persistence and diagnostics. Separating that metadata from the domain types would also affect the mappers, the raw-output retention path and the diagnostics that use it.

Finalization validates persisted completeness and updates the request/course pair in one transaction. Maintenance reconciles interrupted completions only after current-attempt work is terminal. The read-only-by-default reconciliation command uses the same service and requires `-apply` to write. See [generation status fixes and rollout](generation-status-fixes-2026-09-18.md) before applying migration 00010 or repairing historical records.

## Persistence model

Services use `contract.UnitOfWork` to obtain transaction-scoped repositories. Repository writes return scalar entities without automatically hydrating the full graph. Generated collections use sqlc bulk operations where the expected cardinality justifies them.

Requirements persistence is split deliberately:

- `generation_requests` owns pipeline lifecycle, ownership and the immutable confirmed-brief snapshot;
- `requirements_sessions` owns the mutable draft, round history, answers, policy counters, assumptions and conflicts;
- `generation_analyses` is append-only and retains every validated model decision plus its raw output.

The course generator reconciles redundant analysis field lists before domain validation. For `ask_questions`, every explicitly declared `fieldsToClarify` entry is included in `missingRequiredFields`. It preserves the raw JSON and the other missing fields. Invalid generated analysis, target brief or questionnaire values receive bounded durable retries. Lifecycle conflicts, collection expiry and policy exhaustion receive separate error classifications.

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
| New repository capability | interface in `internal/application/contract`, implementation in `internal/infrastructure/postgres` |
| New generation use case | `internal/application/services` |
| New course generation response shape | `internal/infrastructure/courseai/dto` and strict schemas in `courseai` |
| New LLM provider | Implement `courseai.LLMProvider` in its adapter, then compose it in `cmd/worker` |
| New endpoint | handler/DTO/router in `internal/delivery/http`, plus OpenAPI and route-coverage tests |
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
5. `internal/application/contract/generation_pipeline.go` and `internal/application/contract/ai_generator.go`
6. `internal/application/services/generation_commands.go`
7. `internal/application/services/course_generator_jobs.go`
8. `internal/application/services/generation_job_executor.go`
9. `internal/infrastructure/jobs/worker_pool.go`
10. `internal/infrastructure/postgres/repositories.go`
11. `internal/delivery/http/router.go`
12. `cmd/api/app.go` and `cmd/worker/app.go`
