import { skipToken, useQuery } from '@tanstack/react-query'
import { retryRead } from '@/shared/api/api-client'
import { courseQueryKeys, mdxCatalogQueryKeys } from '@/shared/api/query-keys'
import type { CourseTransport } from '../api/course-api'

export function useCourse(transport: CourseTransport, courseId: string) {
  return useQuery({
    queryKey: courseQueryKeys.detail(courseId),
    queryFn: ({ signal }) => transport.course(courseId, signal),
    retry: retryRead,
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
