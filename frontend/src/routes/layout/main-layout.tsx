import { Outlet } from '@tanstack/react-router'
import { BookOpen } from 'lucide-react'
import { AppShell } from './app-shell'
import { NavigationLink } from './navigation-link'

export function MainNavigation() {
  return (
    <ul className="grid gap-1">
      <li>
        <NavigationLink to="/" icon={BookOpen}>
          Mes formations
        </NavigationLink>
      </li>
    </ul>
  )
}

export function MainLayout() {
  return (
    <AppShell title="Course AI" navigationLabel="Navigation principale" navigation={<MainNavigation />}>
      <div className="mx-auto w-full max-w-4xl px-4 py-6 sm:px-6 lg:py-10">
        <Outlet />
      </div>
    </AppShell>
  )
}
