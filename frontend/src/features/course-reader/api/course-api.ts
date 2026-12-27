import { createApiClient, requestError, withTimeout } from '@/shared/api/api-client'
import type { Course, MdxCatalog } from '../model/course'

export interface CourseTransport {
  course(courseId: string, signal: AbortSignal): Promise<Course>
  catalog(version: number, signal: AbortSignal): Promise<MdxCatalog>
  /** Counts a lesson whose MDX was refused and that is shown as plain Markdown. */
  recordMarkdownFallback(lessonId: string): Promise<void>
}

export function createApiCourseTransport(baseUrl: string, accessToken: string): CourseTransport {
  const api = createApiClient(baseUrl, accessToken)
  return {
    async course(courseID, signal) {
      const { data, error, response } = await api.GET('/api/courses/{courseID}', {
        params: { path: { courseID } },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status, error)
      return data
    },
    async catalog(version, signal) {
      const { data, error, response } = await api.GET('/api/mdx-catalog/{version}', {
        params: { path: { version } },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status, error)
      return data
    },
    async recordMarkdownFallback(lessonID) {
      const { error, response } = await api.POST('/api/lessons/{lessonID}/markdown-fallbacks', {
        params: { path: { lessonID } },
        signal: withTimeout(),
      })
      if (!response.ok) throw requestError(response.status, error)
    },
  }
}
