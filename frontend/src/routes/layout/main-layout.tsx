import { Outlet } from '@tanstack/react-router'
import { AppShell } from './app-shell'
import { MainNavigation } from './main-navigation'

export function MainLayout() {
  return (
    <AppShell title="Course AI" navigationLabel="Navigation principale" navigation={<MainNavigation />}>
      <div className="mx-auto w-full max-w-4xl px-4 py-6 sm:px-6 lg:py-10">
        <Outlet />
      </div>
    </AppShell>
  )
}
