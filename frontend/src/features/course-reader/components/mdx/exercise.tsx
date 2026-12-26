import { Dumbbell } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import type { MdxProps } from './mdx-props'

const levels: Partial<Record<string, string>> = { easy: 'Facile', medium: 'Moyen', hard: 'Difficile' }

export function Exercise({ title, level, children }: MdxProps<'title' | 'level'>) {
  const difficulty = level && levels[level]
  return (
    <section
      aria-label={`Exercice : ${title ?? ''}`}
      className="grid gap-3 rounded-xl border bg-card p-4 shadow-sm"
    >
      <div className="flex flex-wrap items-center gap-2">
        <Dumbbell className="size-5 text-primary" aria-hidden="true" />
        <p className="font-semibold">{title}</p>
        {difficulty && <Badge variant="secondary">{difficulty}</Badge>}
      </div>
      {children}
    </section>
  )
}
