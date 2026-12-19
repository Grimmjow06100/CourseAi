import { isLoopbackHostname } from './local-development'

test('allows local playgrounds only on loopback hostnames', () => {
  for (const host of ['localhost', '127.0.0.1', '[::1]']) {
    expect(isLoopbackHostname(host)).toBe(true)
  }
  for (const host of ['192.168.1.10', '0.0.0.0', 'example.com', 'localhost.example.com']) {
    expect(isLoopbackHostname(host)).toBe(false)
  }
})
