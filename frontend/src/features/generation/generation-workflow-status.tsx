import { useTranslation } from 'react-i18next'
import { Link } from '@tanstack/react-router'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import type { GenerationStatus, GenerationTracking } from '@/shared/api/types'
import { OperationStatus } from './tracking-operation'

export function GenerationWorkflowStatus({
  status,
  tracking,
}: {
  status: GenerationStatus
  tracking?: GenerationTracking | undefined
}) {
  const { t } = useTranslation()
  const collection = status.requirements.status
  const state =
    collection === 'out_of_scope'
      ? 'outOfScope'
      : collection === 'exhausted'
        ? 'exhausted'
        : collection === 'cancelled'
          ? 'cancelled'
          : status.actionRequired?.type === 'confirm_requirements'
            ? 'ready'
            : status.actionRequired?.type === 'submit_requirements_answers'
              ? 'awaiting'
              : status.pipelineStatus === 'failed' || collection === 'failed'
                ? 'failed'
                : status.pipelineStatus === 'partial'
                  ? 'partial'
                  : status.pipelineStatus === 'completed'
                    ? 'completed'
                    : collection === 'collecting'
                      ? status.analysis !== null
                        ? 'analyzingAnswers'
                        : 'analyzing'
                      : 'generating'
  const active =
    tracking?.operations.filter((op) => ['running', 'retry_scheduled', 'queued'].includes(op.status)) ?? []
  const outcomeMessage =
    collection === 'exhausted'
      ? t(`requirements.stopReasons.${status.requirements.stopReason}`, {
          defaultValue: t('requirements.exhaustedNote'),
        })
      : collection === 'out_of_scope'
        ? (status.analysis?.outOfScopeReason ?? t('requirements.outOfScopeNote'))
        : collection === 'cancelled'
          ? t('requirements.cancelledNote')
          : status.failureMessage
  return (
    <section className="mb-6 space-y-4" aria-label={t('requirements.workflow')}>
      <div className="flex flex-wrap items-center gap-3">
        <OperationStatus status={status.pipelineStatus} />
        <p role="status" className="text-sm font-medium">
          {t(`requirements.states.${state}`)}
        </p>
      </div>
      {status.currentStep && (
        <p className="text-sm text-muted-foreground">
          {t('requirements.currentStep')} :{' '}
          {t(`requirements.steps.${status.currentStep}`, { defaultValue: status.currentStep })}
        </p>
      )}
      {active.length > 0 && (
        <div className="space-y-2">
          <p className="text-sm font-medium">{t('requirements.activeJobs')}</p>
          <ul className="space-y-2">
            {active.slice(0, 5).map((op) => (
              <li key={op.id} className="flex flex-wrap gap-2 text-sm">
                <span>{t(`tracking.kind.${op.kind}`)}</span>
                <OperationStatus status={op.status} />
                {op.status === 'retry_scheduled' && (
                  <span className="text-muted-foreground">{t('requirements.retryScheduled')}</span>
                )}
              </li>
            ))}
          </ul>
          {active.length > 5 && (
            <p className="text-sm text-muted-foreground">
              {t('requirements.otherJobs', { count: active.length - 5 })}
            </p>
          )}
        </div>
      )}
      {(collection === 'out_of_scope' ||
        collection === 'exhausted' ||
        collection === 'cancelled' ||
        status.failureMessage) && (
        <Alert>
          <AlertTitle>{t(`requirements.states.${state}`)}</AlertTitle>
          <AlertDescription>
            {outcomeMessage}
            {['out_of_scope', 'exhausted', 'cancelled'].includes(collection) && (
              <Button asChild variant="outline" className="mt-3 w-fit">
                <Link to="/generate">{t('requirements.newRequest')}</Link>
              </Button>
            )}
          </AlertDescription>
        </Alert>
      )}
    </section>
  )
}
