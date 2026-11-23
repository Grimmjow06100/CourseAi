import { useTranslation } from 'react-i18next'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Card, CardContent } from '@/components/ui/card'
import type { GenerationStatus } from '@/shared/api/types'
import { ApiError } from '@/shared/api/errors'
import { ApiErrorNotice } from '@/shared/ui/api-error-notice'
import { useRequirementsActions } from './requirements-api'
import { BriefSummary } from './brief-summary'
import { briefFieldLabel } from './brief-fields'
import { BriefAssumptions } from './brief-assumptions'
import { BriefConflicts } from './brief-conflicts'
import { RequirementsQuestionnaire } from './requirements-questionnaire'
import { RequirementsConfirmation } from './requirements-confirmation'

export function RequirementsPanel({ status }: { status: GenerationStatus }) {
  const { t } = useTranslation()
  const { answers, confirmation } = useRequirementsActions(status.requestId)
  const requirements = status.requirements
  const questionnaire = requirements.currentQuestionnaire
  const error = answers.error ?? confirmation.error
  const pending = answers.isPending || confirmation.isPending
  return (
    <Card className="shadow-none">
      <CardContent className="space-y-6 pt-6">
        <BriefSummary brief={status.confirmedBrief ?? requirements.draftBrief} />
        {requirements.missingRequiredFields.length > 0 && (
          <section>
            <h3 className="mb-2 font-medium">{t('requirements.missing')}</h3>
            <ul className="list-inside list-disc text-sm text-muted-foreground">
              {requirements.missingRequiredFields.map((field) => (
                <li key={field}>{briefFieldLabel(field, t)}</li>
              ))}
            </ul>
          </section>
        )}
        <BriefAssumptions assumptions={requirements.assumptions} />
        <BriefConflicts conflicts={requirements.conflicts} />
        {status.analysis?.warningMessage && (
          <Alert>
            <AlertDescription>{status.analysis.warningMessage}</AlertDescription>
          </Alert>
        )}
        {status.actionRequired?.type === 'submit_requirements_answers' && questionnaire && (
          <RequirementsQuestionnaire
            key={`${questionnaire.roundId}:${requirements.version}`}
            questionnaire={questionnaire}
            version={requirements.version}
            pending={pending}
            onSubmit={(body) => {
              confirmation.reset()
              return answers.mutateAsync(body)
            }}
          />
        )}
        {status.actionRequired?.type === 'confirm_requirements' && (
          <RequirementsConfirmation
            version={requirements.version}
            pending={pending}
            onConfirm={() => {
              answers.reset()
              confirmation.mutate({ requirementsVersion: requirements.version })
            }}
          />
        )}
        {error instanceof ApiError && error.status === 409 ? (
          <p role="alert" className="text-sm text-destructive">
            {t('requirements.stale')}
          </p>
        ) : (
          <ApiErrorNotice error={error} />
        )}
      </CardContent>
    </Card>
  )
}
