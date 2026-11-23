import type { TFunction } from 'i18next'

export function briefFieldLabel(field: string, t: TFunction) {
  return field
    .split('.')
    .map((part) => t(`requirements.fields.${part}`, { defaultValue: part }))
    .join(' · ')
}
