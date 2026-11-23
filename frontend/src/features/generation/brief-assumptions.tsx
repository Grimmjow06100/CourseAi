import { useTranslation } from 'react-i18next'
import type { Requirements } from '@/shared/api/types'
import { briefFieldLabel } from './brief-fields'
export function BriefAssumptions({ assumptions }: { assumptions: Requirements['assumptions'] }) {
  const { t } = useTranslation()
  if (!assumptions.length) return null
  return (
    <section className="space-y-2">
      <h3 className="font-medium">{t('requirements.assumptions')}</h3>
      <ul className="space-y-2 text-sm">
        {assumptions.map((a, index) => (
          <li key={`${a.field}-${index}`} className="border-l-2 pl-3">
            <p>
              {briefFieldLabel(a.field, t)} : {a.value}
            </p>
            <p className="text-muted-foreground">{a.reason}</p>
            <p className="text-xs text-muted-foreground">
              {t(a.acceptedByUser ? 'requirements.accepted' : 'requirements.assumed')}
            </p>
          </li>
        ))}
      </ul>
    </section>
  )
}
