import type { components } from '@/shared/api/schema.gen'

type Schemas = components['schemas']

export type Course = Schemas['CourseResponse']
export type Module = Schemas['ModuleResponse']
export type Lesson = Schemas['LessonResponse']
export type QuizState = Schemas['QuizStateResponse']
export type MdxCatalog = Schemas['MdxCatalogResponse']

export function durationText(minutes: number) {
  if (minutes < 60) return `${minutes} min`
  const rest = minutes % 60
  return `${Math.floor(minutes / 60)} h${rest ? ` ${String(rest).padStart(2, '0')}` : ''}`
}
