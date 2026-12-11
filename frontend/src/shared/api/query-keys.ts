import type { components } from './schema.gen'

type RequestId = components['schemas']['GenerationStatusResponse']['requestId']

export const generationQueryKeys = {
  status: (requestId: RequestId | null) => ['generation', requestId, 'status'] as const,
  result: (requestId: RequestId | null) => ['generation', requestId, 'result'] as const,
}
