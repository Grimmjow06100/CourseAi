import { z } from 'zod'
import type { components, operations } from '@/shared/api/schema.gen'

export type CourseSummary = components['schemas']['CourseSummaryResponse']
export type CoursePage = components['schemas']['CoursePageResponse']
export type CourseQuery = NonNullable<operations['listCourses']['parameters']['query']>

const pageSize = 10

const sorts = {
  recent: { orderBy: 'created_at', orderDirection: 'desc' },
  updated: { orderBy: 'updated_at', orderDirection: 'desc' },
  title: { orderBy: 'title', orderDirection: 'asc' },
} as const satisfies Record<string, CourseQuery>

/** The view kept in the address. A value that makes no sense is ignored. */
export const courseView = z.object({
  // The router reads `?search=12` as a number.
  search: z
    .union([z.string(), z.number().transform(String)])
    .optional()
    .catch(undefined),
  status: z.enum(['completed', 'partial']).optional().catch(undefined),
  sort: z.enum(['updated', 'title']).optional().catch(undefined),
  page: z.number().int().min(2).optional().catch(undefined),
})

export type CourseView = z.infer<typeof courseView>

export function courseQuery({ search, status, sort, page = 1 }: CourseView): CourseQuery {
  return {
    ...sorts[sort ?? 'recent'],
    ...(search && { search }),
    ...(status && { status }),
    page,
    pageSize,
  }
}

export function isFiltered({ search, status }: CourseView) {
  return Boolean(search) || status !== undefined
}

/** A course being written is already shown with the requests, except in the answer to a search. */
export function visibleCourses(courses: CourseSummary[], pendingRequestIds: ReadonlySet<string>) {
  return courses.filter((course) => !pendingRequestIds.has(course.requestId))
}

export function courseLabel({ status }: CourseSummary) {
  switch (status) {
    case 'lessons_generating':
    case 'content_generating':
      return 'En cours d’écriture'
    case 'partial':
      return 'Partielle'
    case 'failed':
      return 'Interrompue'
    case 'completed':
      return undefined
  }
}

export function progressText(percent: number) {
  if (percent >= 100) return 'Terminée'
  return percent > 0 ? `${percent} %` : 'Pas commencée'
}
