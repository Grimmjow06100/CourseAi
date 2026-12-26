import type { Brief, BriefOverride } from './generation-transport'

type Technology = Brief['scope']['requiredTechnologies'][number]
type EvidenceSource = Brief['resolution']['evidence'][number]['source']

/** The brief fields a learner may correct. Everything written by the model stays read-only. */
export interface BriefEdits {
  currentLevel: Brief['currentLevel']
  targetLevel: Brief['targetLevel']
  language: Brief['language']
  depth: Brief['scope']['depth']
  requiredTechnologies: Technology[]
  forbiddenTechnologies: string[]
}

export const levelLabels = {
  beginner: 'Débutant',
  intermediate: 'Intermédiaire',
  advanced: 'Avancé',
  expert: 'Expert',
} as const

export const languageLabels = { fr: 'Français', en: 'Anglais' } as const

export const depthLabels = {
  overview: 'Vue d’ensemble',
  practical: 'Pratique',
  professional: 'Professionnel',
  advanced: 'Expertise',
} as const

const sourceLabels: Record<EvidenceSource, string> = {
  explicit: 'dans ton message',
  inferred: 'déduit de ton message',
  clarification: 'ta réponse',
  default: 'hypothèse',
  user_edit: 'modifié par toi',
}

const technologyLimit = 20
const technologyLength = 100

export function sourceLabel(brief: Brief, fieldPath: string) {
  const source = brief.resolution.evidence.find((entry) => entry.fieldPath === fieldPath)?.source
  return source && sourceLabels[source]
}

export function briefEdits(brief: Brief): BriefEdits {
  const { depth, requiredTechnologies, forbiddenTechnologies } = brief.scope
  const { currentLevel, targetLevel, language } = brief
  return { currentLevel, targetLevel, language, depth, requiredTechnologies, forbiddenTechnologies }
}

/** Only the corrected fields are sent: the others keep their origin. */
export function briefOverrides(brief: Brief, edits: BriefEdits): BriefOverride[] {
  const initial = briefEdits(brief)
  const candidates: [BriefOverride['fieldPath'], keyof BriefEdits][] = [
    ['currentLevel', 'currentLevel'],
    ['targetLevel', 'targetLevel'],
    ['language', 'language'],
    ['scope.depth', 'depth'],
    ['scope.requiredTechnologies', 'requiredTechnologies'],
    ['scope.forbiddenTechnologies', 'forbiddenTechnologies'],
  ]
  return candidates
    .filter(([, key]) => JSON.stringify(initial[key]) !== JSON.stringify(edits[key]))
    .map(([fieldPath, key]) => ({ fieldPath, value: edits[key] }))
}

export function levelsAreOrdered(current: string, target: string) {
  const levels = Object.keys(levelLabels)
  const from = levels.indexOf(current)
  const to = levels.indexOf(target)
  return from < 0 || to < 0 || from <= to
}

export function technologyError(edits: BriefEdits, list: 'required' | 'forbidden', name: string) {
  const known = [...edits.requiredTechnologies.map((item) => item.name), ...edits.forbiddenTechnologies]
  const size = (list === 'required' ? edits.requiredTechnologies : edits.forbiddenTechnologies).length
  if (!name) return 'Indique le nom d’une technologie.'
  if (name.length > technologyLength) return `Le nom doit faire ${technologyLength} caractères maximum.`
  if (size >= technologyLimit) return `La liste est limitée à ${technologyLimit} technologies.`
  if (known.some((item) => item.toLowerCase() === name.toLowerCase())) {
    return 'Cette technologie est déjà exigée ou exclue.'
  }
  return undefined
}
