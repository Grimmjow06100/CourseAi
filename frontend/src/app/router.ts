import {
  createRootRoute,
  createRoute,
  createRouter,
  lazyRouteComponent,
  Outlet,
  redirect,
} from '@tanstack/react-router'
import { readApplicationMode } from '@/features/authentication/model/auth-config'
import { MainLayout } from '@/routes/layout/main-layout'
import { ProductLayout } from '@/routes/layout/product-layout'
import { MyCoursesRoute } from '@/routes/my-courses'
import { NotFoundRoute } from '@/routes/not-found'
import { SessionReturnRoute } from '@/routes/session-return'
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

const productRoute = createRoute({
  getParentRoute: () => rootRoute,
  id: 'product',
  component: ProductLayout,
})

const mainRoute = createRoute({
  getParentRoute: () => productRoute,
  id: 'main',
  component: MainLayout,
})

const indexRoute = createRoute({
  getParentRoute: () => mainRoute,
  path: '/',
  component: MyCoursesRoute,
  beforeLoad: ({ location }) => {
    // Without a Cognito configuration, a local instance only has the workbench to show.
    const mode = readApplicationMode(import.meta.env, window.location.origin)
    if (!localPlayground || mode.kind !== 'workbench') return
    return redirect({ to: '/playground', search: location.search, replace: true })
  },
})

// Cognito comes back to these two. The session layout reads the answer, then the page leaves.
const callbackRoute = createRoute({
  getParentRoute: () => productRoute,
  path: '/callback',
  component: SessionReturnRoute,
})

const logoutRoute = createRoute({
  getParentRoute: () => productRoute,
  path: '/logout',
  component: SessionReturnRoute,
})

const routeTree = rootRoute.addChildren([
  productRoute.addChildren([mainRoute.addChildren([indexRoute]), callbackRoute, logoutRoute]),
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

export const router = createRouter({ routeTree, notFoundMode: 'root', scrollRestoration: true })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
