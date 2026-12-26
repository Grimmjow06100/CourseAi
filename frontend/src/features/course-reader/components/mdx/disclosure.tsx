import { ChevronRight, MessageCircleQuestion } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import type { MdxProps } from './mdx-props'

export function Reveal({ title, children }: MdxProps<'title'>) {
  return (
    <Collapsible className="rounded-xl border bg-card">
      <CollapsibleTrigger asChild>
        <Button
          type="button"
          variant="ghost"
          className="group h-auto w-full justify-start px-4 py-3 text-left whitespace-normal"
        >
          <ChevronRight
            className="transition-transform group-data-[state=open]:rotate-90 motion-reduce:transition-none"
            aria-hidden="true"
          />
          {title ?? 'Afficher'}
        </Button>
      </CollapsibleTrigger>
      <CollapsibleContent>
        <div className="grid gap-3 border-t px-4 py-3">{children}</div>
      </CollapsibleContent>
    </Collapsible>
  )
}

export function CheckPoint({ question, children }: MdxProps<'question'>) {
  return (
    <div className="grid gap-3 rounded-xl border border-primary/30 bg-accent/50 p-4">
      <p className="flex items-start gap-2 text-sm font-medium text-accent-foreground">
        <MessageCircleQuestion className="size-5 flex-none" aria-hidden="true" />
        Prends un instant pour y réfléchir
      </p>
      <p className="font-semibold">{question}</p>
      <Reveal title="Voir la réponse">{children}</Reveal>
    </div>
  )
}
