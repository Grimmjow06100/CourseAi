import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'
import { RefreshCw } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Toaster } from '@/components/ui/sonner'
import { useGenerationTracking } from '@/features/generation/tracking-api'
import { useGenerationStatus } from '@/features/generation/api'
import { isGenerationActive } from '@/features/generation/requirements-state'
import { RequirementsPanel } from '@/features/generation/requirements-panel'
import { GenerationWorkflowStatus } from '@/features/generation/generation-workflow-status'
import { GenerationTracker } from '@/features/generation/generation-tracker'
import { getErrorMessage } from '@/shared/api/error-message'
import { ApiErrorNotice } from '@/shared/ui/api-error-notice'
import { ErrorState, LoadingState } from '@/shared/ui/feedback'
import { PageHeader } from '@/shared/ui/page'

function GenerationDetailPage() {
  const { requestId } = Route.useParams()
  const { tab } = Route.useSearch()
  const navigate = Route.useNavigate()
  const { t, i18n } = useTranslation()
  const query = useGenerationStatus(requestId)
  const active = isGenerationActive(query.data)
  const tracking = useGenerationTracking(requestId, { enabled: Boolean(query.data), poll: active })
  if (query.isPending) return <LoadingState label={t('common.loading')} />
  if (!query.data)
    return (
      <ErrorState
        title={t('errors.generic')}
        description={getErrorMessage(query.error, t)}
        onRetry={() => void query.refetch()}
      />
    )
  const status = query.data
  const snapshot =
    tracking.data?.pipelineStatus === status.pipelineStatus &&
    tracking.data.generationAttempt === status.generationAttempt
      ? tracking.data
      : undefined
  const functionalStop = ['out_of_scope', 'exhausted', 'cancelled'].includes(status.requirements.status)
  return (
    <div>
      <PageHeader
        title={status.requirements.draftBrief.title || t('generation.trackingTitle')}
        description={t(
          active
            ? 'generation.trackingSubtitle'
            : status.actionRequired
              ? 'requirements.actionNote'
              : 'requirements.settledNote',
        )}
      />
      <div className="mb-5 flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
        <span>
          {t(active ? 'tracking.live' : 'tracking.paused')} ·{' '}
          {t('tracking.checked', { time: new Date(query.dataUpdatedAt).toLocaleTimeString(i18n.language) })}
        </span>
        <Button
          variant="ghost"
          size="sm"
          disabled={query.isFetching || tracking.isFetching}
          onClick={() => void Promise.all([query.refetch(), tracking.refetch()])}
        >
          <RefreshCw className="size-3.5" aria-hidden="true" />
          {t('tracking.check')}
        </Button>
      </div>
      <ApiErrorNotice error={query.error} onRetry={() => void query.refetch()} />
      <GenerationWorkflowStatus status={status} tracking={snapshot} />
      <div className="space-y-7">
        {(status.analysis ?? status.actionRequired ?? status.confirmedBrief) && (
          <RequirementsPanel status={status} />
        )}
        <ApiErrorNotice error={tracking.error} onRetry={() => void tracking.refetch()} />
        {snapshot && !functionalStop && (
          <GenerationTracker
            snapshot={snapshot}
            allowRetry={!functionalStop}
            poll={active}
            tab={tab ?? 'modules'}
            onTabChange={(tab) => void navigate({ search: { tab }, replace: true })}
          />
        )}
      </div>
      <Toaster position="top-right" closeButton />
    </div>
  )
}

export const Route = createFileRoute('/_authenticated/generations/$requestId')({
  validateSearch: z.object({ tab: z.enum(['modules', 'operations', 'history']).optional().catch(undefined) }),
  component: GenerationDetailPage,
})
