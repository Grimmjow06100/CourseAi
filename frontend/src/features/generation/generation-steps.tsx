import { Check, LoaderCircle, CircleDashed } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import type { GenerationTracking } from '@/shared/api/types'
import { OperationStatus } from './tracking-operation'

export function GenerationSteps({ phases }: { phases: GenerationTracking['phases'] }) {
  const { t } = useTranslation()
  return (
    <section aria-label={t('tracking.pipeline')}>
      <h2 className="mb-4 text-base font-semibold">{t('tracking.pipeline')}</h2>
      <ol className="grid gap-2 sm:grid-cols-2 xl:grid-cols-5">
        {phases.map((phase, index) => (
          <li key={phase.kind} className="flex gap-3 rounded-lg border p-3">
            <span className="mt-0.5 text-muted-foreground" aria-hidden="true">
              {phase.status === 'completed' ? (
                <Check className="size-4 text-success" />
              ) : phase.status === 'running' ? (
                <LoaderCircle className="size-4 animate-spin" />
              ) : (
                <CircleDashed className="size-4" />
              )}
            </span>
            <div className="flex min-w-0 flex-1 items-center justify-between gap-2 sm:block sm:space-y-2">
              <p className="text-xs font-medium">
                {index + 1}. {t(`tracking.kind.${phase.kind}`)}
              </p>
              <OperationStatus status={phase.status} />
            </div>
          </li>
        ))}
      </ol>
    </section>
  )
}
