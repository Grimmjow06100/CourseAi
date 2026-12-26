import { Check, Minus, Plus, X } from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { cn } from '@/shared/lib/cn'
import type { MdxProps } from './mdx-props'

function Side({
  label,
  icon: Icon,
  positive,
  children,
}: {
  label: string
  icon: LucideIcon
  positive: boolean
  children: ReactNode
}) {
  return (
    <div
      className={cn(
        'grid min-w-0 content-start gap-2 rounded-xl border p-4',
        positive ? 'border-success/40 bg-success/8' : 'border-destructive/40 bg-destructive/8',
      )}
    >
      <p
        className={cn(
          'flex items-center gap-2 text-sm font-semibold',
          positive ? 'text-success' : 'text-destructive',
        )}
      >
        <Icon className="size-4" aria-hidden="true" />
        {label}
      </p>
      {children}
    </div>
  )
}

export function DoDont({ children }: MdxProps) {
  return <div className="grid gap-3 sm:grid-cols-2">{children}</div>
}

export function Do({ children }: MdxProps) {
  return (
    <Side label="À faire" icon={Check} positive>
      {children}
    </Side>
  )
}

export function Dont({ children }: MdxProps) {
  return (
    <Side label="À éviter" icon={X} positive={false}>
      {children}
    </Side>
  )
}

export function ProsCons({ title, children }: MdxProps<'title'>) {
  return (
    <div className="grid gap-3">
      {title && <p className="font-semibold">{title}</p>}
      <div className="grid gap-3 sm:grid-cols-2">{children}</div>
    </div>
  )
}

export function Pros({ children }: MdxProps) {
  return (
    <Side label="Avantages" icon={Plus} positive>
      {children}
    </Side>
  )
}

export function Cons({ children }: MdxProps) {
  return (
    <Side label="Limites" icon={Minus} positive={false}>
      {children}
    </Side>
  )
}
