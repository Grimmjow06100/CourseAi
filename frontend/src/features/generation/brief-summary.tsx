import { briefFieldLabel } from './brief-fields'
import { useTranslation } from 'react-i18next'
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from '@/components/ui/accordion'
import type { TargetBrief } from '@/shared/api/types'

function BriefValue({ value, field = '' }: { value: unknown; field?: string }) {
  const { t, i18n } = useTranslation()
  if (value === null || value === undefined || value === '' || (Array.isArray(value) && !value.length))
    return <span className="text-muted-foreground">{t('requirements.unspecified')}</span>
  if (typeof value === 'boolean') return <>{t(value ? 'requirements.yes' : 'requirements.no')}</>
  if (Array.isArray(value))
    return (
      <ul className="space-y-1">
        {value.map((item: unknown, index) => (
          <li key={index}>
            <BriefValue value={item} />
          </li>
        ))}
      </ul>
    )
  if (typeof value === 'object')
    return (
      <dl className="space-y-2">
        {Object.entries(value as Record<string, unknown>).map(([key, entry]) => (
          <div key={key}>
            <dt className="text-xs text-muted-foreground">{briefFieldLabel(key, t)}</dt>
            <dd className="mt-1">
              <BriefValue value={entry} field={key} />
            </dd>
          </div>
        ))}
      </dl>
    )
  if (typeof value === 'number')
    return <>{field.endsWith('Minutes') ? t('requirements.minutes', { count: value }) : value}</>
  if (
    typeof value === 'string' &&
    ['deadline', 'referenceDate', 'confirmedAt'].includes(field) &&
    !Number.isNaN(Date.parse(value))
  )
    return <>{new Date(value).toLocaleDateString(i18n.language)}</>
  return typeof value === 'string' ? <>{t(`requirements.values.${value}`, { defaultValue: value })}</> : null
}

const groups: { id: string; fields: (keyof TargetBrief)[] }[] = [
  {
    id: 'objectives',
    fields: ['subject', 'language', 'currentLevel', 'targetLevel', 'primaryGoal', 'goals', 'secondaryGoals'],
  },
  {
    id: 'audience',
    fields: [
      'targetAudience',
      'targetRole',
      'professionalContext',
      'useCase',
      'priorExperience',
      'prerequisites',
    ],
  },
  { id: 'scope', fields: ['scope'] },
  { id: 'schedule', fields: ['schedule'] },
  { id: 'pedagogy', fields: ['pedagogy'] },
  { id: 'environment', fields: ['environment'] },
  { id: 'assessment', fields: ['assessment'] },
  { id: 'finalProject', fields: ['finalProject'] },
  { id: 'constraints', fields: ['constraints'] },
  { id: 'freshness', fields: ['freshness'] },
]

export function BriefSummary({ brief }: { brief: TargetBrief }) {
  const { t } = useTranslation()
  return (
    <section aria-label={t('requirements.brief')} className="space-y-3">
      <h2 className="text-lg font-semibold">{t('requirements.brief')}</h2>
      {brief.title && <p className="font-medium break-words">{brief.title}</p>}
      {brief.synopsis && <p className="text-sm text-muted-foreground break-words">{brief.synopsis}</p>}
      <Accordion type="multiple" defaultValue={['objectives']}>
        {groups.map((group) => (
          <AccordionItem key={group.id} value={group.id}>
            <AccordionTrigger>{t(`requirements.groups.${group.id}`)}</AccordionTrigger>
            <AccordionContent>
              <dl className="grid gap-4 sm:grid-cols-2">
                {group.fields.map((field) => (
                  <div key={field} className="min-w-0 break-words">
                    <dt className="text-xs font-medium text-muted-foreground">{briefFieldLabel(field, t)}</dt>
                    <dd className="mt-1 text-sm">
                      <BriefValue value={brief[field]} />
                    </dd>
                  </div>
                ))}
              </dl>
            </AccordionContent>
          </AccordionItem>
        ))}
      </Accordion>
    </section>
  )
}
