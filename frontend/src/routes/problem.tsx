import type { ReactNode } from 'react'
import { Link } from '@tanstack/react-router'
import { ArrowLeft } from 'lucide-react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { ApiRequestError, requestErrorMessage } from '@/shared/api/api-client'
import { usePageTitle } from '@/shared/lib/use-page-title'

/** A failed read. An unknown address is final, everything else can be tried again. */
export function ReadProblem({ error, retry }: { error: Error; retry: () => void }) {
  if (error instanceof ApiRequestError && (error.status === 404 || error.status === 400)) {
    return <NotFoundMessage />
  }
  return (
    <Alert variant="destructive">
      <AlertDescription>
        <p>{requestErrorMessage(error)}</p>
        <Button type="button" variant="link" className="h-auto p-0 text-current" onClick={retry}>
          Réessayer
        </Button>
      </AlertDescription>
    </Alert>
  )
}

export function NotFoundMessage() {
  return (
    <DeadEnd title="Page introuvable">Cette adresse n’existe pas, ou la formation a été supprimée.</DeadEnd>
  )
}

export function DeadEnd({ title, children }: { title: string; children: ReactNode }) {
  usePageTitle(title)
  return (
    <div className="grid justify-items-start gap-6">
      <div className="grid gap-1.5">
        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
        <p className="text-muted-foreground">{children}</p>
      </div>
      <Button asChild variant="outline">
        <Link to="/">
          <ArrowLeft aria-hidden="true" />
          Revenir à mes formations
        </Link>
      </Button>
    </div>
  )
}
