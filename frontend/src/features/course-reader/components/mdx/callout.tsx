import { CircleAlert, Info, Lightbulb, TriangleAlert } from 'lucide-react'
import { cn } from '@/shared/lib/cn'
import type { MdxProps } from './mdx-props'

const info = { title: 'À savoir', icon: Info, className: 'border-info/40 bg-info/8 [&>svg]:text-info' }

const kinds: Partial<Record<string, typeof info>> = {
  tip: {
    title: 'Conseil',
    icon: Lightbulb,
    className: 'border-success/40 bg-success/8 [&>svg]:text-success',
  },
  warning: {
    title: 'Attention',
    icon: TriangleAlert,
    className: 'border-warning/40 bg-warning/8 [&>svg]:text-warning',
  },
  danger: {
    title: 'Danger',
    icon: CircleAlert,
    className: 'border-destructive/40 bg-destructive/8 [&>svg]:text-destructive',
  },
}

export function Callout({ type, title, children }: MdxProps<'type' | 'title'>) {
  const kind = kinds[type ?? 'info'] ?? info
  const Icon = kind.icon
  const heading = title ?? kind.title
  return (
    <div
      role="note"
      aria-label={heading}
      className={cn('grid grid-cols-[auto_minmax(0,1fr)] gap-3 rounded-xl border p-4', kind.className)}
    >
      <Icon className="mt-0.5 size-5" aria-hidden="true" />
      <div className="grid gap-2">
        <p className="font-semibold">{heading}</p>
        {children}
      </div>
    </div>
  )
}
