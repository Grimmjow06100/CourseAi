import { useTranslation } from 'react-i18next'
import type { Requirements } from '@/shared/api/types'
import { briefFieldLabel } from './brief-fields'
export function BriefConflicts({ conflicts }: { conflicts: Requirements['conflicts'] }) {
  const { t } = useTranslation()
  if (!conflicts.length) return null
  return (
    <section className="space-y-2">
      <h3 className="font-medium">{t('requirements.conflicts')}</h3>
      <ul className="space-y-2 text-sm">
        {conflicts.map((c, index) => (
          <li key={index} className="border-l-2 border-warning pl-3">
            <p>{c.message}</p>
            <p className="text-muted-foreground">
              {c.fields.map((field) => briefFieldLabel(field, t)).join(', ')} ·{' '}
              {t(c.resolved ? 'requirements.resolved' : 'requirements.unresolved')}
            </p>
          </li>
        ))}
      </ul>
    </section>
  )
}
