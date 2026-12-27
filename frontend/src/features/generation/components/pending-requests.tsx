import type { ComponentType, ReactNode } from 'react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { requestState } from '../model/request-list'
import type { RequestSummary } from '../model/request-list'
import { DeleteButton } from './delete-button'

export interface RequestLinkProps {
  requestId: string
  children: ReactNode
}

const toneClasses = {
  attention: 'text-warning',
  progress: 'text-info',
  failure: 'text-destructive',
}

export function PendingRequests({
  requests,
  RequestLink,
  remove,
}: {
  requests: RequestSummary[]
  RequestLink: ComponentType<RequestLinkProps>
  remove: (requestId: string) => Promise<void>
}) {
  return (
    <section className="grid gap-3">
      <h2 className="text-sm font-medium text-muted-foreground">En préparation</h2>
      <ul className="grid gap-2.5">
        {requests.map((request) => {
          const { label, tone, action } = requestState(request)
          const name = request.title || 'Nouvelle formation'
          return (
            <li
              key={request.requestId}
              className="flex flex-wrap items-center gap-x-5 gap-y-3 rounded-xl border bg-card px-4.5 py-4"
            >
              <div className="grid min-w-0 flex-[1_1_20rem] gap-1">
                <div className="flex flex-wrap items-center gap-2">
                  <h3 className="text-[0.9375rem] font-semibold">{name}</h3>
                  <Badge variant="outline" className={toneClasses[tone]}>
                    {label}
                  </Badge>
                </div>
                <p className="line-clamp-2 text-sm leading-relaxed wrap-anywhere text-muted-foreground">
                  « {request.initialUserPrompt} »
                </p>
              </div>
              <Button asChild variant={tone === 'attention' ? 'default' : 'outline'}>
                <RequestLink requestId={request.requestId}>
                  {action}
                  <span className="sr-only"> : {name}</span>
                </RequestLink>
              </Button>
              {tone === 'failure' && (
                <DeleteButton
                  name={name}
                  description="La demande sera supprimée. Tu ne pourras pas revenir en arrière."
                  action="Supprimer la demande"
                  remove={() => remove(request.requestId)}
                />
              )}
            </li>
          )
        })}
      </ul>
    </section>
  )
}
