import { createApiClient, requestError, withTimeout } from '@/shared/api/api-client'
import type { CoursePage, CourseQuery } from '../model/course-list'

export interface CatalogTransport {
  list(query: CourseQuery, signal: AbortSignal): Promise<CoursePage>
  /** Also deletes the request, the lessons, the quizzes and the progress. */
  remove(courseId: string): Promise<void>
}

export function createApiCatalogTransport(baseUrl: string, accessToken: string): CatalogTransport {
  const api = createApiClient(baseUrl, accessToken)
  return {
    async list(query, signal) {
      const { data, error, response } = await api.GET('/api/courses', {
        params: { query },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status, error)
      return data
    },
    async remove(courseID) {
      const { error, response } = await api.DELETE('/api/courses/{courseID}', {
        params: { path: { courseID } },
        signal: withTimeout(),
      })
      if (!response.ok) throw requestError(response.status, error)
    },
  }
}
