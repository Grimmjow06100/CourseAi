import {
  createRootRoute,
  createRoute,
  createRouter,
  lazyRouteComponent,
  Outlet,
  redirect,
} from '@tanstack/react-router'
import { readApplicationMode } from '@/features/authentication/model/auth-config'
import { courseView } from '@/features/catalog/model/course-list'
import { CourseOverviewRoute } from '@/routes/course/overview'
import { QuizRoute } from '@/routes/course/quiz'
import { ReaderLayout } from '@/routes/course/reader-layout'
import { FailureRoute } from '@/routes/failure'
import { NewGenerationRoute } from '@/routes/generation/new'
import { GenerationRoute } from '@/routes/generation/request'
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
  validateSearch: courseView,
  component: MyCoursesRoute,
  beforeLoad: ({ location }) => {
    // Without a Cognito configuration, a local instance only has the workbench to show.
    const mode = readApplicationMode(import.meta.env, window.location.origin)
    if (!localPlayground || mode.kind !== 'workbench') return
    return redirect({ to: '/playground', search: location.search, replace: true })
  },
})

const courseRoute = createRoute({
  getParentRoute: () => mainRoute,
  path: '/courses/$courseId',
  component: CourseOverviewRoute,
})

const newGenerationRoute = createRoute({
  getParentRoute: () => mainRoute,
  path: '/generate',
  component: NewGenerationRoute,
})

const generationRoute = createRoute({
  getParentRoute: () => mainRoute,
  path: '/generations/$requestId',
  component: GenerationRoute,
})

const readerRoute = createRoute({
  getParentRoute: () => productRoute,
  id: 'reader',
  component: ReaderLayout,
})

const lessonRoute = createRoute({
  getParentRoute: () => readerRoute,
  path: '/courses/$courseId/lessons/$lessonId',
  // The MDX reader and Mermaid only load with a lesson.
  component: lazyRouteComponent(() => import('@/routes/course/lesson'), 'LessonRoute'),
})

const quizRoute = createRoute({
  getParentRoute: () => readerRoute,
  path: '/courses/$courseId/quizzes/$quizId',
  component: QuizRoute,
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
  productRoute.addChildren([
    mainRoute.addChildren([indexRoute, courseRoute, newGenerationRoute, generationRoute]),
    readerRoute.addChildren([lessonRoute, quizRoute]),
    callbackRoute,
    logoutRoute,
  ]),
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

export const router = createRouter({
  routeTree,
  notFoundMode: 'root',
  scrollRestoration: true,
  defaultPreload: 'intent',
  defaultErrorComponent: FailureRoute,
})

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
