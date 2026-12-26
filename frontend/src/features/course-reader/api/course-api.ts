import { createApiClient, requestError, withTimeout } from '@/shared/api/api-client'
import type { Course, MdxCatalog } from '../model/course'

export interface CourseTransport {
  course(courseId: string, signal: AbortSignal): Promise<Course>
  catalog(version: number, signal: AbortSignal): Promise<MdxCatalog>
}

export function createApiCourseTransport(baseUrl: string, accessToken: string): CourseTransport {
  const api = createApiClient(baseUrl, accessToken)
  return {
    async course(courseID, signal) {
      const { data, response } = await api.GET('/api/courses/{courseID}', {
        params: { path: { courseID } },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status)
      return data
    },
    async catalog(version, signal) {
      const { data, response } = await api.GET('/api/mdx-catalog/{version}', {
        params: { path: { version } },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status)
      return data
    },
  }
}
