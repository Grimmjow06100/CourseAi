import {
  createRootRoute,
  createRoute,
  createRouter,
  lazyRouteComponent,
  Outlet,
  redirect,
} from '@tanstack/react-router'
import { HomeRoute } from '@/routes/home'
import { NotFoundRoute } from '@/routes/not-found'
import { isLoopbackHostname } from '@/shared/lib/local-development'

const rootRoute = createRootRoute({
  component: Outlet,
  notFoundComponent: NotFoundRoute,
})

const localPlayground =
  __PLAYGROUND_DEV_SERVER__ && import.meta.env.DEV && isLoopbackHostname(window.location.hostname)

const PlaygroundRoute = localPlayground
  ? lazyRouteComponent(() => import('@/routes/playground'), 'PlaygroundRoute')
  : undefined

const SessionRoute = PlaygroundRoute ?? HomeRoute

const indexRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  component: SessionRoute,
  beforeLoad: ({ location }) => {
    if (!localPlayground) return

    // Let Cognito process responses sent to a configured root callback first.
    const search = new URLSearchParams(location.searchStr)
    if (search.has('state') && (search.has('code') || search.has('error'))) return

    return redirect({ to: '/playground', search: location.search, replace: true })
  },
})

const callbackRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/callback',
  component: SessionRoute,
})

const logoutRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/logout',
  component: SessionRoute,
})

const routeTree = rootRoute.addChildren([
  indexRoute,
  callbackRoute,
  logoutRoute,
  ...(PlaygroundRoute
    ? [
        createRoute({
          getParentRoute: () => rootRoute,
          path: '/playground',
          component: PlaygroundRoute,
        }),
      ]
    : []),
])

export const router = createRouter({ routeTree, notFoundMode: 'root' })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
