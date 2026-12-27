import { skipToken, useQuery } from '@tanstack/react-query'
import { retryRead } from '@/shared/api/api-client'
import { courseQueryKeys, mdxCatalogQueryKeys } from '@/shared/api/query-keys'
import type { CourseTransport } from '../api/course-api'
import { isGenerating } from '../model/course'

const generatingInterval = 15_000
/** A course comes with every lesson, so moving between its pages must not read it again. */
const courseFreshness = 60_000

export function useCourse(transport: CourseTransport, courseId: string) {
  return useQuery({
    queryKey: courseQueryKeys.detail(courseId),
    queryFn: ({ signal }) => transport.course(courseId, signal),
    retry: retryRead,
    staleTime: courseFreshness,
    // Lessons become readable one by one while the others are being written.
    refetchInterval: ({ state }) =>
      state.status !== 'error' && state.data && isGenerating(state.data) ? generatingInterval : false,
  })
}

/** A catalogue version never changes, so it is read once. */
export function useMdxCatalog(transport: CourseTransport, version: number | undefined) {
  return useQuery({
    queryKey: mdxCatalogQueryKeys.version(version),
    queryFn: version === undefined ? skipToken : ({ signal }) => transport.catalog(version, signal),
    retry: retryRead,
    staleTime: Infinity,
  })
}
