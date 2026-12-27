import {
  ApiRequestError,
  isSessionRejected,
  requestError,
  requestErrorMessage,
  retryRead,
} from './api-client'

test('explains a refusal from the API code when the status is ambiguous', () => {
  const messages = [
    'active_generation_limit_exceeded',
    'daily_generation_limit_exceeded',
    'rate_limit_exceeded',
  ].map((code) => requestError(429, { code, message: 'internal detail' }).message)

  expect(new Set(messages).size).toBe(3)
  expect(messages[0]).toContain('formations en préparation')
  expect(messages[1]).toContain('24 heures')
  for (const message of messages) expect(message).not.toContain('internal detail')
})

test('falls back to the status when the body is not an API error', () => {
  for (const body of [undefined, '<html>Bad gateway</html>', { code: 12 }, { code: 'unknown_code' }]) {
    expect(requestError(503, body).message).toBe(requestError(503, undefined).message)
  }
})

test('recognises a rejected session and does not retry it', () => {
  const rejected = requestError(401, { code: 'unauthorized', message: '' })
  expect(rejected).toBeInstanceOf(ApiRequestError)
  expect(isSessionRejected(rejected)).toBe(true)
  expect(retryRead(0, rejected)).toBe(false)
  expect(isSessionRejected(new TypeError('Failed to fetch'))).toBe(false)
  expect(requestErrorMessage(new TypeError('Failed to fetch'))).not.toContain('fetch')
})
