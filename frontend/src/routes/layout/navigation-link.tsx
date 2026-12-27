import type { ReactNode } from 'react'
import { Link } from '@tanstack/react-router'
import type { LinkProps } from '@tanstack/react-router'
import type { LucideIcon } from 'lucide-react'

export function NavigationLink({
  icon: Icon,
  children,
  ...link
}: Pick<LinkProps, 'to'> & { icon: LucideIcon; children: ReactNode }) {
  return (
    <Link
      {...link}
      activeOptions={{ exact: true, includeSearch: false }}
      activeProps={{ 'aria-current': 'page' }}
      className="flex min-h-10 items-center gap-2.5 rounded-md px-2.5 py-1.5 text-sm outline-none hover:bg-accent focus-visible:ring-[3px] focus-visible:ring-ring/50 aria-[current=page]:bg-accent aria-[current=page]:font-medium"
    >
      <Icon className="size-4 flex-none text-muted-foreground" aria-hidden="true" />
      {children}
    </Link>
  )
}
