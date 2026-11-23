import { act, renderHook } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { PropsWithChildren } from 'react'
import { courseKeys } from '@/shared/api/query-keys'
import { useCompleteLesson } from './api'

const { post } = vi.hoisted(() => ({ post: vi.fn() }))
vi.mock('@/shared/api/context', () => ({ useApiClient: () => ({ POST: post }) }))
const lessonId = 'cccccccc-cccc-4ccc-8ccc-cccccccccccc'
const listKey = courseKeys.list({ page: 1 })

function setup() {
  post.mockReset()
  const cache = new QueryClient({ defaultOptions: { mutations: { retry: false } } })
  cache.setQueryData(courseKeys.lesson(lessonId), { id: lessonId, completed: false })
  cache.setQueryData(courseKeys.detail('course'), { progressPercent: 0 })
  cache.setQueryData(courseKeys.detail('other'), { progressPercent: 50 })
  cache.setQueryData(listKey, { items: [] })
  function Wrapper({ children }: PropsWithChildren) {
    return <QueryClientProvider client={cache}>{children}</QueryClientProvider>
  }
  return { cache, Wrapper }
}

it('uses the saved lesson and refreshes affected course projections only', async () => {
  const { cache, Wrapper } = setup()
  const completed = { id: lessonId, completed: true, completedAt: '2026-09-23T12:00:00Z' }
  post.mockResolvedValue({ data: completed, response: new Response('{}') })
  const hook = renderHook(() => useCompleteLesson('course'), { wrapper: Wrapper })
  await act(async () => {
    await hook.result.current.mutateAsync(lessonId)
  })
  expect(post).toHaveBeenCalledWith('/api/lessons/{lessonID}/complete', {
    params: { path: { lessonID: lessonId } },
  })
  expect(cache.getQueryData(courseKeys.lesson(lessonId))).toEqual(completed)
  expect(cache.getQueryState(courseKeys.detail('course'))?.isInvalidated).toBe(true)
  expect(cache.getQueryState(listKey)?.isInvalidated).toBe(true)
  expect(cache.getQueryState(courseKeys.detail('other'))?.isInvalidated).toBe(false)
  hook.unmount()
  cache.clear()
})

it('preserves progress on a failed save and rejects invalid lesson IDs before submitting', async () => {
  const { cache, Wrapper } = setup()
  post.mockRejectedValue(new Error('offline'))
  const hook = renderHook(() => useCompleteLesson('course'), { wrapper: Wrapper })
  await act(async () => {
    await expect(hook.result.current.mutateAsync(lessonId)).rejects.toThrow('offline')
  })
  expect(cache.getQueryData(courseKeys.lesson(lessonId))).toEqual({ id: lessonId, completed: false })
  expect(cache.getQueryState(courseKeys.detail('course'))?.isInvalidated).toBe(false)
  await act(async () => {
    await expect(hook.result.current.mutateAsync('invalid')).rejects.toThrow()
  })
  expect(post).toHaveBeenCalledOnce()
  hook.unmount()
  cache.clear()
})
