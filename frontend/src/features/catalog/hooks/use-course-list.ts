import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { retryRead } from '@/shared/api/api-client'
import { courseQueryKeys } from '@/shared/api/query-keys'
import type { CatalogTransport } from '../api/catalog-api'
import { courseQuery } from '../model/course-list'
import type { CourseView } from '../model/course-list'

export function useCourseList(transport: CatalogTransport, view: CourseView) {
  const query = courseQuery(view)
  return useQuery({
    queryKey: courseQueryKeys.list(query),
    queryFn: ({ signal }) => transport.list(query, signal),
    retry: retryRead,
    placeholderData: keepPreviousData,
  })
}
