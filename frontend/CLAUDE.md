# Course AI frontend instructions

Read the [frontend architecture](docs/architecture.md) before changing a route,
feature or shared module.

## Product and workbench

- Product pages live in `routes/` and compose the `features/` modules behind
  the verified session of `routes/product.tsx`.
- The workbench lives under `playgrounds/` and mounts the same feature
  components with local test data. Use it to review a component in isolation.
  It is reachable at `/playground` on a loopback Vite dev server. Keep its
  dev-only lazy route behind the build and hostname guards in `app/router.ts`.

## Responsibilities

- `app` owns router registration and application composition. `routes`
  compose screens and validate route parameters. Each feature has
  `model/` (types, pure rules, schemas), `api/` (typed transport),
  `hooks/` (application state and orchestration), and `components/`
  (presentation). Keep focused tests alongside the code they exercise.
- Features depend downward. Model is independent of React and transport.
  API uses model. Hooks compose model and API. Components use model, hooks
  and UI primitives. Keep direct imports across layers.
- Keep transport and cache effects in query hooks, navigation in the caller,
  and pure display policies in separate functions. `shared` and
  `components/ui` stay independent of features, routes, playgrounds and app.
- Features never import app or routes. Allowed cross-feature dependencies are
  `course-reader -> catalog -> generation` and `course-reader -> generation`.
  Authentication, generation and quiz have no feature dependencies.
  Product code cannot import playground implementations. The dedicated
  playground route composes experiments with product features.
- TanStack Query owns server state. Keep API-typed
  query keys in `src/shared/api/query-keys.ts`. Scope keys to the resource, update all
  affected projections and run independent invalidations concurrently.
  Use local state for interactions and preferences. Show backend tracking
  snapshots as authoritative and distinguish incidents, partial results and
  active work.
- Validate input with Zod before submission and keep DTOs aligned with
  the [current OpenAPI reference](../backend/api/src/main/resources/static/openapi.json).
  Check the generator path in [the backend guide](../backend/README.md)
  before regenerating `schema.gen.ts`. Maintain the code-based TanStack
  route tree in `app/router.ts` and keep the existing stack.
- A new image, font or network origin must also be allowed by the content
  security policy in the Terraform `distribution` module.

## UI

- Compose shadcn/ui primitives from `src/components/ui`. Keep Tailwind and
  design tokens centralized. Reserve custom components for domain behavior or
  a missing primitive. Integrate specialized third-party components with
  existing tokens and avoid a second general-purpose UI framework.
- Keep components focused and extract reusable domain widgets. Preserve stable
  keys, hook rules, semantic HTML, keyboard navigation, focus, accessible
  labels, and loading, error and empty states.
- Use Lucide icons with accessible labels, and tooltips for unclear icon-only
  actions. Keep styling restrained with clear hierarchy and explicit states.
  Document why any new primitive is needed and verify phone, tablet and
  desktop layouts.

## Verification

For frontend changes, run `npm run typecheck`, `npm run lint` (which includes
the architecture guard), `npm run format:check`, `npm test` and
`npm run build`. Run `npm run test:e2e` across the three viewport projects
when changing a user flow. For HTTP contract changes, run `npm run api:check`
and review the generated diff.
