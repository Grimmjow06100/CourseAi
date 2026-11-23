import { z } from 'zod'

export const generationPromptSchema = z.object({
  prompt: z.string().trim().min(10, 'Décrivez votre objectif en au moins 10 caractères.').max(4000),
})

export type GenerationPromptValues = z.infer<typeof generationPromptSchema>

export const generationListSearchSchema = z.object({
  status: z
    .enum(['queued', 'running', 'awaiting_clarification', 'completed', 'partial', 'failed'])
    .optional()
    .catch(undefined),
  page: z.coerce.number().int().positive().catch(1),
})
