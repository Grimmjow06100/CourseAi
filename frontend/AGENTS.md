# Course AI frontend instructions

Read the [frontend architecture](docs/architecture.md) before changing a route,
feature or shared module.

## Component-first phase

- Build chat, quiz and course display in their owning `features/` modules.
  Mount the component under review in `app/component-workbench.tsx` with
  local test data and validate it before composing product pages.
- Use the standalone workbench to validate core components before adding
  product routes and live integration. The configured Cognito session
  verifies credentials with the Go API before showing the secured workbench.

## Responsibilities

- `app` owns providers, session lifetime and the shell. `routes` compose
  screens and validate route parameters. Features own use cases, forms,
  server-state hooks and feature-specific presentation.
- Keep transport and cache effects in query hooks, navigation in the caller,
  and pure display policies in separate functions. `shared` and
  `components/ui` stay independent of features, routes and app.
- Features never import app or routes. Allowed cross-feature dependencies are
  `course-reader -> catalog -> generation` and `course-reader -> generation`.
  Authentication and generation have no feature dependencies.
- When connecting the API, TanStack Query owns server state. Keep API-typed
  query keys in `src/shared/api/query-keys.ts`. Scope keys to the resource, update all
  affected projections and run independent invalidations concurrently.
  Use local state for interactions and preferences. Show backend tracking
  snapshots as authoritative and distinguish incidents, partial results and
  active work.
- Validate input with Zod before submission and keep DTOs aligned with
  OpenAPI. Regenerate `schema.gen.ts` and, once routing is enabled,
  `routeTree.gen.ts` from their sources. Keep React Hook Form, TanStack Router
  and the existing stack.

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
