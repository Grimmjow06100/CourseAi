import type { ComponentType, ReactNode } from 'react'
import { X } from 'lucide-react'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { useGenerationRequest } from '../hooks/use-generation'
import type { GenerationTransport } from '../hooks/use-generation'
import { cancellableStages, requestStage, requestTitle } from '../model/generation'
import type { GenerationStatus, RequestStage } from '../model/generation'
import { BriefReview } from './brief-review'
import { LearnerMessage, RequestAlert, Waiting } from './messages'
import { QuestionnaireForm } from './questionnaire-form'
import { Steps } from './steps'
import { TrackingView } from './tracking-view'
import type { CourseLinkProps } from './tracking-view'

interface RequestViewProps {
  transport: GenerationTransport
  requestId: string
  CourseLink: ComponentType<CourseLinkProps>
  /** Starts another request, once this one is closed. */
  newRequest: ReactNode
  /** Replaces the default alert when the request itself cannot be read. */
  problem?: (error: Error, retry: () => void) => ReactNode
}

export function RequestView({ transport, requestId, CourseLink, newRequest, problem }: RequestViewProps) {
  const request = useGenerationRequest(transport, requestId)
  const { status, submit, confirm, cancel } = request
  const retry = () => void status.refetch()

  if (!status.data) {
    if (!status.error) return <Waiting>Chargement de la demande…</Waiting>
    return problem ? problem(status.error, retry) : <RequestAlert error={status.error} retry={retry} />
  }

  const stage = requestStage(status.data)
  if (stage === 'tracking') {
    return <TrackingView transport={transport} requestId={requestId} CourseLink={CourseLink} />
  }

  const busy = submit.isPending || confirm.isPending || cancel.isPending
  return (
    <div className="grid gap-6">
      <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-3">
        <h1 className="text-2xl font-semibold tracking-tight">{requestTitle(status.data)}</h1>
        {cancellableStages.has(stage) && <CancelButton disabled={busy} cancel={() => cancel.mutate()} />}
      </div>
      <Steps current={stage === 'brief' ? 2 : 1} />
      {cancel.error && cancellableStages.has(stage) && <RequestAlert error={cancel.error} />}
      {status.error && <RequestAlert error={status.error} retry={retry} />}
      {stage !== 'brief' && <LearnerMessage>{status.data.initialUserPrompt}</LearnerMessage>}
      <Stage stage={stage} status={status.data} request={request} busy={busy} newRequest={newRequest} />
    </div>
  )
}

function Stage({
  stage,
  status,
  request: { submit, confirm },
  busy,
  newRequest,
}: {
  stage: Exclude<RequestStage, 'tracking'>
  status: GenerationStatus
  request: ReturnType<typeof useGenerationRequest>
  busy: boolean
  newRequest: ReactNode
}) {
  const { requirements, analysis } = status
  switch (stage) {
    case 'analysis':
      return <Waiting>J’analyse ta demande et prépare la suite…</Waiting>
    case 'finalizing':
      return <Waiting>Merci. Je finalise ton brief…</Waiting>
    case 'questions':
      return requirements.questionnaire ? (
        <>
          <QuestionnaireForm
            key={requirements.version}
            questionnaire={requirements.questionnaire}
            busy={busy}
            submit={(answers) => submit.mutate({ requirementsVersion: requirements.version, answers })}
          />
          {submit.error && <RequestAlert error={submit.error} />}
        </>
      ) : null
    case 'brief':
      return (
        <>
          <BriefReview
            key={requirements.version}
            requirements={requirements}
            warning={analysis?.warningMessage ?? null}
            busy={busy}
            confirm={(overrides) => confirm.mutate({ requirementsVersion: requirements.version, overrides })}
          />
          {confirm.error && <RequestAlert error={confirm.error} />}
        </>
      )
    case 'out-of-scope':
      return (
        <ClosedRequest title="Cette demande est hors périmètre." newRequest={newRequest}>
          {analysis?.outOfScopeReason ?? 'Essaie un sujet de formation lié à l’informatique.'}
        </ClosedRequest>
      )
    case 'cancelled':
      return (
        <ClosedRequest title="La demande est annulée." newRequest={newRequest}>
          Tu peux en créer une autre quand tu veux.
        </ClosedRequest>
      )
  }
}

function ClosedRequest({
  title,
  newRequest,
  children,
}: {
  title: string
  newRequest: ReactNode
  children: ReactNode
}) {
  return (
    <div className="grid justify-items-start gap-4">
      <div role="status" className="grid gap-1 text-[0.9375rem] leading-relaxed">
        <p className="font-semibold">{title}</p>
        <p className="text-muted-foreground">{children}</p>
      </div>
      {newRequest}
    </div>
  )
}

function CancelButton({ disabled, cancel }: { disabled: boolean; cancel: () => void }) {
  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button
          type="button"
          variant="ghost"
          className="-ml-3 text-muted-foreground sm:ml-0"
          disabled={disabled}
        >
          <X aria-hidden="true" />
          Annuler la demande
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogTitle>Annuler cette demande ?</AlertDialogTitle>
        <AlertDialogDescription>
          Tu ne pourras pas la reprendre. Il faudra en créer une nouvelle.
        </AlertDialogDescription>
        <AlertDialogFooter>
          <AlertDialogCancel>Continuer la demande</AlertDialogCancel>
          <AlertDialogAction onClick={cancel}>Annuler la demande</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
