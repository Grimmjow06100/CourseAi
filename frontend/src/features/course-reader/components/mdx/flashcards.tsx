import { useState } from 'react'
import { ChevronLeft, ChevronRight, RotateCw } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { childComponents } from './mdx-props'
import type { MdxProps } from './mdx-props'

export function Flashcards({ children }: MdxProps) {
  const cards = childComponents(children)
  const [index, setIndex] = useState(0)
  const [answered, setAnswered] = useState(false)
  const card = cards[index]
  if (!card) return null

  function move(offset: number) {
    setIndex((index + offset + cards.length) % cards.length)
    setAnswered(false)
  }

  return (
    <section aria-label="Cartes mémoire" className="grid gap-3 rounded-xl border bg-card p-4 shadow-sm">
      <div className="flex items-center justify-between gap-2 text-sm text-muted-foreground">
        <span>Cartes mémoire</span>
        <span>
          Carte {index + 1} sur {cards.length}
        </span>
      </div>
      <div
        aria-live="polite"
        className="grid min-h-36 place-content-center gap-2 rounded-lg bg-accent/50 p-5 text-center"
      >
        <p className="text-xs font-medium text-accent-foreground">{answered ? 'Réponse' : 'Question'}</p>
        {answered ? card : <p className="text-lg font-semibold">{card.props.front}</p>}
      </div>
      <div className="flex items-center justify-between gap-2">
        <Button
          type="button"
          variant="ghost"
          size="icon"
          aria-label="Carte précédente"
          onClick={() => move(-1)}
        >
          <ChevronLeft aria-hidden="true" />
        </Button>
        <Button type="button" variant="outline" onClick={() => setAnswered(!answered)}>
          <RotateCw aria-hidden="true" />
          {answered ? 'Revoir la question' : 'Retourner la carte'}
        </Button>
        <Button type="button" variant="ghost" size="icon" aria-label="Carte suivante" onClick={() => move(1)}>
          <ChevronRight aria-hidden="true" />
        </Button>
      </div>
    </section>
  )
}

export function Flashcard({ children }: MdxProps<'front'>) {
  return <div>{children}</div>
}
