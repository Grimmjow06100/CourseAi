import type { components } from '@/shared/api/schema.gen'

type Level = components['schemas']['Level']

export const levelLabels = {
  beginner: 'Débutant',
  intermediate: 'Intermédiaire',
  advanced: 'Avancé',
  expert: 'Expert',
} as const

export const languageLabels = { fr: 'Français', en: 'Anglais' } as const

export function levelRange(current: Level, target: Level) {
  if (target === 'unknown') return current === 'unknown' ? undefined : levelLabels[current]
  if (current === 'unknown' || current === target) return levelLabels[target]
  return `${levelLabels[current]} vers ${levelLabels[target].toLowerCase()}`
}
