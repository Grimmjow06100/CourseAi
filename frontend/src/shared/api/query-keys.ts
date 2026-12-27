import type { components } from './schema.gen'

type Schemas = components['schemas']
type RequestId = Schemas['GenerationStatusResponse']['requestId']
type CourseId = Schemas['CourseResponse']['id']
type QuizId = Schemas['QuizResponse']['id']
type CatalogVersion = Schemas['MdxCatalogResponse']['version']

export const generationQueryKeys = {
  request: (requestId: RequestId) => ['generation', requestId] as const,
  status: (requestId: RequestId) => ['generation', requestId, 'status'] as const,
  tracking: (requestId: RequestId) => ['generation', requestId, 'tracking'] as const,
}

export const courseQueryKeys = {
  detail: (courseId: CourseId) => ['course', courseId] as const,
}

export const quizQueryKeys = {
  detail: (quizId: QuizId) => ['quiz', quizId] as const,
}

export const mdxCatalogQueryKeys = {
  version: (version: CatalogVersion | undefined) => ['mdx-catalog', version] as const,
}
