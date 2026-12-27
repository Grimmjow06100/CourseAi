import { returnPath, returnState } from './return-path'

const origin = 'https://course.example'

test('comes back to the page that asked to sign in', () => {
  const state = returnState({ pathname: '/courses/1', search: '?q=go', hash: '#fin' })
  expect(returnPath(state, origin)).toBe('/courses/1?q=go#fin')
})

test('does not come back to a page that only handles the session', () => {
  for (const pathname of ['/callback', '/logout']) {
    expect(returnState({ pathname, search: '', hash: '' })).toBeUndefined()
  }
})

test('ignores an address outside the application', () => {
  for (const returnTo of [
    'https://evil.example/',
    '//evil.example/',
    '/\\evil.example/',
    'javascript:0',
    4,
  ]) {
    expect(returnPath({ returnTo }, origin)).toBeUndefined()
  }
  expect(returnPath(undefined, origin)).toBeUndefined()
})
