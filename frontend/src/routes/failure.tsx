import type { ErrorComponentProps } from '@tanstack/react-router'
import { Button } from '@/components/ui/button'
import { DeadEnd } from './problem'

/** Last resort for a page that could not be shown at all. */
export function FailureRoute({ reset }: ErrorComponentProps) {
  return (
    <main className="mx-auto grid max-w-xl justify-items-start gap-3 px-6 py-16">
      <DeadEnd title="Cette page n’a pas pu s’afficher">
        Le problème vient de l’application. Tes formations ne sont pas touchées.
      </DeadEnd>
      <Button type="button" onClick={reset}>
        Réessayer
      </Button>
    </main>
  )
}
