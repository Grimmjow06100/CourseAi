import { useMutation, useQueryClient } from '@tanstack/react-query'
import { z } from 'zod'
import { useApiClient } from '@/shared/api/context'
import { ApiError, unwrapApiResult } from '@/shared/api/errors'
import { generationKeys } from '@/shared/api/query-keys'
import type {
  GenerationStarted,
  RequirementsAnswers,
  RequirementsConfirmation,
  RequirementAnswer,
} from '@/shared/api/types'

const versionSchema = z.object({ requirementsVersion: z.number().int().positive() })
const answersSchema = versionSchema.extend({
  roundId: z.uuid(),
  answers: z
    .array(
      z
        .object({
          questionId: z.string().min(1).max(200),
          selectedValues: z.array(z.string().max(200)).max(5).optional(),
          text: z.string().max(2000).nullable().optional(),
          number: z.number().int().nullable().optional(),
          durationMinutes: z.number().int().positive().nullable().optional(),
          boolean: z.boolean().nullable().optional(),
        })
        .transform((answer): RequirementAnswer => ({
          questionId: answer.questionId,
          ...(answer.selectedValues !== undefined ? { selectedValues: answer.selectedValues } : {}),
          ...(answer.text !== undefined ? { text: answer.text } : {}),
          ...(answer.number !== undefined ? { number: answer.number } : {}),
          ...(answer.durationMinutes !== undefined ? { durationMinutes: answer.durationMinutes } : {}),
          ...(answer.boolean !== undefined ? { boolean: answer.boolean } : {}),
        })),
    )
    .min(1),
})

export function useRequirementsActions(requestId: string) {
  const client = useApiClient()
  const cache = useQueryClient()
  const refresh = () =>
    Promise.all([
      cache.invalidateQueries({ queryKey: generationKeys.detail(requestId) }),
      cache.invalidateQueries({ queryKey: generationKeys.tracking(requestId) }),
      cache.invalidateQueries({ queryKey: generationKeys.lists() }),
    ])
  const beforeWrite = () =>
    Promise.all([
      cache.cancelQueries({ queryKey: generationKeys.detail(requestId) }),
      cache.cancelQueries({ queryKey: generationKeys.tracking(requestId) }),
    ])
  const onError = async (error: Error) => {
    // Refetch conflicts/expired sessions. Never automatically replay a write against a new version.
    if (error instanceof ApiError && [409, 422].includes(error.status)) await refresh()
  }
  const answers = useMutation({
    mutationFn: async (body: RequirementsAnswers) =>
      unwrapApiResult<GenerationStarted>(
        await client.POST('/api/generations/{requestID}/requirements/answers', {
          params: { path: { requestID: requestId } },
          body: answersSchema.parse(body),
        }),
      ),
    onMutate: beforeWrite,
    onSuccess: refresh,
    onError,
  })
  const confirmation = useMutation({
    mutationFn: async (body: RequirementsConfirmation) =>
      unwrapApiResult<GenerationStarted>(
        await client.POST('/api/generations/{requestID}/requirements/confirm', {
          params: { path: { requestID: requestId } },
          body: versionSchema.parse(body),
        }),
      ),
    onMutate: beforeWrite,
    onSuccess: refresh,
    onError,
  })
  return { answers, confirmation }
}
