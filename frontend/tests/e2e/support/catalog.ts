import type { Page } from '@playwright/test'
import type { components } from '../../../src/shared/api/schema.gen'
import { app } from './session'

type Schemas = components['schemas']
type Course = Schemas['CourseSummaryResponse']
type Request = Schemas['GenerationSummaryResponse']

const at = '2026-12-20T09:00:00Z'

export function courseSummary(id: number, title: string, change: Partial<Course> = {}): Course {
  const suffix = String(id).padStart(12, '0')
  return {
    id: `c1000000-0000-4000-8000-${suffix}`,
    requestId: `e1000000-0000-4000-8000-${suffix}`,
    language: 'fr',
    status: 'completed',
    title,
    synopsis: `Synopsis : ${title}`,
    currentLevel: 'beginner',
    targetLevel: 'intermediate',
    progressPercent: 0,
    createdAt: at,
    updatedAt: at,
    ...change,
  }
}

export function requestSummary(id: number, prompt: string, change: Partial<Request> = {}): Request {
  return {
    requestId: `e1000000-0000-4000-8000-${String(id).padStart(12, '0')}`,
    generationAttempt: 1,
    contentComplete: false,
    failureCode: null,
    courseId: null,
    initialUserPrompt: prompt,
    title: '',
    pipelineStatus: 'running',
    requirementsStatus: 'analyzing',
    courseStatus: null,
    currentStep: null,
    isOutOfScope: false,
    requiresUserAction: false,
    failureMessage: null,
    createdAt: at,
    updatedAt: at,
    ...change,
  }
}

/** Filters, sorts, pages and deletes like the API. The returned object is what it stores. */
export async function mockCatalog(page: Page, courses: Course[] = [], requests: Request[] = []) {
  const server = { courses, requests, deleteStatus: 204 }
  await page.route(`${app}/api/generations?**`, (route) =>
    route.fulfill({ json: pageOf(server.requests, 1, 100) }),
  )
  await page.route(`${app}/api/courses?**`, (route) => {
    const query = new URL(route.request().url()).searchParams
    const search = query.get('search')?.toLowerCase() ?? ''
    const status = query.get('status')
    const found = server.courses.filter(
      (course) => course.title.toLowerCase().includes(search) && (!status || course.status === status),
    )
    if (query.get('orderBy') === 'title') found.sort((a, b) => a.title.localeCompare(b.title))
    return route.fulfill({ json: pageOf(found, Number(query.get('page')), Number(query.get('pageSize'))) })
  })
  await page.route(`${app}/api/courses/*`, async (route) => {
    if (route.request().method() !== 'DELETE') return route.fallback()
    if (server.deleteStatus === 204) {
      server.courses = server.courses.filter((course) => !route.request().url().endsWith(course.id))
    }
    await route.fulfill({ status: server.deleteStatus })
  })
  await page.route(`${app}/api/generations/*`, async (route) => {
    if (route.request().method() !== 'DELETE') return route.fallback()
    server.requests = server.requests.filter(({ requestId }) => !route.request().url().endsWith(requestId))
    await route.fulfill({ status: 204 })
  })
  return server
}

function pageOf<Item>(items: Item[], page: number, pageSize: number) {
  const totalPages = Math.ceil(items.length / pageSize)
  return {
    items: items.slice((page - 1) * pageSize, page * pageSize),
    page,
    pageSize,
    totalItems: items.length,
    totalPages,
    hasNext: page < totalPages,
    hasPrevious: page > 1,
  }
}
