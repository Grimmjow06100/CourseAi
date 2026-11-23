import { completeFixture, readyFixture, statusFixture } from '@/test/requirements-fixture'
import { isGenerationActive, newestStatus } from './requirements-state'
it('polls active analysis, but pauses for answers, confirmation and terminal outcomes', () => {
  const collecting = statusFixture({ pipelineStatus: 'running', actionRequired: null })
  collecting.requirements.status = 'collecting'
  expect(isGenerationActive(collecting)).toBe(true)
  expect(isGenerationActive(statusFixture())).toBe(false)
  expect(isGenerationActive(readyFixture())).toBe(false)
  for (const status of ['exhausted', 'out_of_scope', 'cancelled', 'failed'] as const)
    expect(isGenerationActive({ ...collecting, requirements: { ...collecting.requirements, status } })).toBe(
      false,
    )
  for (const pipelineStatus of ['completed', 'partial', 'failed'] as const)
    expect(isGenerationActive({ ...collecting, pipelineStatus })).toBe(false)
  expect(isGenerationActive(completeFixture())).toBe(false)
})
it('does not replace the current brief with an older version or attempt', () => {
  const latest = readyFixture()
  expect(newestStatus(latest, statusFixture())).toBe(latest)
  expect(newestStatus({ ...latest, generationAttempt: 2 }, latest).generationAttempt).toBe(2)
  expect(newestStatus(latest, completeFixture()).pipelineStatus).toBe('completed')
})
