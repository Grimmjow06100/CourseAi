import type { ReactNode } from 'react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { requestErrorMessage } from '@/shared/api/api-client'

/** The assistant writes on the page. Only the learner gets a bubble. */
export function LearnerMessage({ children }: { children: ReactNode }) {
  return (
    <div className="flex justify-end pl-10">
      <p className="max-w-xl rounded-xl bg-muted px-3.5 py-2.5 text-[0.9375rem] leading-relaxed wrap-anywhere whitespace-pre-wrap">
        <span className="sr-only">Toi : </span>
        {children}
      </p>
    </div>
  )
}

export function Waiting({ children }: { children: ReactNode }) {
  return (
    <p role="status" className="flex items-center gap-2.5 text-[0.9375rem]">
      <span aria-hidden="true" className="size-2 flex-none rounded-full bg-brand motion-safe:animate-pulse" />
      {children}
    </p>
  )
}

export function RequestAlert({ error, retry }: { error: Error; retry?: () => void }) {
  return (
    <Alert variant="destructive">
      <AlertDescription>
        <p>{requestErrorMessage(error)}</p>
        {retry && (
          <Button type="button" variant="link" className="h-auto p-0 text-current" onClick={retry}>
            Réessayer
          </Button>
        )}
      </AlertDescription>
    </Alert>
  )
}
