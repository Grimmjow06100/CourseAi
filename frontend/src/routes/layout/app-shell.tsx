import { useEffect, useRef, useState } from 'react'
import type { MouseEvent, ReactNode } from 'react'
import { Link, useLocation } from '@tanstack/react-router'
import { GraduationCap, LogOut, Menu } from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Sheet, SheetContent, SheetTitle, SheetTrigger } from '@/components/ui/sheet'
import { ThemeSelect } from '@/components/ui/theme-select'
import { useProduct } from './product-context'

interface AppShellProps {
  /** Shown in the bar that replaces the sidebar on small screens. */
  title: string
  navigationLabel: string
  navigation: ReactNode
  icon?: LucideIcon
  children: ReactNode
}

export function AppShell({ title, navigationLabel, navigation, icon: Icon = Menu, children }: AppShellProps) {
  const { pathname } = useLocation()
  const [open, setOpen] = useState(false)
  const main = useRef<HTMLElement>(null)
  const followedLink = useRef(false)
  const shownPath = useRef(pathname)

  useEffect(() => {
    if (shownPath.current === pathname) return
    shownPath.current = pathname
    main.current?.focus({ preventScroll: true })
  }, [pathname])

  function closeOnLink(event: MouseEvent<HTMLElement>) {
    if (!(event.target instanceof Element) || !event.target.closest('a')) return
    followedLink.current = true
    setOpen(false)
  }

  return (
    <div className="min-h-dvh lg:grid lg:grid-cols-[17rem_minmax(0,1fr)]">
      <a
        href="#content"
        className="sr-only z-50 rounded-md bg-card px-4 py-3 text-sm font-medium focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:border"
      >
        Aller au contenu
      </a>
      <aside className="sticky top-0 hidden h-dvh flex-col gap-5 border-r bg-sidebar px-3 py-4 lg:flex">
        <Brand />
        <nav aria-label={navigationLabel} className="-mx-1 min-h-0 flex-1 overflow-y-auto px-1">
          {navigation}
        </nav>
        <Account />
      </aside>
      <header className="sticky top-0 z-30 flex h-14 items-center gap-2 border-b bg-sidebar px-2 lg:hidden">
        <Link
          to="/"
          aria-label="Mes formations"
          className="grid size-11 flex-none place-items-center rounded-md outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
        >
          <GraduationCap className="size-5 text-brand" aria-hidden="true" />
        </Link>
        <p className="min-w-0 flex-1 truncate text-sm font-semibold">{title}</p>
        <Sheet open={open} onOpenChange={setOpen}>
          <SheetTrigger asChild>
            <Button
              type="button"
              variant="ghost"
              className="size-11"
              aria-label={`Ouvrir : ${navigationLabel}`}
            >
              <Icon className="size-5" aria-hidden="true" />
            </Button>
          </SheetTrigger>
          <SheetContent
            aria-describedby={undefined}
            className="gap-5 px-3 py-4"
            onCloseAutoFocus={(event) => {
              if (!followedLink.current) return
              followedLink.current = false
              event.preventDefault()
              main.current?.focus({ preventScroll: true })
            }}
          >
            <SheetTitle className="sr-only">{navigationLabel}</SheetTitle>
            <Brand />
            <nav
              aria-label={navigationLabel}
              className="-mx-1 min-h-0 flex-1 overflow-y-auto px-1"
              onClick={closeOnLink}
            >
              {navigation}
            </nav>
            <Account />
          </SheetContent>
        </Sheet>
      </header>
      <main ref={main} id="content" tabIndex={-1} className="min-w-0 outline-none">
        {children}
      </main>
    </div>
  )
}

function Brand() {
  return (
    <p className="flex flex-none items-center gap-2 px-2.5 text-[0.95rem] font-semibold">
      <GraduationCap className="size-5 text-brand" aria-hidden="true" />
      Course AI
    </p>
  )
}

function Account() {
  const { signOut } = useProduct()
  return (
    <div className="grid flex-none gap-2 border-t pt-3">
      <div className="flex items-center justify-between gap-2 px-2.5">
        <span className="text-sm text-muted-foreground" aria-hidden="true">
          Thème
        </span>
        <ThemeSelect />
      </div>
      <Button
        type="button"
        variant="ghost"
        className="justify-start px-2.5 text-muted-foreground"
        onClick={signOut}
      >
        <LogOut aria-hidden="true" />
        Se déconnecter
      </Button>
    </div>
  )
}
