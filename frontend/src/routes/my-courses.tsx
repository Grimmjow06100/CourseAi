import { usePageTitle } from '@/shared/lib/use-page-title'

export function MyCoursesRoute() {
  usePageTitle('Mes formations')
  return <h1 className="text-2xl font-semibold tracking-tight">Mes formations</h1>
}
