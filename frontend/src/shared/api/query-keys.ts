import type { components } from './schema.gen'

type Schemas = components['schemas']
type RequestId = Schemas['GenerationStatusResponse']['requestId']
type CourseId = Schemas['CourseResponse']['id']
type QuizId = Schemas['QuizResponse']['id']
type CatalogVersion = Schemas['MdxCatalogResponse']['version']

export const generationQueryKeys = {
  status: (requestId: RequestId | null) => ['generation', requestId, 'status'] as const,
  result: (requestId: RequestId | null) => ['generation', requestId, 'result'] as const,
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
